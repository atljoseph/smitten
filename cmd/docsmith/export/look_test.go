package export

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	lp "github.com/ledongthuc/pdf"

	"docsmith/internal/pdf"
	"docsmith/internal/testutil"
)

// The check boxes and ticks of a form must be drawn by a font the theme names: DejaVu Sans Mono,
// which Typst carries inside itself. With only Libertinus in the list, Typst falls back to a system
// font, and on macOS that is LastResort, which draws every missing character as a boxed "?".
func TestCheckBoxGlyphsComeFromAnEmbeddedFont(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= Form\n\n☐ one ☑ two ☒ three ✓ four ✗ five\n")
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	b, err := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "DejaVuSansMono") {
		t.Error("the PDF embeds no DejaVu Sans Mono, so the check boxes have no glyph")
	}
	if strings.Contains(string(b), "LastResort") {
		t.Error("the PDF embeds LastResort, the font of boxed question marks")
	}
}

// The colors of manuscript.smith.json reach the page: the accent colors the footer rule and never
// the heading text (a reader with color blindness cannot rely on color), and the header row of a
// table takes its fill and text colour. With no colors, none of them appears.
func TestColorsReachTheTemplate(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	body := "= Colour\n\n#table(columns: 2, table.header([Item], [Use]), [a], [b])\n"
	colors := []string{"#c0392b", "#d6eaf8", "#0b5345"}
	for _, withColors := range []bool{true, false} {
		ws := copySample(t)
		writeManuscript(t, ws, body)
		ms := `{"title":"T","page":{"footer":"Page {page}"},"formats":{"svg":{}}}`
		if withColors {
			ms = `{"title":"T","page":{"footer":"Page {page}"},"colors":{"accent":"` + colors[0] + `","tableHeader":"` + colors[1] + `","tableHeaderText":"` + colors[2] + `"},"formats":{"svg":{}}}`
		}
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "svg", "--out", out); r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.errOut)
		}
		svg, err := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book-v1-1.svg"))
		if err != nil {
			t.Fatal(err)
		}
		if has := strings.Contains(string(svg), `stroke="`+colors[0]+`"`); has != withColors {
			t.Errorf("colors set %v: the footer rule has the accent stroke = %v", withColors, has)
		}
		if strings.Contains(string(svg), `fill="`+colors[0]+`"`) {
			t.Errorf("colors set %v: the accent must not color any text", withColors)
		}
		for _, c := range colors[1:] {
			if has := strings.Contains(string(svg), `fill="`+c+`"`); has != withColors {
				t.Errorf("colors set %v: the page has %s fill = %v", withColors, c, has)
			}
		}
	}
}

// The accent and the table header colours reach the html export as a style sheet; with no colors
// the page carries none of them.
func TestColorsReachHTML(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for _, withColors := range []bool{true, false} {
		ws := copySample(t)
		writeManuscript(t, ws, "= Colour\n\n#table(columns: 2, table.header([Item], [Use]), [a], [b])\n")
		ms := `{"title":"T","formats":{"html":{}}}`
		if withColors {
			ms = `{"title":"T","colors":{"accent":"#c0392b","tableHeader":"#d6eaf8"},"formats":{"html":{}}}`
		}
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out); r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.errOut)
		}
		page, err := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.html"))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []string{".bar { border-color: #c0392b; }", "background: #d6eaf8"} {
			if has := strings.Contains(string(page), c); has != withColors {
				t.Errorf("colors set %v: the html has %q = %v", withColors, c, has)
			}
		}
	}
}

