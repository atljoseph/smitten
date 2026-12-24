package export

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"docsmith/internal/pdf"
	"docsmith/internal/testutil"
)

const shapeManuscript = "= Book\n\ncover text\n\n#pagebreak()\n\n#outline(title: [Table of Contents], depth: 3)\n#pagebreak()\n\n== Alpha\n\nbody\n\n=== Sub one\n\ntext\n\n== Beta\n\ntext\n"

// exportShapedHTML exports the sample doc with the given manuscript settings (the JSON between
// the title and the formats) and returns the html.
func exportShapedHTML(t *testing.T, page string) string {
	t.Helper()
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, shapeManuscript)
	ms := `{"title":"Book",` + page + `"formats":{"html":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	b, err := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.html"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const barSettings = `"page":{"header":["{title}","{section}"],"footer":["{top} · {toc}","{version} · {date} · Page {page} of {pages}"],"skip":["first"]},`

func TestHTMLShowsTheTitleOnceAndOutOfTheContents(t *testing.T) {
	testutil.RequireTools(t)
	page := exportShapedHTML(t, `"page":{"header":false,"footer":false},`)
	if n := strings.Count(page, "<h1"); n != 1 {
		t.Errorf("the page has %d <h1 elements, want 1 (the title)", n)
	}
	nav := between(t, page, "<nav", "</nav>")
	if strings.Contains(nav, ">Book<") {
		t.Errorf("the book title is an entry of the contents: %s", nav)
	}
	if strings.Index(page, "cover text") > strings.Index(page, `<nav id="TOC"`) {
		t.Error("the contents list is above the cover; the pdf puts it after the cover")
	}
}

// A title with an apostrophe: Pandoc's smart typography turns the author's ' into a typographic
// one, so the heading comparison must fold the punctuation back, or the title shows twice and
// stays an entry of the contents.
func TestHTMLShowsTheTitleOnceWhenTheTitleHasAnApostrophe(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= Don't Confuse Me\n\ncover text\n\n#pagebreak()\n\n#outline(title: [Table of Contents], depth: 3)\n#pagebreak()\n\n== Alpha\n\ntext\n")
	ms := `{"title":"Don't Confuse Me","page":{"header":false,"footer":false},"formats":{"html":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	b, err := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.html"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	if n := strings.Count(page, "<h1"); n != 1 {
		t.Errorf("the page has %d <h1 elements, want 1 (the title)", n)
	}
	nav := between(t, page, "<nav", "</nav>")
	if strings.Contains(nav, "don-t-confuse-me") {
		t.Errorf("the book title is an entry of the contents: %s", nav)
	}
	if !strings.Contains(page, "<title>Don&#39;t Confuse Me</title>") {
		t.Error("the page lost its <title>")
	}
}

// When the cover already prints the title, Pandoc's title block is dropped (the <title> stays).
func TestHTMLDropsTheTitleBlockWhenTheCoverPrintsTheTitle(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= The Big Book\n\n#text(size: 40pt)[The Big]\n\n#text(size: 20pt)[Book]\n\n== Alpha\n\ntext\n")
	ms := `{"title":"The Big Book","page":{"header":false,"footer":false},"formats":{"html":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	b, _ := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.html"))
	if n := strings.Count(string(b), "<h1"); n != 0 || strings.Contains(string(b), "title-block-header") {
		t.Errorf("%d <h1 and a title block, want neither: the cover prints the title", n)
	}
	if !strings.Contains(string(b), "<title>The Big Book</title>") {
		t.Error("the page lost its <title>")
	}
}

func TestHTMLContentsEntriesAreAllLinks(t *testing.T) {
	testutil.RequireTools(t)
	page := exportShapedHTML(t, `"page":{"header":false,"footer":false},`)
	nav := between(t, page, "<nav", "</nav>")
	items := regexp.MustCompile(`<li>.*?(</li>|<ul>)`).FindAllString(nav, -1)
	if len(items) != 3 {
		t.Fatalf("the contents has %d entries, want 3 (Alpha, Sub one, Beta): %s", len(items), nav)
	}
	for _, li := range items {
		m := regexp.MustCompile(`^<li><a href="#([^"]+)">[^<]+</a>`).FindStringSubmatch(li)
		if m == nil {
			t.Errorf("a contents entry is not a link: %s", li)
			continue
		}
		if !strings.Contains(page, `id="`+m[1]+`"`) {
			t.Errorf("the link #%s points at no id", m[1])
		}
	}
}

