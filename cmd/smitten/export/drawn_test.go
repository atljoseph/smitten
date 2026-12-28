package export

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// A box with words on its picture is drawn whatever stands around it: one like it in a comment or a
// code sample, an escaped bracket in its words, a quote mark in the text. The code samples stay as written.
func TestBoxesInCommentsAndCodeAreNotDrawn(t *testing.T) {
	box := func(alt, words string) string {
		return "#box(width: 100%)[#pic(\"pot.png\", alt: \"" + alt + "\", caption: none) #place(top)[" + words + "]]"
	}
	sample := box("Sample.", "sample words") + "\n#outline(depth: 1)\n#heading(level: 2, outlined: false)[Aside]"
	body := "= Chili Recipe Book\n\n== One\n\na 6\" pot (big\n\n// " + box("Gone.", "gone words") + "\n/* " + box("Gone.", "gone words") + " */\n\n" +
		box("First.", `one \] two`) + "\n\n```typ\n" + sample + "\n```\n\nsay `#outline()` too\n\n" + box("Second.", "three :)") + "\n\nafter\n"
	dir := exportText(t, "md", body)
	md := read(t, filepath.Join(dir, "chili-book-v1.md"))
	wantAll(t, "md", md, `![First. one \] two](chili-book-v1-assets/pot-with-words.svg)`, "![Second. three :)](chili-book-v1-assets/pot-with-words-2.svg)", sample, "`#outline()`", "after")
	html := readText(t, "html", body)
	wantAll(t, "html", html, `alt="First. one ] two"`, `alt="Second. three :)"`, "say <code>#outline()</code> too")
	for f, text := range map[string]string{"md": md, "html": html} {
		if strings.Contains(text, "SMITTENOUTLINEMARK") || strings.Contains(text, "gone") || strings.ContainsAny(text, "\uE0F7\uE0F8\uE0F9") {
			t.Errorf("%s holds a mark, or what is in a comment", f)
		}
	}
	tags := regexp.MustCompile(`<[^>]*>`)
	if code := tags.ReplaceAllString(html, ""); !strings.Contains(code, "#place(top)[sample words]]\n#outline(depth: 1)\n#heading(") {
		t.Errorf("the code sample is changed in html")
	}
}

// A page that is a picture with words placed on it, and nothing else, is drawn whole: once, in its own size,
// with its fill and the box and the QR code on it. Its rules, its functions and a placed picture do not hide it.
func TestPageOfAPictureAndItsWordsIsDrawn(t *testing.T) {
	const flat = `#page(width: 4in, height: 6in, margin: 0pt, fill: rgb("#1f2a44"), header: none, footer: none)[
  #pic("pot.png", alt: "Night.", width: 100%, caption: none)
  #place(top + left, dx: 1in, dy: 1in, block[#set text(fill: white)
    #strong[Star words]])
]`
	const layered = `#page(width: 300pt, height: 200pt, margin: 0pt, fill: rgb("#204060"))[
  #place(top + left, pic("pot.png", alt: "Camp.", width: 100%, caption: none))
  #set text(fill: white) // on the dark
  #let bubble(x, body) = {
    place(top + left, dx: x, dy: 9pt, rect(fill: white, width: 80pt, height: 30pt))
    place(top + left, dx: x, dy: 9pt, box(width: 80pt, text(fill: black, body)))
  }
  #bubble(20pt)[Hello there]
  #place(bottom + right, block(width: 1in)[#pic("pot.png", alt: "Small.", width: 100%, caption: none) #place(top)[inner words]])
  #place(bottom + left, pic("qr:https://example.com/camp", alt: "QR code of the camp", width: 1in, caption: none))
]`
	body := "= One\n\nbefore\n\n" + flat + "\n\nbetween\n\n" + layered + "\n\nafter\n"
	dir := exportText(t, "md", body)
	wantAll(t, "md", read(t, filepath.Join(dir, "chili-book-v1.md")), "before\n\n![Night. Star words](chili-book-v1-assets/pot-with-words.svg)\n\nbetween\n\n![Camp. ",
		"Hello there", "inner words", "QR code of the camp](chili-book-v1-assets/pot-with-words-2.svg)\n\nafter")
	ents, err := os.ReadDir(filepath.Join(dir, "chili-book-v1-assets"))
	if err != nil || len(ents) != 2 {
		t.Errorf("want the two drawings and no other picture: %v %v", ents, err)
	}
	for name, want := range map[string][]string{
		"pot-with-words.svg":   {`viewBox="0 0 288 432"`, `fill="#1f2a44"`},
		"pot-with-words-2.svg": {`viewBox="0 0 300 200"`, `fill="#204060"`},
	} {
		wantAll(t, name, read(t, filepath.Join(dir, "chili-book-v1-assets", name)), want...)
	}
	epub, pictures := zipText(t, filepath.Join(exportText(t, "epub", body), "chili-book-v1.epub")), 0
	for n := range epub {
		if strings.HasPrefix(n, "EPUB/media/") {
			pictures++
		}
	}
	if pictures != 2 {
		t.Errorf("epub: %d pictures, want 2", pictures)
	}
	if txt := readText(t, "txt", body); !strings.Contains(txt, "Star words") || !strings.Contains(txt, "Hello there") {
		t.Errorf("txt lost words:\n%s", txt)
	}
}

