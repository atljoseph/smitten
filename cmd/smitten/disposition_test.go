package smitten

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// config says which level set the disposition. roles show says the one a role file or its built-in sets, or the default
// with a star, as for a group: it takes neither from its members.
func TestConfigAndRolesShowSayTheDisposition(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	run := func(args ...string) string {
		t.Helper()
		code, out, errOut := e.run(append(args, "--workspace", ws, "--config", e.config)...)
		if code != 0 {
			t.Fatalf("%v: %d %s%s", args, code, out, errOut)
		}
		return out
	}
	if out := run("config", "guide", "v1"); strings.Contains(out, "reviewerDispositionDefault") {
		t.Errorf("none is set by default:\n%s", out)
	}
	put(t, filepath.Join(ws, "work.smit.json"), `{"reviewerDispositionDefault": "easy"}`)
	put(t, filepath.Join(ws, "documents", "guide", "doc.smit.json"), `{"current": "v1", "reviewerDispositionDefault": "hard"}`)
	if out := run("config", "guide", "v1"); !strings.Contains(out, `reviewerDispositionDefault: "hard" (from doc, over workspace)`) {
		t.Errorf("config:\n%s", out)
	}
	put(t, filepath.Join(ws, "roles", "mine.json"), `{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skeptic", "disposition": "roast"}`)
	if out := run("roles", "show", "mine"); !strings.Contains(out, "(weight standard, disposition roast, reads manuscript):") {
		t.Errorf("roles show:\n%s", out)
	}
	put(t, filepath.Join(ws, "roles", "mine.json"), `{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skeptic"}`)
	if out := run("roles", "show", "mine"); !strings.Contains(out, "(weight standard, disposition hard, reads manuscript):") {
		t.Errorf("roles show with the built-in's own:\n%s", out)
	}
	const own = `{"type": "reviewer", "description": "d", "members": [{"reviewer": "smit-reviewer-skeptic", "weight": 1}, {"reviewer": "smit-reviewer-skimmer", "weight": 1}]`
	put(t, filepath.Join(ws, "roles", "mine.json"), own+`}`)
	if out := run("roles", "show", "mine"); !strings.Contains(out, "(weight *standard, disposition *fair, reads manuscript; * is a default, which a setting can change):") {
		t.Errorf("roles show with none set:\n%s", out)
	}
	put(t, filepath.Join(ws, "roles", "mine.json"), own+`, "disposition": "fair"}`)
	if out := run("roles", "show", "mine"); !strings.Contains(out, "(weight *standard, disposition fair, reads manuscript; * is a default") {
		t.Errorf("roles show with no weight set:\n%s", out)
	}
}

// An error names the section and the line the author wrote: Pandoc reads one joined file nobody else sees, and an
// export adds marks to it that move the lines. A doc Typst cannot compile gives no warning about smitten's own file.
func TestAnErrorNamesTheLineTheAuthorWrote(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	v1 := filepath.Join(ws, "documents", "guide", "v1")
	put(t, filepath.Join(v1, "manuscript.typ"), "= T\n\n#outline()\n\n#include \"sections/010-a.typ\"\n")
	put(t, filepath.Join(v1, "sections", "010-a.typ"), "== A\n\nWords.\n\n#nosuch(\"x\")\n")
	for _, args := range [][]string{{"vet", "guide"}, {"export", "guide", "--format", "html", "--out", t.TempDir()}} {
		_, out, errOut := e.run(append(args, "--workspace", ws, "--config", e.config)...)
		if all := out + errOut; !strings.Contains(all, "pandoc-read sections/010-a.typ: ") || !strings.Contains(all, "line 5, column 2") || strings.Contains(all, "flat.typ") {
			t.Errorf("%s does not name the author's line:\n%s", args[0], all)
		}
	}
	put(t, filepath.Join(v1, "sections", "010-a.typ"), "== A\n\n#text(fill: 3)[x]\n")
	if _, out, _ := e.run("vet", "guide", "--workspace", ws, "--config", e.config); !strings.Contains(out, "typst-error") || !strings.Contains(out, "sections/010-a.typ:3") || strings.Contains(out, "show page") {
		t.Errorf("vet on a doc Typst cannot compile:\n%s", out)
	}
}
