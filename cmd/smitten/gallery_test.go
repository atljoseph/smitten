package smitten

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/pagetext"
	"smitten/internal/pdf"
	"smitten/internal/settings"
	"smitten/internal/testutil"
	"smitten/internal/typsttemplates"
)

// galleryText runs a gallery command and gives the words of its PDF and how many pages it has. The samples
// are PDFs placed as pictures, so their words are not among them.
func galleryText(t *testing.T, e *env, args ...string) (string, int) {
	t.Helper()
	dest := filepath.Join(t.TempDir(), "g.pdf")
	code, out, se := e.run(append(args, "--out", dest)...)
	if code != 0 || strings.TrimSpace(out) != dest {
		t.Fatalf("%v: %d %q %q", args, code, out, se)
	}
	if code, _, se := e.run(append(args, "--out", dest)...); code != 1 || !strings.Contains(se, "already exists") {
		t.Errorf("%v: a file that exists: %d %q", args, code, se)
	}
	if code, _, _ := e.run(append(args, "nope")...); code != 2 {
		t.Errorf("%v nope: %d", args, code)
	}
	d, err := pdf.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var b strings.Builder
	for n := 1; n <= d.Pages(); n++ {
		pg, err := d.ReadPage(n, pdf.Options{})
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(strings.Join(pg.Lines, "\n") + "\n")
	}
	return b.String(), d.Pages()
}

func has(t *testing.T, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("no %q in:\n%s", w, text)
		}
	}
}

// Every built-in theme takes the one sample. A workspace's own come first, and one that is broken shows its
// error and does not stop the rest.
func TestThemesGallery(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	text, _ := galleryText(t, e, "themes", "gallery", "--config", e.config)
	has(t, text, "smit-booklet", "smit-brochure", "smit-card", "smit-default", "smit-program", "smit-slides")
	if strings.Contains(text, "did not work") || strings.Contains(text, "own") {
		t.Errorf("a built-in theme did not take the sample:\n%s", text)
	}
	ws := filepath.Join(e.work, "docs")
	for _, a := range [][]string{{"workspaces", "new", ws, "--name", "mine"}, {"themes", "new", "--name", "smit-default", "--from", "smit-default", "--workspace", ws}} {
		if code, _, se := e.run(append(a, "--config", e.config)...); code != 0 {
			t.Fatal(se)
		}
	}
	put(t, filepath.Join(ws, "themes", "broken", "template.typ"), "#let conf(s, body) = panic(\"the broken one\")\n")
	text, _ = galleryText(t, e, "themes", "gallery", "--workspace", ws, "--config", e.config)
	has(t, text, "did not work", "the broken one", "smit-slides")
	if strings.Count(text, "did not work") != 1 || strings.Count(text, `"theme": "smit-default"`) != 2 {
		t.Errorf("only the broken theme fails, and the workspace's smit-default is beside the built-in:\n%s", text)
	}
	if a, b := strings.Index(text, "own"), strings.Index(text, "Built in"); a < 0 || b < a {
		t.Errorf("the workspace's own are first: %d, %d", a, b)
	}
}

// Every header and footer is there with its text, and so is every placeholder.
func TestHeadersAndFootersGallery(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	if code, _, se := e.run("workspaces", "new", ws, "--name", "mine", "--config", e.config); code != 0 {
		t.Fatal(se)
	}
	if err := os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte(`{"headers": {"smit-header-nav": "Mine {title}"}, "footers": {"plain": "Page {page} of {pages}"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for kind, own := range map[string]string{pagetext.Headers: "Mine {title}", pagetext.Footers: `"footer": "plain"`} {
		text, _ := galleryText(t, e, "themes", kind, "gallery", "--config", e.config)
		has(t, text, pagetext.Names(kind)...)
		for _, p := range settings.Placeholders {
			has(t, text, "{"+p.Name+"}")
		}
		if strings.Contains(text, own) {
			t.Errorf("%s: a workspace's own without --workspace", kind)
		}
		text, _ = galleryText(t, e, "themes", kind, "gallery", "--workspace", ws, "--config", e.config)
		has(t, text, own, "Built in", pagetext.Default(kind))
	}
}

func TestTemplatesGallery(t *testing.T) {
	testutil.RequireTools(t)
	text, _ := galleryText(t, newEnv(t), "syntax", "templates", "gallery")
	has(t, strings.ReplaceAll(text, "\n", ""), "smitten docs new <doc>")
	has(t, text, typsttemplates.Names()...)
}