// internalLinks returns, for each internal link annotation (a page destination or a named one), on a 1-based page of a PDF, the
// 1-based page it points at, in the order the file lists them (0 when the target is no page).
func internalLinks(t *testing.T, path string, page int) []int {
	t.Helper()
	f, r, err := lp.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []int
	annots := r.Page(page).V.Key("Annots")
	for i := 0; i < annots.Len(); i++ {
		a := annots.Index(i)
		if a.Key("Subtype").Name() != "Link" {
			continue
		}
		dest := a.Key("A").Key("D")
		if dest.Kind() != lp.Array {
			dest = a.Key("Dest")
		}
		if dest.Kind() != lp.Array {
			// A labeled target is a named destination: look it up in the file's name tree.
			names := r.Trailer().Key("Root").Key("Names").Key("Dests").Key("Names")
			for j := 0; j+1 < names.Len(); j += 2 {
				if names.Index(j).Text() == dest.Text() {
					dest = names.Index(j + 1)
					if dest.Kind() == lp.Dict {
						dest = dest.Key("D")
					}
				}
			}
		}
		if dest.Kind() != lp.Array {
			continue
		}
		target := 0
		for n := 1; n <= r.NumPage(); n++ {
			if r.Page(n).V.String() == dest.Index(0).String() {
				target = n
			}
		}
		out = append(out, target)
	}
	return out
}

