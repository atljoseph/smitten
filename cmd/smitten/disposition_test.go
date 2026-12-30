package smitten

import (
	"path/filepath"
	"strings"
	"testing"
)

// config says which level set the disposition, and roles show says the one a role file sets.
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
	if out := run("roles", "show", "mine"); !strings.Contains(out, "(weight standard, reads manuscript, disposition roast):") {
		t.Errorf("roles show:\n%s", out)
	}
	put(t, filepath.Join(ws, "roles", "mine.json"), `{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skeptic"}`)
	if out := run("roles", "show", "mine"); !strings.Contains(out, "(weight standard, reads manuscript):") {
		t.Errorf("roles show with none set:\n%s", out)
	}
}
