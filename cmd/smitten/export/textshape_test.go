package export

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// exportText exports the chili-book of a copied workspace in one of the text formats and returns
// the folder of the file. A body replaces the manuscript's.
func exportText(t *testing.T, format, body string) string {
	t.Helper()
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	if body != "" {
		writeManuscript(t, ws, body)
	}
	file := filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json")
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Replace(string(b), `"formats": {`, `"formats": {"`+format+`": {},`, 1)
	if err := os.WriteFile(file, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", format, "--out", out); r.code != 0 {
		t.Fatalf("%s: exit %d: %s", format, r.code, r.errOut)
	}
	return filepath.Join(out, "chili-book")
}

func readText(t *testing.T, format, body string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(exportText(t, format, body), "chili-book-v1."+format))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantAll(t *testing.T, format, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%s lacks %q:\n%.3000s", format, w, got)
		}
	}
}

// The md copy is GitHub Markdown: one title, a linked contents list, every link inside the file at
// a heading's anchor, every picture in the folder beside it, and no raw html.
func TestMarkdownCopy(t *testing.T) {
	dir := exportText(t, "md", "")
	b, err := os.ReadFile(filepath.Join(dir, "chili-book-v1.md"))
	if err != nil {
		t.Fatal(err)
	}
	md := string(b)
	if !strings.HasPrefix(md, "# Chili Recipe Book\n") || len(regexp.MustCompile(`(?m)^# `).FindAllString(md, -1)) != 1 {
		t.Errorf("want the title as the one level 1 heading:\n%.300s", md)
	}
	wantAll(t, "md", md, "## Table of Contents\n\n- [Start here](#start-here)\n  - [How to use", "| Heat level |", "> **To do:**")
	anchors := map[string]bool{}
	for _, h := range regexp.MustCompile(`(?m)^#+ (.*)$`).FindAllStringSubmatch(md, -1) {
		anchors[githubSlug(h[1])] = true
	}
	links := regexp.MustCompile(`\]\(#([^)]*)\)`).FindAllStringSubmatch(md, -1)
	for _, l := range links {
		if !anchors[l[1]] {
			t.Errorf("no heading for the link #%s", l[1])
		}
	}
	pics := regexp.MustCompile(`!\[[^\]]*\]\(([^)]*)\)`).FindAllStringSubmatch(md, -1)
	for _, p := range pics {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p[1]))); err != nil {
			t.Error(err)
		}
	}
	ents, _ := os.ReadDir(dir) // the file, and its pictures beside it
	if len(ents) != 2 || ents[0].Name() != "chili-book-v1-assets" || ents[1].Name() != "chili-book-v1.md" {
		t.Errorf("the export folder holds %v", ents)
	}
	if len(links) == 0 || len(pics) != 2 {
		t.Errorf("%d links and %d pictures, want links and the 2 pictures", len(links), len(pics))
	}
	if m := regexp.MustCompile(`</?(div|span|table|img|a)\b`).FindString(md); m != "" {
		t.Errorf("raw html: %s", m)
	}
}

// The adoc copy says where the contents go, gives each heading a link points at its id (Asciidoctor
// makes other automatic ids than Pandoc thinks), and quotes a picture's text.
func TestAsciiDocCopy(t *testing.T) {
	adoc := readText(t, "adoc", "")
	if !strings.HasPrefix(adoc, "= Chili Recipe Book\n:toc: macro\n:toc-title: Table of Contents\n:toclevels: 3\n") {
		t.Errorf("header:\n%.300s", adoc)
	}
	wantAll(t, "adoc", adoc, "\ntoc::[]\n\n== Start here\n", "[[weeknight-chili]]\n=== Weeknight chili\n",
		`image:chili-book-v1-assets/pot.png["A checkered red and yellow tile"`)
	links := regexp.MustCompile(`<<([^,>]*),`).FindAllStringSubmatch(adoc, -1)
	for _, l := range links {
		if !strings.Contains(adoc, "\n[["+l[1]+"]]\n") {
			t.Errorf("no anchor for <<%s>>", l[1])
		}
	}
	if len(links) == 0 {
		t.Error("no link inside the file")
	}
}

// What AsciiDoc would misread: a heading id that starts with a digit, a paragraph that looks like a
// list item, a comma in a picture's text, and a heading two levels below the one before it.
func TestAsciiDocMarksWhatItWouldMisread(t *testing.T) {
	adoc := readText(t, "adoc", "= Chili Recipe Book\n\n== One <1-one>\n\nSee #link(<two>)[two] and #link(<1-one>)[one].\n\n==== Deep\n\n== 2. Two <two>\n\n"+
		"Q. Why?\n\n#pic(\"pot.png\", alt: \"A pot, a lid\")\n")
	wantAll(t, "adoc", adoc, "{empty}Q. Why?", `["A pot, a lid"]`, "\n=== Deep\n", "<<two,two>>", "[[two]]\n== 2. Two", "[id=\"1-one\"]\n== One")
}