func TestHTMLNeverEmitsTwoPageBreaksInARow(t *testing.T) {
	testutil.RequireTools(t)
	page := exportShapedHTML(t, `"page":{"header":false,"footer":false},`)
	// the contents sit between the two #pagebreak() calls, as in the PDF, so the rules are not in a row
	if n := strings.Count(page, `<hr class="page-break" />`); n != 2 || !regexp.MustCompile(`(?s)<hr class="page-break" />\s*<nav.*</nav>\s*<hr class="page-break" />`).MatchString(page) {
		t.Errorf("%d page-break rules, want 2 with the contents between them", n)
	}
	blocks := []any{brk(), brk(), brk()}
	if got, _ := shapeHTML(blocks, htmlShape{}); len(got) != 1 {
		t.Errorf("three breaks in a row shape to %d blocks, want 1", len(got))
	}
}

func TestHTMLHeaderAndFooterBarsFollowTheSection(t *testing.T) {
	testutil.RequireTools(t)
	page := exportShapedHTML(t, barSettings)
	parts := strings.Split(page, `<div class="part">`)
	if len(parts) != 3 {
		t.Fatalf("%d sections, want 2 (Alpha, Beta)", len(parts)-1)
	}
	if strings.Contains(parts[0][strings.Index(parts[0], "<body"):], `class="bar`) {
		t.Error("the cover, skipped by page.skip first, has a bar")
	}
	for i, name := range []string{"Alpha", "Beta"} {
		p := parts[i+1]
		if !strings.Contains(p, `<div class="bar bar-header"><span>Book</span><span>`+name+`</span></div>`) {
			t.Errorf("%s: the header bar is not title and section: %s", name, p[:200])
		}
		foot := between(t, p, `<div class="bar bar-footer">`, "</div>")
		id := strings.ToLower(name)
		for _, want := range []string{`<a href="#` + id + `">Top</a>`, `<a href="#TOC">Table of Contents</a>`, `<span>v1 · `} {
			if !strings.Contains(foot, want) {
				t.Errorf("%s: the footer lacks %q: %s", name, want, foot)
			}
		}
		if strings.Contains(foot, "Page") || strings.Contains(foot, "{page") {
			t.Errorf("%s: the footer keeps a page piece: %s", name, foot)
		}
		if !strings.Contains(page, `id="`+id+`"`) {
			t.Errorf("{top} links to #%s, which is no id", id)
		}
	}
	if !strings.Contains(page, `id="TOC"`) {
		t.Error("{toc} links to #TOC, which is no id")
	}
}

// {prev} and {next} link to the neighbouring sections and print nothing at the ends, and the
// " · " between them goes with the empty one. {section} is plain text, no link.
func TestHTMLPrevAndNextLinksAndTheirEnds(t *testing.T) {
	testutil.RequireTools(t)
	page := exportShapedHTML(t, `"page":{"header":["{title}","{section}"],"footer":["{prev} · {top} · {next} · {toc}","{version}"],"skip":["first"]},`)
	parts := strings.Split(page, `<div class="part">`)
	if len(parts) != 3 {
		t.Fatalf("%d sections, want 2 (Alpha, Beta)", len(parts)-1)
	}
	for i, c := range []struct{ head, foot string }{
		{`<span>Alpha</span>`, `<span><a href="#alpha">Top</a> · <a href="#beta">Next</a> · <a href="#TOC">Table of Contents</a></span>`},
		{`<span>Beta</span>`, `<span><a href="#alpha">Previous</a> · <a href="#beta">Top</a> · <a href="#TOC">Table of Contents</a></span>`},
	} {
		p := parts[i+1]
		if h := between(t, p, `<div class="bar bar-header">`, "</div>"); !strings.Contains(h, c.head) || strings.Contains(h, "<a") {
			t.Errorf("section %d: header %s, want %s with no link", i+1, h, c.head)
		}
		if f := between(t, p, `<div class="bar bar-footer">`, "</div>"); !strings.Contains(f, c.foot+`<span>v1</span>`) {
			t.Errorf("section %d: footer %s, want %s alone (no dangling separator)", i+1, f, c.foot)
		}
	}
}

func TestHTMLWithNoPageSettingsHasNoBars(t *testing.T) {
	testutil.RequireTools(t)
	page := exportShapedHTML(t, `"page":{"header":false,"footer":false},`)
	if strings.Contains(page, `class="bar`) || strings.Contains(page, `class="part"`) {
		t.Error("a page with no header and footer has bars")
	}
}

