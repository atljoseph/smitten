package extract

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// cut brings in an HTML source and gives the names and the text of its sections.
func cut(t *testing.T, src string) (names []string, text map[string]string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "s.html")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	testutil.RequireTools(t)
	pandoc, err := exec.LookPath("pandoc")
	if err != nil {
		t.Fatal(err)
	}
	m, err := Build(p, dst, Tools{Pandoc: pandoc, Env: os.Environ()}, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	draft, err := os.ReadFile(filepath.Join(dst, "draft.typ"))
	if err != nil {
		t.Fatal(err)
	}
	text = map[string]string{"draft.typ": string(draft)}
	for _, s := range m.Sections {
		b, err := os.ReadFile(filepath.Join(dst, s.File))
		if err != nil {
			t.Fatal(err)
		}
		n := strings.TrimPrefix(s.File, "sections/")
		names = append(names, n)
		text[n] = string(b)
	}
	return names, text
}

func TestSectionsCutAtChapters(t *testing.T) {
	// one title over the chapters, and the second chapter inside a box
	names, text := cut(t, `<h1>Guide</h1><p>Intro</p><h2 id="a">II. First part</h2><p>See <a href="#b">b</a> and <a href="#none">none</a>.</p><h3>Deeper</h3><p>x</p><hr>
<div><section><h2 id="b">A second part whose name is far too long for one file</h2><p id="b">y</p></section></div>`)
	want := []string{"010-guide.typ", "020-ii-first-part.typ", "030-a-second-part-whose-name-is-far-too-long.typ"}
	if strings.Join(names, " ") != strings.Join(want, " ") {
		t.Fatalf("sections %v", names)
	}
	two := text[want[1]]
	for _, s := range []string{"== II. First part\n", "=== Deeper", "#link(<b>)[b] and none.", "#line(length: 100%)"} {
		if !strings.Contains(two, s) {
			t.Errorf("no %q in:\n%s", s, two)
		}
	}
	if strings.Contains(two, "<a>") || strings.Contains(two, "horizontalrule") {
		t.Errorf("a label nothing links to, or Pandoc's own rule, is left:\n%s", two)
	}
	if n := strings.Count(text[want[2]], "<b>"); n != 1 {
		t.Errorf("the label b is written %d times", n)
	}
}

func TestSectionsWithoutHeadings(t *testing.T) {
	if names, _ := cut(t, "<p>Only words</p>"); len(names) != 1 || names[0] != "010-start.typ" {
		t.Errorf("sections %v", names)
	}
}

// Two pages of a website are two sections whatever their headings, without the page's boxes. A
// picture that is missing leaves a note.
func TestSectionsOfPages(t *testing.T) {
	names, text := cut(t, `<div class="smitten-page"><div><div><h2 id="p0001">One</h2><p>a</p></div><h2>More</h2><img src="gone.png" alt="A map"></div></div>
<div class="smitten-page"><div><h1>Two</h1><div>Loose</div><div><p><a href="#p0001">b</a></p></div></div></div>`)
	if strings.Join(names, " ") != "010-one.typ 020-two.typ" {
		t.Fatalf("sections %v", names)
	}
	if s := text["010-one.typ"]; !strings.Contains(s, "== More") || !strings.Contains(s, "<p0001>") || strings.Contains(s, "#block") || !strings.Contains(s, "#todo(\"A picture that could not be brought in: A map\")") {
		t.Errorf("page one:\n%s", s)
	}
	if s := text["020-two.typ"]; !strings.Contains(s, "Loose\n\n") {
		t.Errorf("a loose line runs into the next paragraph:\n%s", s)
	}
	if inches("960") != 10 || inches("2.54cm") != 1 || inches("50%") != 0 {
		t.Error("inches")
	}
}

// An anchor inside a heading becomes the heading's own label: one in the middle of the line would end the
// heading there. Links to a second anchor go to the same label. An icon drawn with <i></i> leaves nothing.
func TestAnchorInsideAHeading(t *testing.T) {
	names, text := cut(t, `<h1>Rules</h1><p>See <a href="#r1">one</a>, <a href="#r2">two</a> and <a href="#x2">too</a>. <i class="icon"></i><b> </b>End</p>
<h2><a name="r1">1.</a> Use a comma</h2><p>a</p><h2 id="x2"><a name="r2">2.</a> Use a <i>period</i></h2><p>b</p>`)
	if len(names) != 3 {
		t.Fatalf("sections %v", names)
	}
	for i, s := range []string{"#link(<r1>)[one], #link(<x2>)[two] and #link(<x2>)[too]. End", "== 1. Use a comma\n<r1>\n", "== 2. Use a #emph[period]\n<x2>\n"} {
		if got := strings.ReplaceAll(text[names[i]], "\u200b", ""); !strings.Contains(got, s) {
			t.Errorf("no %q in:\n%s", s, got)
		}
		if got := strings.ReplaceAll(text["draft.typ"], "\u200b", ""); i > 0 && !strings.Contains(got, s) {
			t.Errorf("no %q in draft.typ:\n%s", s, got)
		}
	}
}
