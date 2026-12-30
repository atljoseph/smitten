package export

import (
	"math"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/pdf"
	"smitten/internal/settings"
	"smitten/internal/testutil"
)

func near(a, b float64) bool { return math.Abs(a-b) < 0.6 }

// A small page is made as large as fits, in the middle, and the sheet turns for a wide one.
func TestFitSheetsFillsThePaperAndCutsNothing(t *testing.T) {
	got := fitSheets([2]float64{612, 792}, [][2]float64{{396, 612}, {612, 396}, {1224, 1584}}, nil, nil)
	for i, want := range []struct{ w, h, x, y, pw, ph float64 }{
		{612, 792, 49.8, 0, 512.5, 792},
		{792, 612, 0, 49.8, 792, 512.5},
		{612, 792, 0, 0, 612, 792},
	} {
		s := got[i]
		p := s.Pages[0]
		if p.Page != i+1 || !near(s.Width, want.w) || !near(s.Height, want.h) || !near(p.X, want.x) || !near(p.Y, want.y) || !near(p.Width, want.pw) || !near(p.Height, want.ph) {
			t.Errorf("page %d: %+v, want %+v", i+1, s, want)
		}
	}
	if s := fitSheets([2]float64{612, 792}, [][2]float64{{612, 792}, {792, 612}}, nil, nil); s != nil {
		t.Errorf("pages of the paper's size were placed again: %+v", s)
	}
}

const linkedPages = "= First\n\n#link(\"https://example.com/a\")[Away] and #link(<second>)[down]\n\n#pagebreak()\n== Second <second>\n\nWords\n"

// The pdf comes out on the sheet with one page on each, and its text, bookmarks and links still work.
func TestSheetKeepsTextBookmarksAndLinks(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	smallDoc(t, ws, `{"title":"Small","formats":{"pdf":{"papersize":"us-digest","sheet":"us-letter"},"html":false}}`)
	writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"), linkedPages)
	if r := call(t, env, cfg, "small", "--workspace", ws, "--out", out); r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
	}
	if r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--sheet", "us-digest"); r.code != 0 || strings.TrimSpace(r.out) != filepath.Join(out, "small", "small-v1-us-digest.pdf") {
		t.Fatalf("exit %d, printed %q, stderr %q", r.code, r.out, r.errOut)
	}
	read := func(name string) (sizes [][2]float64, marks []pdf.Bookmark, links []pdf.LinkBox) {
		d, err := pdf.Open(filepath.Join(out, "small", name))
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		p, err := d.ReadPage(2, pdf.Options{})
		if err != nil || !strings.Contains(strings.Join(p.Lines, " "), "Words") {
			t.Errorf("%s: page 2 reads %q (%v)", name, p.Lines, err)
		}
		return d.Sizes(), d.Bookmarks(), d.LinkBoxes()
	}
	small, marks, links := read("small-v1-us-digest.pdf")
	large, bigMarks, bigLinks := read("small-v1-us-letter.pdf")
	if len(small) != 2 || small[0] != [2]float64{396, 612} || len(large) != 2 || large[0] != [2]float64{612, 792} {
		t.Fatalf("the pages are %v and %v", small, large)
	}
	if len(marks) != 2 || len(bigMarks) != 2 || len(links) != 2 || len(bigLinks) != 2 {
		t.Fatalf("bookmarks %v and %v, links %v and %v", marks, bigMarks, links, bigLinks)
	}
	// Typst opens a heading a little above its line, by a distance that does not grow with the page
	const k = 792.0 / 612
	for i, m := range marks {
		b := bigMarks[i]
		if b.Title != m.Title || b.Level != m.Level || b.Page != m.Page || math.Abs(b.Y-k*m.Y) > 12 {
			t.Errorf("the bookmark %+v became %+v", m, b)
		}
	}
	for i, l := range links {
		b := bigLinks[i]
		if b.URL != l.URL || b.Page != l.Page || b.ToPage != l.ToPage || !near(b.X, k*l.X) || !near(b.Y, k*l.Y) || !near(b.Width, k*l.Width) || l.URL == "" && math.Abs(b.ToY-k*l.ToY) > 12 {
			t.Errorf("the link %+v became %+v", l, b)
		}
	}
}

func TestSheetFlagIsForThePdfAndAKnownPaper(t *testing.T) {
	env, cfg := setup(t)
	ws := copySample(t)
	for want, args := range map[string][]string{
		"--sheet must be":        {"--sheet", "../x"},
		"--sheet is for the pdf": {"--sheet", "a4", "--format", "html"},
	} {
		if r := call(t, env, cfg, append(args, "--workspace", ws)...); r.code != 2 || !strings.Contains(r.errOut, want) {
			t.Errorf("%v: exit %d, stderr %q", args, r.code, r.errOut)
		}
	}
}

// A PDF on a sheet is the doc's pdf: open finds it under its own name.
func TestOpenFindsThePdfOnItsSheet(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	smallDoc(t, ws, `{"title":"Small","formats":{"pdf":{"papersize":"us-digest","sheet":"us-letter"},"html":false}}`)
	r := call(t, env, cfg, "small", "--workspace", ws)
	made := strings.TrimSpace(r.out)
	if r.code != 0 || filepath.Base(made) != "small-v1-us-letter.pdf" {
		t.Fatalf("exit %d, printed %q, stderr %q", r.code, r.out, r.errOut)
	}
	if !settings.HasExports(filepath.Dir(made), "small", "v1") {
		t.Error("the doc does not count as exported")
	}
	if code, so, se := openRun(t, "small", "--workspace", ws, "--config", cfg); code != 0 || !strings.Contains(so, made) {
		t.Errorf("open: exit %d, stdout %q, stderr %q", code, so, se)
	}
}

// look.typ is not in the program: the cold reads run it as a file. It reads the folder of pages that an
// export wrote, a booklet's sheets and a PDF.
func TestLookReadsWhatExportWrites(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	smallDoc(t, ws, `{"title":"Small","formats":{"pdf":{}}}`, "One", "Two")
	for _, f := range []string{"pdf", "png", settings.PNGBooklet} {
		if r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", f); r.code != 0 {
			t.Fatalf("%s: exit %d, stderr %q", f, r.code, r.errOut)
		}
	}
	for _, doc := range []string{"small-v1.pdf", "small-v1-png", "small-v1-png-booklet"} {
		cmd := exec.Command("typst", "compile", "--root", "/", "look.typ", filepath.Join(out, "look.png"),
			"--input", "doc="+filepath.Join(out, "small", doc), "--input", "from=1", "--input", "to=2")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", doc, err, b)
		}
	}
}