// The column is one rule on main#doc; no rule on body also sets a width or a margin, so the two
// style blocks of the page cannot fight over where the text starts.
func TestHTMLColumnIsOneCenteredRule(t *testing.T) {
	css, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "themes", "smith-default", "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	body := regexp.MustCompile(`(?m)^body\s*\{[^}]*\}`).FindString(string(css))
	if regexp.MustCompile(`max-width|padding|auto`).MatchString(body) {
		t.Errorf("the body rule sets the column: %s", body)
	}
	if !regexp.MustCompile(`main#doc\s*\{[^}]*max-width:\s*42rem;[^}]*margin:\s*0 auto`).Match(css) {
		t.Error("main#doc is not a centered 42rem column")
	}
}

func TestMarkBreaksLabelsEveryBreakOnlyWhenSet(t *testing.T) {
	for _, mark := range []bool{false, true} {
		got, _ := shapeHTML([]any{brk()}, htmlShape{markBreaks: mark})
		raw, _ := json.Marshal(got)
		if has := strings.Contains(string(raw), `"page-break-mark"`) && strings.Contains(string(raw), `"Page"`); has != mark {
			t.Errorf("markBreaks %v: the break carries the label = %v", mark, has)
		}
	}
}

func brk() any {
	return map[string]any{"t": "Div", "c": []any{[]any{"", []any{"page-break"}, []any{}}, []any{map[string]any{"t": "HorizontalRule"}}}}
}

func between(t *testing.T, s, from, to string) string {
	t.Helper()
	i := strings.Index(s, from)
	if i < 0 {
		t.Fatalf("no %q in the page", from)
	}
	j := strings.Index(s[i:], to)
	if j < 0 {
		t.Fatalf("no %q after %q", to, from)
	}
	return s[i : i+j+len(to)]
}

