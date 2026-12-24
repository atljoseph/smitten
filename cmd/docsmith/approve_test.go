package docsmith

import (
	"path/filepath"
	"strings"
	"testing"
)

// docs man says a doc's first version is current from the start, and that a new draft is not
// current until someone approves it. Both must stay true of docs new.
func TestANewDraftIsNotCurrent(t *testing.T) {
	e := newEnv(t)
	ws := filepath.Join(e.work, "ws")
	for _, args := range [][]string{
		{"workspaces", "new", ws, "--config", e.config},
		{"docs", "new", "guide", "--as", "v1", "--workspace", ws, "--config", e.config},
		{"docs", "new", "guide", "--as", "v1.1", "--from", "v1", "--workspace", ws, "--config", e.config},
	} {
		if code, _, errOut := e.run(args...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	_, out, _ := e.run("workspaces", "show", ws, "--current", "--json", "--config", e.config)
	if !strings.Contains(out, `"current":"v1"`) {
		t.Errorf("the first version is no longer current after a new draft: %s", out)
	}
	_, man, _ := e.run("docs", "man")
	if !strings.Contains(man, "## When an edit needs a new draft") {
		t.Error("docs man does not say when an edit needs a new draft")
	}
}
