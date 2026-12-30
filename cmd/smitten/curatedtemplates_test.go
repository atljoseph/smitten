package smitten

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/pdf"
	"smitten/internal/testutil"
	"smitten/internal/typsttemplates"
)

// Each curated template starts a doc that vets without an error, exports to html, and exports to a pdf of
// the pages its layout needs, with the theme it names.
func TestCuratedTemplatesMakeDocsThatVetAndExport(t *testing.T) {
	testutil.RequireTools(t)
	pages := map[string]int{"program": 2, "study-card": 2, "brochure": 2, "booklet": 2, "slides": 4, "certificate": 1, "card-sheet": 1, "business-cards": 4, "appreciated-letter": 1, "charged-ieee": 1,
		"flyer": 0, "checklist": 0, "plain-sheet": 0} // 0: at least 1
	for _, i := range typsttemplates.List() {
		if !i.Curated() {
			continue
		}
		t.Run(i.Name, func(t *testing.T) {
			e := newEnv(t)
			ws := filepath.Join(e.work, "docs")
			if code, out, se := e.run("workspaces", "new", ws, "--name", "mine", "--config", e.config); code != 0 {
				t.Fatalf("workspaces new: %d %s%s", code, out, se)
			}
			code, out, se := e.run("docs", "new", "d", "--as", "v1", "--template", i.Name, "--workspace", ws, "--config", e.config)
			if code != 0 {
				t.Fatalf("docs new: %d %s", code, se)
			}
			ver := strings.TrimSpace(out)
			want, _ := typsttemplates.Get(i.Name)
			if b, _ := os.ReadFile(filepath.Join(ver, "manuscript.typ")); string(b) != want {
				t.Error("manuscript.typ is not the template")
			}
			ms, _ := os.ReadFile(filepath.Join(ver, "manuscript.smit.json"))
			if has := strings.Contains(string(ms), `"theme"`); has != (i.Theme != "") || (i.Theme != "" && !strings.Contains(string(ms), `"theme": "`+i.Theme+`"`)) {
				t.Errorf("theme %q, manuscript.smit.json:\n%s", i.Theme, ms)
			}
			code, out, se = e.run("vet", "d", "--workspace", ws, "--config", e.config)
			t.Logf("vet: exit %d\n%s%s", code, out, se)
			if code == 1 || code == 2 {
				t.Errorf("vet failed: %d %s%s", code, out, se)
			}
			o := filepath.Join(e.work, "exports")
			if code, out, se := e.run("export", "d", "--format", "pdf", "--out", o, "--workspace", ws, "--config", e.config); code != 0 {
				t.Fatalf("export: %d %s%s", code, out, se)
			}
			if code, out, se := e.run("export", "d", "--format", "html", "--out", o, "--workspace", ws, "--config", e.config); code != 0 {
				t.Errorf("export to html: %d %s%s", code, out, se)
			}
			d, err := pdf.Open(filepath.Join(o, "d", "d-v1.pdf"))
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			if n := d.Pages(); n < 1 || (pages[i.Name] > 0 && n != pages[i.Name]) {
				t.Errorf("%d pages, want %d", n, pages[i.Name])
			}
		})
	}
}

// The panels of a folded sheet are fixed. The template says how many and how to leave one blank, and both hold.
func TestAFoldedTemplateSaysItsPanels(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	if code, out, se := e.run("workspaces", "new", ws, "--name", "mine", "--config", e.config); code != 0 {
		t.Fatalf("workspaces new: %d %s%s", code, out, se)
	}
	for name, says := range map[string]string{"program": "Keep all four", "brochure": "Keep all six"} {
		text, _ := typsttemplates.Get(name)
		if !strings.Contains(text, says+": for a blank one, write only ~ in it.") {
			t.Errorf("%s does not say its panels", name)
		}
		code, out, se := e.run("docs", "new", name, "--as", "v1", "--template", name, "--workspace", ws, "--config", e.config)
		if code != 0 {
			t.Fatalf("docs new: %d %s", code, se)
		}
		panels := strings.Split(text, "#pagebreak()")
		panels[1] = "\n\n~\n\n"
		if err := os.WriteFile(filepath.Join(strings.TrimSpace(out), "manuscript.typ"), []byte(strings.Join(panels, "#pagebreak()")), 0o644); err != nil {
			t.Fatal(err)
		}
		if code, out, se := e.run("export", name, "--format", "pdf", "--out", filepath.Join(e.work, "exports"), "--workspace", ws, "--config", e.config); code != 0 {
			t.Errorf("%s with a blank panel: %d %s%s", name, code, out, se)
		}
	}
}
