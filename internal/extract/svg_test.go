package extract

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// Every SVG in a page becomes a picture where it stands: one written in the text, one in a file and
// one held in the address. The same icon twice is one file, an icon that uses a part of another
// drawing has it, and a store of parts leaves nothing. Typst can draw each file.
func TestDrawingsComeIn(t *testing.T) {
	testutil.RequireTools(t)
	dir, dst := t.TempDir(), t.TempDir()
	icon := `<svg width="16" height="16" viewBox="0 0 16 16"><title>A star</title><path fill="currentColor" d="M0 0L16 16L0 16"/></svg>`
	src := `<h1>One</h1><svg style="display:none"><symbol id="s" viewBox="0 0 4 4"><circle cx="2" cy="2" r="2"/></symbol></svg>
<p>First ` + icon + ` and ` + icon + ` and <svg viewBox="0 0 4 4"><use xlink:href="#s"/></svg></p>
<p><img src="pic.svg#top" alt="A file"> <img alt="Held" src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 5 5'%3E%3Crect width='5' height='5'/%3E%3C/svg%3E"></p>
<p><svg><use href="far.svg#x"/></svg></p>`
	for f, s := range map[string]string{"s.html": src, "pic.svg": `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 9 9"><linearGradient id="g"/><rect width="9" height="9" fill="url(#g)"/></svg>`} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pandoc, _ := exec.LookPath("pandoc")
	m, err := Build(filepath.Join(dir, "s.html"), dst, Tools{Pandoc: pandoc, Env: os.Environ()}, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dst, "images", "*"))
	if len(files) != 4 || len(m.Images) != 5 {
		t.Fatalf("files %v, images %+v", files, m.Images)
	}
	b, err := os.ReadFile(filepath.Join(dst, m.Sections[0].File))
	if err != nil {
		t.Fatal(err)
	}
	if s := string(b); strings.Count(s, "#pic(\"local/image-")+strings.Count(s, "(pic(\"local/image-") != 5 || strings.Count(s, "#todo(") != 1 || !strings.Contains(s, `alt: "A star"`) {
		t.Errorf("section:\n%s", s)
	}
	typst, _ := exec.LookPath("typst")
	for _, f := range files {
		in := filepath.Join(dst, "t.typ")
		if err := os.WriteFile(in, []byte("#image(\"images/"+filepath.Base(f)+"\")"), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(typst, "compile", in, filepath.Join(dst, "t.pdf")).CombinedOutput(); err != nil {
			t.Errorf("Typst cannot draw %s: %s", filepath.Base(f), out)
		}
	}
}