// A page with text of its own, a link on it, or more than it has room for keeps its words as text.
func TestPageWithTextOfItsOwnStaysText(t *testing.T) {
	pic := `#pic("pot.png", alt: "A pot.", width: 100%, caption: none)`
	for name, c := range map[string]struct {
		page string
		want []string
	}{
		"flowing text": {"#page(margin: 1in)[\n  == Rules\n\n  Read *this* first.\n\n  #place(bottom, pic(\"pot.png\", alt: \"A pot.\", width: 1in, caption: none))\n  #place(top)[aside]\n]",
			[]string{"Rules\n", "Read **this** first.", "aside"}},
		"text after": {"#page(margin: 0pt)[" + pic + " #place(top)[on it]\n\n  Then plain text.]", []string{"on it", "Then plain text."}},
		"a link":     {"#page(margin: 0pt)[" + pic + ` #place(top)[see #link("https://example.com")[the site]]]`, []string{"see [the site](https://example.com)"}},
		"runs on":    {"#page(height: 2in, margin: 0pt)[" + pic + ` #place(top)[on it] ` + strings.Replace(pic, "A pot", "Two", 1) + "]", []string{"![A pot.]", "on it", "![Two.]"}},
	} {
		dir := exportText(t, "md", "= One\n\nbefore\n\n"+c.page+"\n\nafter\n")
		md := read(t, filepath.Join(dir, "chili-book-v1.md"))
		wantAll(t, name, md, append(c.want, "before", "chili-book-v1-assets/pot.png", "after")...)
		if strings.Contains(md, "with-words") || strings.ContainsAny(md, "\uE0F8\uE0F9") || strings.Contains(md, "<div") {
			t.Errorf("%s: the page is drawn, or a mark is left:\n%s", name, md)
		}
	}
}

// The person is told when a page with words on a picture runs on, and the other drawings are still made.
func TestPageThatRunsOnIsSaid(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	pic := `#pic("pot.png", alt: "A pot.", width: 100%, caption: none)`
	writeManuscript(t, ws, "= One\n\n#page(height: 2in, margin: 0pt)["+pic+" #place(top)[on it] "+pic+"]\n\n#box["+pic+" #place(top)[boxed]]\n")
	editManuscriptJSON(t, ws, func(m map[string]any) { m["formats"].(map[string]any)["md"] = map[string]any{} })
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "md", "--out", out)
	if r.code != 0 || strings.Count(r.errOut, "warning: ") != 1 || !strings.Contains(r.errOut, "runs on to a second page") {
		t.Errorf("exit %d: %s", r.code, r.errOut)
	}
	wantAll(t, "md", read(t, filepath.Join(out, "chili-book", "chili-book-v1.md")), "\non it\n", "![A pot. boxed](chili-book-v1-assets/pot-with-words.svg)")
}