// {top} and {toc} in the footer are links: the footer of a page after the contents holds one to
// the contents page and one to the page of the current level-2 heading.
func TestFooterTopAndTocAreLinks(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n#outline()\n#pagebreak()\n\n== Alpha\n\ntext\n#pagebreak()\nmore\n#pagebreak()\nmore\n")
	ms := `{"title":"T","page":{"footer":"{top} · {toc} · Page {page} of {pages}"},"formats":{"pdf":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	got := internalLinks(t, filepath.Join(out, "chili-book", "v1", "chili-book.pdf"), 4)
	if len(got) != 2 || got[0] != 2 || got[1] != 1 {
		t.Errorf("page 4 footer links point at pages %v, want [2 1] (the Alpha heading, the contents)", got)
	}
}

// With no outline in the document, {toc} prints nothing: no "Table of Contents" in the footer.
func TestFooterTocIsEmptyWithoutAnOutline(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n== Alpha\n\ntext\n#pagebreak()\nmore\n")
	ms := `{"title":"T","page":{"footer":"{top} · {toc} · Page {page}"},"formats":{"pdf":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	d, err := pdf.Open(filepath.Join(out, "chili-book", "v1", "chili-book.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	pg, err := d.ReadPage(2, pdf.Options{NoImages: true})
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(pg.Lines, " ")
	if strings.Contains(text, "Table of Contents") {
		t.Errorf("footer prints Table of Contents with no outline: %v", pg.Lines)
	}
	if !strings.Contains(text, "Top") {
		t.Errorf("footer lacks Top: %v", pg.Lines)
	}
}

// With no outline, {toc} links to the author's own contents table: the element labeled <contents>.
func TestFooterTocFallsBackToTheContentsLabel(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n== Table of Contents <contents>\n\nmy table\n#pagebreak()\n\n== Alpha\n\ntext\n#pagebreak()\nmore\n")
	ms := `{"title":"T","page":{"footer":"{top} · {toc} · Page {page}"},"formats":{"pdf":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	got := internalLinks(t, filepath.Join(out, "chili-book", "v1", "chili-book.pdf"), 3)
	if len(got) != 2 || got[0] != 2 || got[1] != 1 {
		t.Errorf("page 3 footer links point at pages %v, want [2 1] (Alpha, the contents heading)", got)
	}
}

// A 2-item footer puts the first text at the left margin and the second at the right margin
// (us-letter, 1in margins: x = 72pt and a right edge of 540pt).
func TestFooterListIsLeftAndRight(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\ntext\n#pagebreak()\nmore\n")
	ms := `{"title":"T","page":{"footer":["LEFTSIDE","RIGHTSIDE"]},"formats":{"pdf":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	f, r, err := lp.Open(filepath.Join(out, "chili-book", "v1", "chili-book.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	// The file lists one glyph per entry with the x where its run starts (the width is not kept).
	var glyphs []rune
	var xs []float64
	for _, tx := range r.Page(2).Content().Text {
		for _, c := range tx.S {
			glyphs = append(glyphs, c)
			xs = append(xs, tx.X)
		}
	}
	startOf := func(word string) float64 {
		i := strings.Index(string(glyphs), word)
		if i < 0 {
			t.Fatalf("footer text %q missing from %q", word, string(glyphs))
		}
		return xs[len([]rune(string(glyphs)[:i]))]
	}
	if x := startOf("LEFTSIDE"); x < 71 || x > 73 {
		t.Errorf("the left text starts at x=%.1f, want the left margin (72)", x)
	}
	// RIGHTSIDE is about 45pt wide at 9pt: flush right means it starts near 540-45.
	if x := startOf("RIGHTSIDE"); x < 485 || x > 505 {
		t.Errorf("the right text starts at x=%.1f, want it to end at the right margin (540), which is near 495", x)
	}
}

// {date} is the manuscript's "date" when it sets one, else the export day.
func TestManuscriptDateIsTheDateInTheFooter(t *testing.T) {
	testutil.RequireTools(t)
	for _, c := range []struct{ date, want string }{
		{`"date":"2020-02-02",`, "2020-02-02"},
		{``, "2026-01-01"}, // no key: the export day, here from SOURCE_DATE_EPOCH
	} {
		env, cfg := setup(t)
		env = append(env, "SOURCE_DATE_EPOCH=1767225600")
		ws := copySample(t)
		writeManuscript(t, ws, "= T\n\ntext\n#pagebreak()\nmore\n")
		ms := `{"title":"T",` + c.date + `"page":{"footer":["x","DATE {date}"]},"formats":{"pdf":{}}}`
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.errOut)
		}
		d, err := pdf.Open(filepath.Join(out, "chili-book", "v1", "chili-book.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		pg, err := d.ReadPage(2, pdf.Options{NoImages: true})
		d.Close()
		if err != nil {
			t.Fatal(err)
		}
		if text := strings.Join(pg.Lines, " "); !strings.Contains(text, "DATE "+c.want) {
			t.Errorf("manuscript date %q: footer %v, want DATE %s", c.date, pg.Lines, c.want)
		}
	}
}

// {section} is plain text, no link; {prev}, {top} and {next} link to the heading before, the current
// one and the one after, and print nothing at the ends, taking their " · " with them.
func TestHeaderFooterSectionPrevAndNextAreLinks(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n== Alpha\n\ntext\n#pagebreak()\n== Beta\n\ntext\n#pagebreak()\n== Gamma\n\ntext\n")
	ms := `{"title":"T","page":{"header":["{title}","{section}"],"footer":"{prev} · {top} · {next}"},"formats":{"pdf":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	file := filepath.Join(out, "chili-book", "v1", "chili-book.pdf")
	// page 1 holds the title and Alpha; pages 2 and 3 hold Beta and Gamma
	for page, want := range map[int][]int{1: {1, 2}, 2: {1, 2, 3}, 3: {2, 3}} {
		if got := internalLinks(t, file, page); !slices.Equal(got, want) {
			t.Errorf("page %d links point at pages %v, want %v (prev, top, next where there are some; the section title is no link)", page, got, want)
		}
	}
	d, err := pdf.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for page, c := range map[int]struct{ want, not string }{
		1: {"Top · Next", "Previous"},
		2: {"Previous · Top · Next", "··"},
		3: {"Previous · Top", "Next"},
	} {
		pg, err := d.ReadPage(page, pdf.Options{NoImages: true})
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(pg.Lines, " ")
		if !strings.Contains(text, c.want) || strings.Contains(text, c.not) || strings.HasSuffix(strings.TrimSpace(text), "·") {
			t.Errorf("page %d footer: want %q and no %q, no dangling separator: %v", page, c.want, c.not, pg.Lines)
		}
	}
}