// The txt copy has the title, the contents and the tables, and says the address of a link.
func TestPlainTextCopy(t *testing.T) {
	txt := readText(t, "txt", "")
	wantAll(t, "txt", txt, "Table of Contents\n\n- Start here\n  - How to use this book", "[A checkered red and yellow tile]", "Heat level", "https://en.wikipedia.org/wiki/Chili_con_carne")
	if !strings.HasPrefix(txt, "Chili Recipe Book\n") || strings.Contains(txt, "](") {
		t.Errorf("want the title first and no markup:\n%.300s", txt)
	}
	if got := readText(t, "txt", "= T\n\n#link(\"https://typst.app\")[Typst] and #link(\"https://pandoc.org\")\n"); !strings.Contains(got, "Typst (https://typst.app) and https://pandoc.org") {
		t.Errorf("links:\n%s", got)
	}
}

// The epub names its author, its language and its contents; every page is well-formed; every link
// and picture inside it is there; and the title is not on a page of its own before the cover.
func TestEPUBCopy(t *testing.T) {
	files := zipText(t, filepath.Join(exportText(t, "epub", ""), "chili-book-v1.epub"))
	opf := files["EPUB/content.opf"]
	wantAll(t, "epub", opf, "<dc:title id=\"epub-title-1\">Chili Recipe Book<", ">Sample Author<", "<dc:language>en<", "urn:smitten:")
	wantAll(t, "epub", files["EPUB/nav.xhtml"], "Table of Contents", ">Weeknight chili<")
	ids, chapters := map[string]bool{}, 0
	for n, text := range files {
		if !strings.HasSuffix(n, ".xhtml") {
			continue
		}
		if strings.Contains(n, "/ch") {
			chapters++
		}
		d := xml.NewDecoder(strings.NewReader(text))
		for {
			if _, err := d.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%s: %v", n, err)
			}
		}
		for _, m := range regexp.MustCompile(`\bid="([^"]*)"`).FindAllStringSubmatch(text, -1) {
			if ids[n+"#"+m[1]] {
				t.Errorf("%s: id %s twice", n, m[1])
			}
			ids[n+"#"+m[1]] = true
		}
	}
	for n, text := range files {
		if !strings.HasSuffix(n, ".xhtml") {
			continue
		}
		for _, m := range regexp.MustCompile(`(?:href|src)="([^":]*)"`).FindAllStringSubmatch(text, -1) {
			to, id, has := strings.Cut(m[1], "#")
			full := n
			if to != "" {
				full = path.Join(path.Dir(n), to)
			}
			if _, ok := files[full]; !ok || has && !ids[full+"#"+id] {
				t.Errorf("%s: nothing at %s", n, m[1])
			}
		}
	}
	if chapters != 5 {
		t.Errorf("%d chapters, want the cover and the 4 sections", chapters)
	}
	if _, ok := files["EPUB/text/title_page.xhtml"]; ok {
		t.Error("the title stands on a page of its own and over the cover")
	}
}

// Chapters under the title and a last one at the title's own level are all chapters: they stand at
// one level, and each starts a file of the epub. The heading under the last stays under it.
func TestChaptersAtTwoLevelsStandAtOne(t *testing.T) {
	body := "= Chili Recipe Book\n\n#outline(title: [Table of Contents], depth: 2)\n\n== One\n\na\n\n== Two\n\nb\n\n= Last\n\nc\n\n== Under last\n\nd\n"
	wantAll(t, "md", readText(t, "md", body), "- [One](#one)\n- [Two](#two)\n- [Last](#last)\n  - [Under last]", "\n## One\n", "\n## Two\n", "\n## Last\n", "\n### Under last\n")
	wantAll(t, "adoc", readText(t, "adoc", body), "\n== One\n", "\n== Two\n", "\n== Last\n", "\n=== Under last\n")
	files := zipText(t, filepath.Join(exportText(t, "epub", body), "chili-book-v1.epub"))
	for _, h := range []string{"One", "Two", "Last"} {
		n := 0
		for name, text := range files {
			if strings.HasPrefix(name, "EPUB/text/ch") && strings.Contains(text, ">"+h+"</h1>") {
				n++
				if strings.Count(text, "<h1") != 1 {
					t.Errorf("%s holds more than the chapter %s", name, h)
				}
			}
		}
		if n != 1 {
			t.Errorf("the chapter %s starts %d files, want 1", h, n)
		}
	}
}

