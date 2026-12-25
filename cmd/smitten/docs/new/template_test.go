package new

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/typsttemplates"
)

func TestTemplateIsTheManuscriptByteForByte(t *testing.T) {
	for _, n := range typsttemplates.Names() {
		want, _ := typsttemplates.Get(n)
		ws := workspace(t)
		code, lines, se := newDocRun(t, ws, "d", "--as", "v1", "--template", n)
		if code != 0 || len(lines) != 1 {
			t.Fatalf("%s: %d %v %s", n, code, lines, se)
		}
		if b, _ := os.ReadFile(filepath.Join(lines[0], "manuscript.typ")); string(b) != want {
			t.Errorf("%s: manuscript.typ is not the template", n)
		}
	}
}

// Everything but manuscript.typ is what a doc without --template gets.
func TestTemplateChangesOnlyTheManuscript(t *testing.T) {
	plain, withT := workspace(t), workspace(t)
	if code, _, se := newDocRun(t, plain, "d", "--as", "v1", "--title", "T"); code != 0 {
		t.Fatal(se)
	}
	if code, _, se := newDocRun(t, withT, "d", "--as", "v1", "--title", "T", "--template", "charged-ieee"); code != 0 {
		t.Fatal(se)
	}
	a, b := tree(t, plain), tree(t, withT)
	if strings.Join(a, "\n") != strings.Join(b, "\n") {
		t.Fatalf("trees differ:\n%v\n%v", a, b)
	}
	for _, f := range a {
		if strings.HasSuffix(f, "manuscript.typ") || strings.HasSuffix(f, "manuscript.smit.json") {
			continue
		}
		x, _ := os.ReadFile(filepath.Join(plain, filepath.FromSlash(f)))
		y, _ := os.ReadFile(filepath.Join(withT, filepath.FromSlash(f)))
		if string(x) != string(y) {
			t.Errorf("%s differs", f)
		}
	}
}

func TestTemplateRefusals(t *testing.T) {
	ws := workspace(t)
	if code, _, se := newDocRun(t, ws, "d", "--as", "v2", "--from", "v1", "--template", "charged-ieee"); code != 2 || !strings.Contains(se, "--template goes with a new doc only") {
		t.Errorf("with --from: %d %s", code, se)
	}
	code, _, se := newDocRun(t, ws, "d", "--as", "v1", "--template", "nope")
	if code != 2 || !strings.Contains(se, `unknown template "nope"`) || !strings.Contains(se, "charged-ieee") {
		t.Errorf("unknown: %d %s", code, se)
	}
	if got := tree(t, ws); len(got) != 1 {
		t.Errorf("a refused command left files: %v", got)
	}
}

// Pandoc cannot read either template, so a doc made from one exports pdf only, and
// otherwise holds what a doc without --template holds.
func TestTemplateDocExportsPdfOnly(t *testing.T) {
	plain := workspace(t)
	if code, _, se := newDocRun(t, plain, "d", "--as", "v1", "--title", "T"); code != 0 {
		t.Fatal(se)
	}
	read := func(ws string) map[string]any {
		b, err := os.ReadFile(filepath.Join(ws, "documents", "d", "v1", "manuscript.smit.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	base := read(plain)
	if _, has := base["formats"]; has {
		t.Fatal("a plain doc sets formats")
	}
	for _, n := range typsttemplates.Names() {
		ws := workspace(t)
		if code, _, se := newDocRun(t, ws, "d", "--as", "v1", "--title", "T", "--template", n); code != 0 {
			t.Fatal(se)
		}
		got := read(ws)
		f, _ := got["formats"].(map[string]any)
		if _, ok := f["pdf"]; !ok || len(f) != 1 {
			t.Errorf("%s: formats = %v, want only pdf", n, got["formats"])
		}
		delete(got, "formats")
		delete(got, "theme")
		delete(got, "page")
		if a, b := fmt.Sprint(got), fmt.Sprint(base); a != b {
			t.Errorf("%s: the rest of manuscript.smit.json changed:\n%s\n%s", n, a, b)
		}
	}
}

// A template that names a theme, or is bare, writes that into the new doc's manuscript.smit.json. The
// one-page templates and the letter are bare, so a workspace's footer is not printed on them.
func TestTemplateWritesItsThemeAndPage(t *testing.T) {
	bare := map[string]bool{"flyer": true, "certificate": true, "card-sheet": true, "appreciated-letter": true}
	for _, i := range typsttemplates.List() {
		ws := workspace(t)
		code, lines, se := newDocRun(t, ws, "d", "--as", "v1", "--template", i.Name)
		if code != 0 || len(lines) != 1 {
			t.Fatalf("%s: %d %v %s", i.Name, code, lines, se)
		}
		b, err := os.ReadFile(filepath.Join(lines[0], "manuscript.smit.json"))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		if got, _ := m["theme"].(string); got != i.Theme {
			t.Errorf("%s: theme = %q, want %q", i.Name, got, i.Theme)
		}
		if got := fmt.Sprint(m["page"]); (got == "map[footer:false header:false]") != bare[i.Name] {
			t.Errorf("%s: page = %s, bare %v", i.Name, got, bare[i.Name])
		}
	}
}
