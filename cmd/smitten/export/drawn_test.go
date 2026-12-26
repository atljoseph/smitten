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
