package svg

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func wellFormed(t *testing.T, s string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(s))
	for {
		if _, err := d.Token(); err == io.EOF {
			return
		} else if err != nil {
			t.Fatalf("not XML: %v\n%s", err, s)
		}
	}
}

// An <svg> out of an HTML reader has lost its capitals and has no namespace; the file has both back,
// and nothing that runs, loads or breaks XML.
func TestWriteStandsAlone(t *testing.T) {
	n := Read([]byte(`<svg viewbox="0 0 8 8" onload="x()" @click="y" :class="z" foo:bar="1" class="a" class="b"><lineargradient id="g"></lineargradient><script>bad()</script><style>@import url(http://x.org/a.css); .a>.b{fill:red}</style><a href="http://x.org"><path fill="url(#g)" d="M0 0L8 8"></a><image href="http://x.org/p.png"/><text>a & b</text></svg>`))
	if n == nil {
		t.Fatal("not read")
	}
	s := string(Write(n))
	wellFormed(t, s)
	for _, w := range []string{`xmlns="http://www.w3.org/2000/svg"`, `viewBox="0 0 8 8"`, "<linearGradient", "a &amp; b", ".a&gt;.b{fill:red}", `class="a"`} {
		if !strings.Contains(s, w) {
			t.Errorf("no %q in:\n%s", w, s)
		}
	}
	for _, no := range []string{"onload", "click", ":class", "foo", "bad()", "x.org", `class="b"`} {
		if strings.Contains(s, no) {
			t.Errorf("%q is left in:\n%s", no, s)
		}
	}
}

// A file with an XML header is read, and a page that only holds an SVG is not one.
func TestRead(t *testing.T) {
	if Read([]byte("\ufeff<?xml version=\"1.0\"?>\n<!-- a -->\n<!DOCTYPE svg PUBLIC \"a\" \"b\" [<!ENTITY n \"x\">]>\n<svg/>")) == nil {
		t.Error("an SVG file was not read")
	}
	for _, s := range []string{"<html><body><svg></svg></body></html>", "PNG", "", "<svgs>"} {
		if Read([]byte(s)) != nil {
			t.Errorf("%q was read as an SVG", s)
		}
	}
}

// An icon that draws a part of another drawing takes it along, with what that part needs in turn.
func TestComplete(t *testing.T) {
	doc, err := html.Parse(strings.NewReader(`<svg><defs><linearGradient id="g"/></defs><symbol id="star"><path fill="url(#g)" d="M0 0L1 1"/></symbol></svg><svg><use href="#star"/></svg><svg><use xlink:href="other.svg#x"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	var pics []*html.Node
	each(doc, func(n *html.Node) {
		if Is(n) {
			pics = append(pics, n)
		}
	})
	for i, want := range []State{Empty, Drawn, Missing} {
		Complete(pics[i], Index(doc))
		if got := StateOf(pics[i]); got != want {
			t.Errorf("drawing %d: state %v, want %v", i, got, want)
		}
	}
	if s := string(Write(pics[1])); strings.Count(s, `id="star"`) != 1 || strings.Count(s, `id="g"`) != 1 {
		t.Errorf("the parts are not in the icon once each:\n%s", s)
	}
}

// Nothing in the file points to another site: not a paint, a style sheet, or an animation that
// changes a link once the drawing is open. What points inside the drawing stays.
func TestWriteKeepsNoOutsideAddress(t *testing.T) {
	for in, want := range map[string]string{
		`<path fill="url(http://x.org/a.svg#g)"/>`:                                   `<path fill="url(#)"/>`,
		`<path fill="URL( 'https://x.org/a(1).svg#g' ) red"/>`:                       `<path fill="url(#) red"/>`,
		`<path style="fill:red;mask:url(&quot;//x.org/m&quot;);stroke:blue"/>`:       `<path style="fill:red;mask:url(#);stroke:blue"/>`,
		`<path fill="url(other.svg#g)"/>`:                                            `<path fill="url(#)"/>`,
		`<path fill="url(http://x.org/a"/>`:                                          `<path fill="url(#)"/>`,
		`<path fill="u\72l(http://x.org/a)"/>`:                                       `<path fill=""/>`,
		`<style>.a{fill:url(http://x.org/a)} .b{fill:red}</style>`:                   `<style>.a{fill:url(#)} .b{fill:red}</style>`,
		`<style>.a{fill:url(htt<!-- -->p://x.org/a)}</style>`:                        `<style>.a{fill:url(#)}</style>`,
		`<style>@\69mport "http://x.org/a.css";</style>`:                             `<style></style>`,
		`<style>.a{mask:image-set("http://x.org/a.png" 1x)}</style>`:                 `<style>.a{mask:none}</style>`,
		`<a href="#p"><set attributeName="href" to="http://x.org"/></a>`:             `<a href="#p"></a>`,
		`<a><animate attributename=" xlink:HREF " values="#a;http://x.org"/></a>`:    `<a></a>`,
		`<g xml:base="http://x.org/a.svg"><use href="#p"/></g>`:                      `<g><use href="#p"/></g>`,
		`<path fill="url(#g)" mask="url('#m')"/>`:                                    `<path fill="url(#g)" mask="url('#m')"/>`,
		`<style>@font-face{src:url(data:font/woff2;base64,AA==)} .a\:b{x:y}</style>`: `<style>@font-face{src:url(data:font/woff2;base64,AA==)} .a\:b{x:y}</style>`,
		`<path><animate attributeName="opacity" to="0"/></path>`:                     `<path><animate attributeName="opacity" to="0"/></path>`,
	} {
		s := string(Write(Read([]byte("<svg>" + in + "</svg>"))))
		wellFormed(t, s)
		s = s[strings.Index(s, ">")+1 : strings.LastIndex(s, "</svg>")]
		if html.UnescapeString(s) != want {
			t.Errorf("%s\n got %s\nwant %s", in, s, want)
		}
	}
}