// formats.<fmt>.page decides the header and footer of that format; a format without its own
// page keeps the top-level one.
func TestFormatsPageDecidesPerFormat(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for _, c := range []struct{ name, formats, pdfWant, pdfNot, htmlWant, htmlNot string }{
		{"only html has its own", `{"pdf":{},"html":{"page":{"footer":"HTMLFOOTER {section}"}}}`, "TOPFOOTER", "HTMLFOOTER", `HTMLFOOTER Alpha`, "TOPFOOTER"},
		{"only pdf has its own", `{"pdf":{"page":{"footer":"PDFFOOTER"}},"html":{}}`, "PDFFOOTER", "TOPFOOTER", "TOPFOOTER", "PDFFOOTER"},
	} {
		ws := copySample(t)
		writeManuscript(t, ws, shapeManuscript)
		ms := `{"title":"Book","page":{"footer":"TOPFOOTER"},"formats":` + c.formats + `}`
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		for _, f := range []string{"pdf", "html"} {
			if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
				t.Fatalf("%s: %s: exit %d: %s", c.name, f, r.code, r.errOut)
			}
		}
		dir := filepath.Join(out, "chili-book", "v1")
		html, _ := os.ReadFile(filepath.Join(dir, "chili-book.html"))
		if !strings.Contains(string(html), c.htmlWant) || strings.Contains(string(html), c.htmlNot) {
			t.Errorf("%s: the html footer is not right (want %q, not %q)", c.name, c.htmlWant, c.htmlNot)
		}
		d, err := pdf.Open(filepath.Join(dir, "chili-book.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		pg, err := d.ReadPage(2, pdf.Options{NoImages: true})
		d.Close()
		text := strings.Join(pg.Lines, " ")
		if err != nil || !strings.Contains(text, c.pdfWant) || strings.Contains(text, c.pdfNot) {
			t.Errorf("%s: the pdf footer is not right (want %q, not %q): %v %v", c.name, c.pdfWant, c.pdfNot, pg.Lines, err)
		}
	}
}

// No bar sits in the flow: each section holds one .bars box, first in the part, that holds both
// bars, and the stylesheet takes it out of the flow and clips the part.
func TestHTMLBarsAreOutOfTheFlowAndOpaque(t *testing.T) {
	testutil.RequireTools(t)
	page := exportShapedHTML(t, barSettings)
	parts := strings.Split(page, `<div class="part">`)[1:]
	for i, p := range parts {
		if !strings.HasPrefix(p, "\n<div class=\"bars\"><div class=\"bar bar-header\">") || strings.Count(p, `class="bars"`) != 1 {
			t.Errorf("part %d: the bars are not one box first in the part: %.120s", i+1, p)
		}
		if strings.Count(p, `class="bar `) != 2 {
			t.Errorf("part %d: %d bars, want a header and a footer", i+1, strings.Count(p, `class="bar `))
		}
	}
	css := themeCSS(t)
	for name, re := range map[string]string{
		"the bars box leaves the flow": `\.bars\s*\{[^}]*position:\s*absolute`,
		"the part clips it":            `\.part\s*\{[^}]*clip-path:\s*inset\(1px `,
		// A heading's top margin collapsed out of its part, so a gap belonged to no part: the bar of the
		// section before still stuck while the next heading showed, and both clip edges drew a rule there.
		"the part holds its margins": `\.part\s*\{[^}]*display:\s*flow-root`,
		"the bar is opaque":          `\.bar\s*\{[^}]*background:\s*Canvas`,
		"the bar has the one height": `\.bar\s*\{[^}]*height:\s*var\(--bar-h\)`,
		"headings clear the bar":     `h1, h2, h3, h4, h5, h6\s*\{[^}]*scroll-margin-top:\s*calc\(var\(--bar-h\)`,
	} {
		if !regexp.MustCompile(re).MatchString(css) {
			t.Errorf("style.css: %s (no match for %s)", name, re)
		}
	}
}

func themeCSS(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "themes", "smith-default", "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// {toc} links to the first #outline, else to the heading labeled <contents>, else it is dropped.
func TestHTMLTocLinkFollowsTheContentsLabel(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for _, c := range []struct{ name, body, want string }{
		{"outline", "= Book\n\n#outline(title: [Table of Contents])\n\n== Alpha <alpha>\n\ntext\n\n== Contents <contents>\n\nx\n", `<a href="#TOC">Table of Contents</a>`},
		{"label", "= Book\n\n== Table of Contents <contents>\n\nlist\n\n== Alpha\n\ntext\n", `<a href="#contents">Table of Contents</a>`},
		{"neither", "= Book\n\n== Alpha\n\ntext\n", ""},
	} {
		ws := copySample(t)
		writeManuscript(t, ws, c.body)
		ms := `{"title":"Book","page":{"footer":"{top} · {toc}"},"formats":{"html":{}}}`
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", c.name, r.code, r.errOut)
		}
		b, _ := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.html"))
		foot := between(t, string(b), `<div class="bar bar-footer">`, "</div>")
		if has := strings.Contains(foot, "Table of Contents"); has != (c.want != "") || (c.want != "" && !strings.Contains(foot, c.want)) {
			t.Errorf("%s: footer %s, want link %q", c.name, foot, c.want)
		}
		if c.want == "" && strings.Contains(foot, "·") {
			t.Errorf("%s: a dangling separator is left: %s", c.name, foot)
		}
	}
}

// The accent colors the bar rule and never a heading.
func TestHTMLAccentNeverColorsAHeading(t *testing.T) {
	testutil.RequireTools(t)
	page := exportShapedHTML(t, `"colors":{"accent":"#c0392b"},`+barSettings)
	if regexp.MustCompile(`(?m)^h[1-6][^{]*\{[^}]*\bcolor:`).MatchString(page) {
		t.Error("a heading has a color rule")
	}
	if !strings.Contains(page, ".bar { border-color: #c0392b; }") {
		t.Error("the accent does not color the bar rule")
	}
}

// A page break the preview marks is a thin dashed line with room around it.
func TestMarkedBreakIsADashedLine(t *testing.T) {
	css := themeCSS(t)
	for _, re := range []string{`div\.page-break-mark hr\s*\{[^}]*border-top:\s*1px dashed`, `div\.page-break-mark\s*\{[^}]*margin:\s*1\.25rem 0`} {
		if !regexp.MustCompile(re).MatchString(css) {
			t.Errorf("style.css has no match for %s", re)
		}
	}
}

// The nav sits where the author wrote #outline(...), under their own heading, as in the PDF.
func TestHTMLContentsSitsAtTheOutlineCall(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= Book\n\ncover text\n\n== Updates\n\nupdates body\n\n#pagebreak()\n== Table of Contents\n#outline(title: none, depth: 3)\n\n== After\n\nlater body\n")
	ms := `{"title":"Book",` + barSettings + `"formats":{"html":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	b, _ := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.html"))
	page := string(b)
	h, nav, next := strings.Index(page, `id="table-of-contents"`), strings.Index(page, `<nav id="TOC"`), strings.Index(page, `id="after"`)
	if h < 0 || nav < h || next < nav {
		t.Errorf("want the Table of Contents heading (%d), then the nav (%d), then the next section (%d)", h, nav, next)
	}
	if strings.Contains(page, "toc-title") || strings.Contains(page, "DOCSMITHOUTLINEMARK") {
		t.Error("the nav has a toc-title heading, or the outline marker leaked")
	}
}
