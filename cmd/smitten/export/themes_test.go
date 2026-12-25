package export

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	lp "github.com/ledongthuc/pdf"

	"smitten/internal/testutil"
)

// themedDoc makes a copy of the sample workspace whose chili-book version uses a theme, holds the
// given manuscript and asks for the given formats.
func themedDoc(t *testing.T, theme, formats, body string) string {
	t.Helper()
	ws := copySample(t)
	writeManuscript(t, ws, body)
	ms := `{"title":"T","theme":"` + theme + `","formats":` + formats + `}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	return ws
}

func exportThemed(t *testing.T, ws string) (string, result) {
	t.Helper()
	env, cfg := setup(t)
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out)
	return filepath.Join(out, "chili-book", "v1", "chili-book.pdf"), r
}

// pageBox is the width and height of a pdf page in points.
func pageBox(t *testing.T, r *lp.Reader, n int) (float64, float64) {
	t.Helper()
	mb := r.Page(n).V.Key("MediaBox")
	return mb.Index(2).Float64() - mb.Index(0).Float64(), mb.Index(3).Float64() - mb.Index(1).Float64()
}

// markX is the x where word starts on a page. The file lists one glyph per entry with the x of its run.
func markX(t *testing.T, r *lp.Reader, n int, word string) float64 {
	t.Helper()
	var glyphs []rune
	var xs []float64
	for _, tx := range r.Page(n).Content().Text {
		for _, c := range tx.S {
			glyphs = append(glyphs, c)
			xs = append(xs, tx.X)
		}
	}
	i := strings.Index(string(glyphs), word)
	if i < 0 {
		t.Fatalf("page %d has no %q in %q", n, word, string(glyphs))
	}
	return xs[len([]rune(string(glyphs)[:i]))]
}

const programBody = "FRONTMARK\n\n#pagebreak()\n\nLEFTMARK\n\n#pagebreak()\n\nRIGHTMARK\n\n#pagebreak()\n\nBACKMARK\n"

// The program theme imposes the 4 panels, written in reading order, on 2 landscape letter pages:
// page 1 is back | front, page 2 is inside left | inside right.
func TestProgramThemeImposesFourPanelsOnTwoPages(t *testing.T) {
	testutil.RequireTools(t)
	file, r := exportThemed(t, themedDoc(t, "smit-program", `{"pdf":{}}`, programBody))
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	f, pr, err := lp.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if pr.NumPage() != 2 {
		t.Fatalf("%d pages, want 2", pr.NumPage())
	}
	for n := 1; n <= 2; n++ {
		if w, h := pageBox(t, pr, n); w < 791 || w > 793 || h < 611 || h > 613 {
			t.Errorf("page %d is %.1f x %.1f pt, want 792 x 612 (letter, landscape)", n, w, h)
		}
	}
	const fold = 396.0
	for _, c := range []struct {
		page int
		word string
		left bool
	}{{1, "BACKMARK", true}, {1, "FRONTMARK", false}, {2, "LEFTMARK", true}, {2, "RIGHTMARK", false}} {
		if x := markX(t, pr, c.page, c.word); (x < fold) != c.left {
			t.Errorf("%s on page %d starts at x=%.1f; want it on the %s of the fold (x=%.0f)", c.word, c.page, x, map[bool]string{true: "left", false: "right"}[c.left], fold)
		}
	}
}

// Five panels, or a panel too tall for its 5.5in x 8.5in, stops the export with a message that names it.
func TestProgramThemeRefusesWrongPanelsAndOverflow(t *testing.T) {
	testutil.RequireTools(t)
	for name, c := range map[string]struct{ body, want string }{
		"five panels": {programBody + "\n#pagebreak()\n\nEXTRA\n", "found 5"},
		"overflow":    {"FRONTMARK\n\n#pagebreak()\n\n#v(9in)\n\n#pagebreak()\n\nRIGHTMARK\n\n#pagebreak()\n\nBACKMARK\n", "inside left panel is"},
	} {
		_, r := exportThemed(t, themedDoc(t, "smit-program", `{"pdf":{}}`, c.body))
		if r.code == 0 || !strings.Contains(r.errOut, c.want) {
			t.Errorf("%s: exit %d, stderr %q, want a failure holding %q", name, r.code, r.errOut, c.want)
		}
	}
}

// The card is a front and a back, 5in x 3in each; text that runs on to a third page stops the export.
func TestCardThemeIsTwoIndexCardPages(t *testing.T) {
	testutil.RequireTools(t)
	file, r := exportThemed(t, themedDoc(t, "smit-card", `{"pdf":{}}`, "FRONTMARK\n\n#pagebreak()\n\nBACKMARK\n"))
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	f, pr, err := lp.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if pr.NumPage() != 2 {
		t.Fatalf("%d pages, want 2", pr.NumPage())
	}
	for n := 1; n <= 2; n++ {
		if w, h := pageBox(t, pr, n); w < 359 || w > 361 || h < 215 || h > 217 {
			t.Errorf("page %d is %.1f x %.1f pt, want 360 x 216 (5in x 3in)", n, w, h)
		}
	}
	markX(t, pr, 1, "FRONTMARK")
	markX(t, pr, 2, "BACKMARK")

	_, r = exportThemed(t, themedDoc(t, "smit-card", `{"pdf":{}}`, "FRONTMARK\n\n#pagebreak()\n\nBACKMARK\n\n#lorem(700)\n"))
	if r.code == 0 || !strings.Contains(r.errOut, "the card holds a front and a back") {
		t.Errorf("a card that runs on: exit %d, stderr %q", r.code, r.errOut)
	}
}

// docx is not supported by the themes made for print, nor pptx by any but the slides: an export is
// refused as an unknown theme, naming the missing file.
func TestPrintThemesRefuseDocxAndPptx(t *testing.T) {
	env, cfg := setup(t)
	for _, theme := range []string{"smit-program", "smit-card", "smit-brochure", "smit-slides", "smit-booklet"} {
		for format, file := range map[string]string{"docx": "reference.docx", "pptx": "reference.pptx"} {
			if theme == "smit-slides" && format == "pptx" {
				continue
			}
			ws := themedDoc(t, theme, `{"`+format+`":{}}`, "x\n")
			r := call(t, env, cfg, "chili-book", "--workspace", ws, "--out", t.TempDir())
			if r.code != 1 || !strings.Contains(r.errOut, "error unknown-theme") || !strings.Contains(r.errOut, "has no "+file) {
				t.Errorf("%s as %s: exit %d, stderr %q", theme, format, r.code, r.errOut)
			}
		}
	}
}

// The html of the themes made for print is one plain page: every panel in manuscript order, no
// folding, no bars even when the manuscript sets a header and a footer, in the one column.
func TestPrintThemesExportHTMLInReadingOrder(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for theme, body := range map[string]string{
		"smit-program":  "== Front cover\n\nfirst\n\n#pagebreak()\n\n== Inside left\n\nsecond\n\n#pagebreak()\n\n== Inside right\n\nthird\n\n#pagebreak()\n\n== Back\n\nfourth\n",
		"smit-card":     "== Front side\n\nfirst\n\n#pagebreak()\n\n== Back side\n\nsecond\n",
		"smit-brochure": "== Front cover\n\nfirst\n\n#pagebreak()\n\n== Inside flap\n\nsecond\n\n#pagebreak()\n\n== Inside left\n\nthird\n\n#pagebreak()\n\n== Inside middle\n\nfourth\n\n#pagebreak()\n\n== Inside right\n\nfifth\n\n#pagebreak()\n\n== Back\n\nsixth\n",
		"smit-slides":   "== First slide\n\nfirst\n\n#pagebreak()\n\n== Second slide\n\nsecond\n",
		"smit-booklet":  "== Front cover\n\nfirst\n\n#pagebreak()\n\n== Inside\n\nsecond\n\n#pagebreak()\n\n== Back cover\n\nthird\n",
	} {
		ws := copySample(t)
		writeManuscript(t, ws, body)
		ms := `{"title":"T","theme":"` + theme + `","page":{"header":"H","footer":"F"},"formats":{"html":{}}}`
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", theme, r.code, r.errOut)
		}
		b, err := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.html"))
		if err != nil {
			t.Fatal(err)
		}
		page, last := string(b), -1
		for _, h := range regexp.MustCompile(`<h2[^>]*>([^<]+)</h2>`).FindAllStringSubmatch(page, -1) {
			i := strings.Index(page, h[0])
			if i < last {
				t.Errorf("%s: %q is out of order", theme, h[1])
			}
			last = i
		}
		for _, want := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(body, "\n", " "), "#pagebreak()", ""), "== ")[1:] {
			name := strings.TrimSpace(strings.SplitN(want, "  ", 2)[0])
			if !strings.Contains(page, ">"+name+"</h2>") {
				t.Errorf("%s: the panel heading %q is missing", theme, name)
			}
		}
		if strings.Contains(page, `class="bar`) || !strings.Contains(page, `<main id="doc">`) {
			t.Errorf("%s: the page has bars or lacks the one column", theme)
		}
	}
}
