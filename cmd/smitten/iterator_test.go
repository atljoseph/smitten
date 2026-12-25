package smitten

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// The iterator setting is read at the workspace, the doc and the version, the most local winning.
// config says which level set it, roles list --doc and usedBy show it, and "" turns it off.
func TestIteratorSettingCascades(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	const sw, ps = "smit-iterator-strunk-and-white", "smit-iterator-plain-spoken"
	work := filepath.Join(ws, "work.smit.json")
	doc := filepath.Join(ws, "documents", "guide", "doc.smit.json")
	ms := filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json")
	run := func(args ...string) string {
		t.Helper()
		code, out, errOut := e.run(append(args, "--workspace", ws, "--config", e.config)...)
		if code != 0 {
			t.Fatalf("%v: %d %s%s", args, code, out, errOut)
		}
		return out
	}
	if out := run("config", "guide", "v1"); strings.Contains(out, "iterator") {
		t.Errorf("no iterator is set by default:\n%s", out)
	}
	put(t, work, `{"iterator": "`+sw+`"}`)
	if out := run("config", "guide", "v1"); !strings.Contains(out, `iterator: "`+sw+`" (from workspace)`) {
		t.Errorf("workspace level:\n%s", out)
	}
	put(t, doc, `{"current": "v1", "iterator": "`+ps+`"}`)
	if out := run("config", "guide", "v1"); !strings.Contains(out, `iterator: "`+ps+`" (from doc, over workspace)`) {
		t.Errorf("doc level:\n%s", out)
	}
	if out := run("roles", "list", "--doc", "guide"); !strings.Contains(testutil.Cells(out), "\n"+ps+"  doc.smit.json  built-in\n") || strings.Contains(out, sw) {
		t.Errorf("roles list --doc:\n%s", out)
	}
	if out := run("roles", "show", ps); !strings.Contains(out, "guide/v1") || !strings.Contains(out, "Keeps the jokes and the odd phrasing") {
		t.Errorf("roles show:\n%s", out)
	}
	put(t, ms, `{"title": "G", "iterator": "`+sw+`"}`)
	if out := run("config", "guide", "v1", "--json"); !strings.Contains(out, `"value": "`+sw+`",
      "from": "manuscript"`) {
		t.Errorf("manuscript level:\n%s", out)
	}
	put(t, ms, `{"title": "G", "iterator": ""}`)
	if out := run("roles", "list", "--doc", "guide"); strings.Contains(out, "iterator") {
		t.Errorf("an empty name turns the iterator off:\n%s", out)
	}
}

// vet refuses a name that is no role, or no iterator, in the file that sets it.
func TestVetChecksTheIterator(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	work := filepath.Join(ws, "work.smit.json")
	ms := filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json")
	vet := func() (int, string) {
		code, out, errOut := e.run("vet", "guide", "--workspace", ws, "--config", e.config)
		return code, out + errOut
	}
	put(t, work, `{"iterator": "ghost"}`)
	if code, out := vet(); code != 1 || !strings.Contains(out, "work.smit.json") || !strings.Contains(out, `iterator names "ghost", which is neither a file in the doc's roles/ or the workspace's roles/ nor a built-in iterator`) {
		t.Errorf("unknown name: %d %s", code, out)
	}
	put(t, ms, `{"title": "G", "iterator": "parent"}`)
	if code, out := vet(); code != 1 || !strings.Contains(out, "manuscript.smit.json") || !strings.Contains(out, `iterator names "parent", which is a reviewer role, not an iterator`) {
		t.Errorf("wrong type: %d %s", code, out)
	}
	put(t, ms, `{"title": "G", "iterator": "smit-iterator-plain-spoken"}`)
	if code, out := vet(); code != 0 {
		t.Errorf("a built-in iterator is fine: %d %s", code, out)
	}
	put(t, filepath.Join(ws, "roles", "mine.json"), `{"type": "iterator", "description": "d", "who": "w"}`)
	put(t, ms, `{"title": "G", "iterator": "mine"}`)
	if code, out := vet(); code != 0 {
		t.Errorf("the workspace's own iterator is fine: %d %s", code, out)
	}
}