// A grid that only places things is no table, a line break inside a cell keeps a Markdown table one,
// and a picture among words gets a line of its own.
func TestTextCopiesDropTheLayout(t *testing.T) {
	body := "= Chili Recipe Book\n\n#grid(columns: 2)[== Left][right words]\n\n#table(columns: 2, table.header([A], [B]), [one \\ two], [three])\n\nBefore #pic(\"pot.png\") after\n"
	md := readText(t, "md", body)
	wantAll(t, "md", md, "\n## Left\n\nright words\n", "one<br>two", "\nBefore\n\n![", ".png)\n\n*The recipe book's tile*\n\nafter")
	if strings.Contains(md, "<table") || strings.Contains(md, "|\n\nright") {
		t.Errorf("a table that should not be:\n%s", md)
	}
	adoc := readText(t, "adoc", body)
	wantAll(t, "adoc", adoc, "== Left\n\nright words\n")
}

// md, adoc and html share one folder of pictures. A picture goes when no file links to it any more,
// one that another format still links to stays, and with no picture there is no folder.
func TestPictureFolderKeepsWhatAFileLinksTo(t *testing.T) {
	base := filepath.Join(t.TempDir(), "d-v1")
	dir := base + "-assets"
	pic := writeFile(t, filepath.Join(t.TempDir(), "a.png"), "x")
	html := writeFile(t, base+".html", `<img src="d-v1-assets/page.png">`)
	place := func(names ...string) string {
		pics := map[string]string{}
		for _, n := range names {
			pics[n] = pic
		}
		if err := placePictures(dir, base, pics); err != nil {
			t.Fatal(err)
		}
		ents, _ := os.ReadDir(dir)
		var got []string
		for _, e := range ents {
			got = append(got, e.Name())
		}
		return strings.Join(got, " ")
	}
	for _, c := range []struct {
		names []string
		want  string
	}{{[]string{"old.png", "page.png"}, "old.png page.png"}, {[]string{"new.png"}, "new.png page.png"}} {
		if got := place(c.names...); got != c.want {
			t.Errorf("with %v the folder holds %q, want %q", c.names, got, c.want)
		}
	}
	if err := os.Remove(html); err != nil { // the test's own file
		t.Fatal(err)
	}
	if got := place(); got != "" {
		t.Errorf("with no picture it holds %q", got)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the folder stays: %v", err)
	}
}

// A heading with outlined: false is in no contents list, as in the PDF, and stays in the text. A
// sample of such a call in the text is shown as written.
func TestHeadingKeptOutOfTheContents(t *testing.T) {
	body := "= Chili Recipe Book\n\n#outline(depth: 3)\n\n== One\n\na `#heading(outlined: false)[x]`\n\n#align(center, heading(level: 3, outlined: false)[\"Aside\" *b*])\n\nb\n\n#heading(level: 3, outlined: false)[Second]\n\n=== Listed\n\nc\n"
	md := readText(t, "md", body)
	wantAll(t, "md", md, "\n- [One](#one)\n  - [Listed](#listed)\n\n", "\n### \u201cAside\u201d **b**\n", "\n### Second\n", "`#heading(outlined: false)[x]`")
	adoc := readText(t, "adoc", body)
	wantAll(t, "adoc", adoc, "[discrete]\n=== \u201cAside\u201d", "[discrete]\n=== Second\n")
	if n := strings.Count(adoc, "[discrete]"); n != 2 {
		t.Errorf("adoc: %d discrete headings, want 2", n)
	}
	page := readText(t, "html", body)
	list, _, _ := strings.Cut(page[strings.Index(page, `role="doc-toc"`):], "</nav>")
	epub := zipText(t, filepath.Join(exportText(t, "epub", body), "chili-book-v1.epub"))
	for f, toc := range map[string]string{"html": list, "epub": epub["EPUB/nav.xhtml"], "epub 2": epub["EPUB/toc.ncx"]} {
		if !strings.Contains(toc, "Listed") || strings.Contains(toc, "Aside") || strings.Contains(toc, "Second") {
			t.Errorf("%s contents: %s", f, toc)
		}
	}
	for f, text := range map[string]string{"md": md, "adoc": adoc, "html": page} {
		if strings.Contains(text, "\uE0F7") {
			t.Errorf("%s: the mark is left in the text", f)
		}
	}
}