// The drawing is as wide as its box and on the side the box is on, however the side is said. A box as wide
// as the page has none.
func TestDrawingHasTheWidthAndSideOfItsBox(t *testing.T) {
	box := func(alt string) string {
		return "box(width: 40%)[#pic(\"pot.png\", alt: \"" + alt + "\", width: 100%, caption: none) #place(top)[words]]"
	}
	body := "= One\n\n#" + box("Left") + "\n\n#align(center, " + box("Center") + ")\n\n#align(right)[\n  #" + box("Right") + "\n]\n\n#[\n#set align(center)\n#" + box("Set") + "\n]\n\n#" +
		strings.Replace(box("Wide"), "40%", "100%", 1) + "\n"
	sides := map[string]string{"Left": "", "Center": "center", "Right": "right", "Set": "center", "Wide": ""}
	epub := ""
	for n, text := range zipText(t, filepath.Join(exportText(t, "epub", body), "chili-book-v1.epub")) {
		if strings.HasPrefix(n, "EPUB/text/ch") {
			epub += text
		}
	}
	found := func(pattern, text string) map[string]string {
		out := map[string]string{}
		for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatch(text, -1) {
			out[m[2]] = m[1]
		}
		return out
	}
	for f, text := range map[string]string{"epub": epub, "html": readText(t, "html", body)} {
		got := found(`<div(?: style="text-align: (\w+)")?>\s*<p><img [^>]*alt="(\w+) words"`, text)
		if fmt.Sprint(got) != fmt.Sprint(sides) {
			t.Errorf("%s: sides %v, want %v", f, got, sides)
		}
	}
	width := found(`width="(\d+)" alt="(\w+) words"`, epub)
	for alt := range sides {
		want := "249" // 40% of the 6.5 inches of the page
		if alt == "Wide" {
			want = "624"
		}
		if width[alt] != want {
			t.Errorf("epub: %s is %s pixels wide, want %s", alt, width[alt], want)
		}
	}
	docx := zipText(t, filepath.Join(exportText(t, "docx", body), "chili-book-v1.docx"))
	var got []string
	for _, p := range strings.Split(docx["word/document.xml"], "<w:p>") {
		if m := regexp.MustCompile(`(?s)<w:pStyle w:val="(\w+)".*<wp:extent cx="(\d+)"`).FindStringSubmatch(p); m != nil {
			got = append(got, m[1]+" "+m[2][:3])
		}
	}
	if want := "FirstParagraph 237, CenteredPicture 237, RightPicture 237, CenteredPicture 237, FirstParagraph 533"; strings.Join(got, ", ") != want {
		t.Errorf("docx: %s\nwant %s", strings.Join(got, ", "), want)
	}
	for style, side := range map[string]string{"CenteredPicture": "center", "RightPicture": "right"} {
		if !regexp.MustCompile(`(?s)w:styleId="` + style + `">[^/]*/>[^/]*/>[^/]*/>\s*<w:pPr>\s*<w:jc w:val="` + side + `"`).MatchString(docx["word/styles.xml"]) {
			t.Errorf("reference.docx: the style %s does not put a picture on the %s", style, side)
		}
	}
	svgs := exportText(t, "md", body)
	ents, _ := os.ReadDir(filepath.Join(svgs, "chili-book-v1-assets"))
	for i, e := range ents {
		var w, h float64
		svg := read(t, filepath.Join(svgs, "chili-book-v1-assets", e.Name()))
		fmt.Sscanf(svg[strings.Index(svg, "viewBox"):], `viewBox="0 0 %f %f"`, &w, &h)
		shift := 0.0 // of the picture from the edge: with none, nothing is cut off
		for _, m := range regexp.MustCompile(`translate\((-?[\d.]+)`).FindAllStringSubmatch(svg[:strings.Index(svg, "<image")], -1) {
			x, _ := strconv.ParseFloat(m[1], 64)
			shift += x
		}
		if (w != 187.2 && w != 468) || math.Abs(shift) > 0.01 || strings.Count(svg, "<use ") != len("words") {
			t.Errorf("drawing %d, %s: %g wide\n%.300s", i, e.Name(), w, svg)
		}
	}
}
