package smitten

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/fonts"
	"smitten/internal/pdf"
	"smitten/internal/testutil"
)

// The gallery has only the fonts that are there, and a note names the others. --download asks for those, and
// one that does not come leaves the PDF with the rest and code 1.
func TestFontsGallery(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	old := fonts.Fetch
	t.Cleanup(func() { fonts.Fetch = old })
	asked := 0
	fonts.Fetch = func(string) ([]byte, error) { asked++; return nil, os.ErrDeadlineExceeded }
	dest := filepath.Join(e.work, "f.pdf")
	code, out, se := e.run("themes", "fonts", "gallery", "--out", dest, "--config", e.config)
	if code != 0 || strings.TrimSpace(out) != dest || asked != 0 || !strings.Contains(se, "15 of smitten's 15 fonts") || !strings.Contains(se, "smit-modern") {
		t.Fatalf("%d %q %q, %d downloads", code, out, se, asked)
	}
	d, err := pdf.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var text strings.Builder
	for n := 1; n <= d.Pages(); n++ {
		pg, err := d.ReadPage(n, pdf.Options{})
		if err != nil {
			t.Fatal(err)
		}
		text.WriteString(strings.Join(pg.Lines, "\n") + "\n")
	}
	for w, want := range map[string]bool{"Libertinus Serif": true, "Chili Recipe Book": true, "Inter": false, "Open Sans": false} {
		if strings.Contains(text.String(), w) != want {
			t.Errorf("%s in the gallery: %v, want %v", w, !want, want)
		}
	}
	again := filepath.Join(e.work, "g.pdf")
	code, out, se = e.run("themes", "fonts", "gallery", "--download", "--out", again, "--config", e.config)
	if _, err := os.Stat(again); code != 1 || err != nil || strings.TrimSpace(out) != again || strings.Count(se, "could not download") != len(fonts.Set)+len(fonts.Extra) {
		t.Errorf("--download with no network: %d %v %q %q", code, err, out, se)
	}
	if code, _, se := e.run("themes", "fonts", "gallery", "--out", dest, "--config", e.config); code != 1 || !strings.Contains(se, "already exists") {
		t.Errorf("a file that exists: %d %q", code, se)
	}
}