// Words placed on a picture are drawn on it, once, and are in its description. With a link among
// them they stay text. A #place on the page, or a shape alone on a picture, changes nothing.
func TestWordsOnAPictureAreDrawnOnIt(t *testing.T) {
	box := func(alt, words string) string {
		return "#rotate(-1deg, box(width: 100%)[\n  #pic(\"pot.png\", alt: \"" + alt + "\", caption: none)\n  // over it\n  #place(top + left, dx: 1in, block(width: 5in)[" + words + "])\n])\n\n"
	}
	body := "= Chili Recipe Book\n\n== One\n\n" + box("A stone.", "\n    === Rules\n    + first rule\n    + second rule\n  ") + box("A sign.", "#link(\"https://example.org\")[sign words]") +
		"#pic(\"pot.png\", alt: \"Page\", caption: none)\n#place(bottom + right)[corner]\n\n#box[#pic(\"pot.png\", alt: \"Shape\", caption: none) #place(top, circle(radius: 1pt))]\n\nafter\n"
	dir := exportText(t, "md", body)
	md := read(t, filepath.Join(dir, "chili-book-v1.md"))
	wantAll(t, "md", md, "![A stone. Rules: 1. first rule 2. second rule](chili-book-v1-assets/pot-with-words.svg)",
		"![A sign.](chili-book-v1-assets/pot.png)", "[sign words](https://example.org)", "![Page](", "corner", "![Shape](", "after")
	if strings.Count(md, "first rule") != 1 || strings.ContainsAny(md, "\uE0F7\uE0F8\uE0F9") {
		t.Errorf("the words are there twice, or a mark is left:\n%s", md)
	}
	if svg := read(t, filepath.Join(dir, "chili-book-v1-assets", "pot-with-words.svg")); strings.Count(svg, "<use ") < 20 || !strings.Contains(svg, "<image") {
		t.Errorf("the drawing lacks the picture or the words:\n%.400s", svg)
	}
	wantAll(t, "txt", readText(t, "txt", body), "A stone.", "first rule", "second rule")
	docx := zipText(t, filepath.Join(exportText(t, "docx", body), "chili-book-v1.docx"))["word/document.xml"]
	wantAll(t, "docx", docx, "A stone. Rules: 1. first rule", "sign words")
}

// The page of rules carved on a stone, from the Clawd and Smol Fry book: every format shows the
// stone with the rules on it, never an empty stone, and says the rules once.
func TestRulesStayOnTheStone(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	from := filepath.Join(testutil.Root(), "testdata", "words-on-picture")
	writeManuscript(t, ws, read(t, filepath.Join(from, "manuscript.typ")))
	writeFile(t, filepath.Join(ws, "documents", "chili-book", "v1", "assets", "rule-stone-wide.svg"), read(t, filepath.Join(from, "rule-stone-wide.svg")))
	editManuscriptJSON(t, ws, func(m map[string]any) {
		m["formats"] = map[string]any{"html": map[string]any{"folder": true}, "md": map[string]any{}, "adoc": map[string]any{}, "epub": map[string]any{}, "docx": map[string]any{}, "pptx": map[string]any{}}
	})
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--out", out)
	if r.code != 0 || strings.Contains(r.errOut, "warning") {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	base := filepath.Join(out, "chili-book", "chili-book-v1")
	epub := ""
	for n, text := range zipText(t, base+".epub") {
		if strings.HasPrefix(n, "EPUB/text/ch") {
			epub += text
		}
	}
	slides := ""
	for n, text := range zipText(t, base+".pptx") {
		if strings.HasPrefix(n, "ppt/slides/slide") {
			slides += text
		}
	}
	for f, text := range map[string]string{"md": read(t, base+".md"), "adoc": read(t, base+".adoc"), "html": read(t, base+".html"),
		"epub": epub, "docx": zipText(t, base+".docx")["word/document.xml"], "pptx": slides} {
		wantAll(t, f, text, "A big gray stone", "goat no eat page, page no good. write again.", "clawd already break two rule")
		if n := strings.Count(text, "fry ask nail, clawd bring nail"); n != 1 {
			t.Errorf("%s says the first rule %d times, want 1, in the description of the picture", f, n)
		}
	}
	if !regexp.MustCompile(`<img src="[^"]+\.png" width="\d+" alt="A big gray stone`).MatchString(epub) {
		t.Errorf("the epub wants the stone as a png with a width, since readers drop the letters of an svg:\n%s", epub)
	}
	ents, _ := os.ReadDir(base + "-assets")
	if len(ents) != 1 || ents[0].Name() != "rule-stone-wide-with-words.svg" {
		t.Errorf("the pictures folder holds %v, want the stone with its words and no empty stone", ents)
	}
}

// A folded sheet places its pages in an order of its own, and holds the text in a container. The
// drawing is still the box alone, no wider than a page of the fold.
func TestWordsOnAPictureOnAFoldedSheet(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for theme, more := range map[string]int{"smit-booklet": 5, "smit-brochure": 5, "smit-card": 1, "smit-program": 3} { // the pages the theme wants after the first
		ws := copySample(t)
		writeManuscript(t, ws, "= One\n\n#box(width: 100%)[\n  #pic(\"pot.png\", alt: \"A stone.\", width: 100%, caption: none)\n  #place(top + left)[carved]\n]\n"+strings.Repeat("\n#pagebreak()\n\nmore\n", more))
		editManuscriptJSON(t, ws, func(m map[string]any) {
			m["theme"], m["formats"] = theme, map[string]any{"md": map[string]any{}}
		})
		out := t.TempDir()
		r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "md", "--out", out)
		if r.code != 0 || strings.Contains(r.errOut, "warning") {
			t.Errorf("%s: exit %d: %s", theme, r.code, r.errOut)
			continue
		}
		svg := read(t, filepath.Join(out, "chili-book", "chili-book-v1-assets", "pot-with-words.svg"))
		var w, h float64
		if _, err := fmt.Sscanf(svg[strings.Index(svg, "viewBox"):], `viewBox="0 0 %f %f"`, &w, &h); err != nil || w > 500 || strings.Count(svg, "<image") != 1 || strings.Count(svg, "<use ") != len("carved") {
			t.Errorf("%s: the drawing is %g by %g with %d pictures and %d letters, want the box alone (%v)", theme, w, h, strings.Count(svg, "<image"), strings.Count(svg, "<use "), err)
		}
	}
}

// A booklet prints the pages of its back half from last to first, and a section may be brought in between two
// pictures. Each picture still gets its own words.
func TestEachPictureKeepsItsOwnWords(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	box := func(alt, words string) string {
		return "#box(width: 100%)[\n  #pic(\"pot.png\", alt: \"" + alt + "\", width: 100%, caption: none)\n  #place(top + left)[" + words + "]\n]\n"
	}
	words := []string{"a", "bbbb", "ccccccccc", "dddddddddddddddd"}
	writeFile(t, filepath.Join(ws, "documents", "chili-book", "v1", "sections", "between.typ"), box("two.", words[1])+"\n#pagebreak()\n\n"+box("three.", words[2]))
	writeManuscript(t, ws, "= One\n\n"+strings.Repeat("more\n\n#pagebreak()\n\n", 4)+box("one.", words[0])+"\n#pagebreak()\n\n#include \"sections/between.typ\"\n\n#pagebreak()\n\n"+box("four.", words[3]))
	editManuscriptJSON(t, ws, func(m map[string]any) {
		m["theme"], m["formats"] = "smit-booklet", map[string]any{"md": map[string]any{}}
	})
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "md", "--out", out)
	if r.code != 0 || strings.Contains(r.errOut, "warning") {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	dir := filepath.Join(out, "chili-book")
	found := regexp.MustCompile(`!\[(\w+)\. (\w+)\]\(([^)]+)\)`).FindAllStringSubmatch(read(t, filepath.Join(dir, "chili-book-v1.md")), -1)
	if len(found) != len(words) {
		t.Fatalf("found %d pictures, want %d", len(found), len(words))
	}
	for i, m := range found {
		if n := strings.Count(read(t, filepath.Join(dir, filepath.FromSlash(m[3]))), "<use "); m[2] != words[i] || n != len(words[i]) {
			t.Errorf("picture %s has %d letters on it, want the %d of %q", m[1], n, len(words[i]), words[i])
		}
	}
}

// Some readers drop the style of a picture, so a fixed size is an attribute of its own.
func TestEpubPictureSizeIsAnAttribute(t *testing.T) {
	epub := ""
	for n, text := range zipText(t, filepath.Join(exportText(t, "epub", "= One\n\n#pic(\"pot.png\", alt: \"Small\", width: 1.25in, caption: none)\n\n#pic(\"pot.png\", alt: \"Half\", width: 50%, caption: none)\n"), "chili-book-v1.epub")) {
		if strings.HasPrefix(n, "EPUB/text/ch") {
			epub += text
		}
	}
	wantAll(t, "epub", epub, `width="120"`, "width:50")
	if strings.Contains(epub, "1.25in") {
		t.Errorf("the size is still a style:\n%s", epub)
	}
}
