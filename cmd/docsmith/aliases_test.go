package docsmith

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/testutil"
)

// oldNameDoc makes a program doc in a temp workspace whose manuscript names the pre-decision-89
// built-ins: the reviewer fact-check and the theme program.
func oldNameDoc(t *testing.T, e *env) (ws, ver string) {
	t.Helper()
	ws = filepath.Join(e.work, "docs")
	if code, out, se := e.run("workspaces", "new", ws, "--name", "mine", "--config", e.config); code != 0 {
		t.Fatalf("workspaces new: %d %s%s", code, out, se)
	}
	code, out, se := e.run("docs", "new", "d", "--as", "v1", "--template", "program", "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatalf("docs new: %d %s", code, se)
	}
	ver = strings.TrimSpace(out)
	path := filepath.Join(ver, "manuscript.smith.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var ms map[string]any
	if err := json.Unmarshal(b, &ms); err != nil {
		t.Fatal(err)
	}
	ms["theme"] = "program"
	ms["reviewers"] = []string{"fact-check"}
	b, _ = json.MarshalIndent(ms, "", "  ")
	put(t, path, string(b))
	return ws, ver
}

const factCheckNote = `note: "fact-check" is now "smith-role-reviewer-fact-checker"`
const programNote = `note: "program" is now "smith-program"`

// A document that names an old built-in still vets and exports. The one-line notice
// goes to stderr, once per name; stdout stays clean.
func TestOldBuiltInNamesStillWorkWithANoticeOnStderr(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws, _ := oldNameDoc(t, e)
	code, out, se := e.run("vet", "d", "--workspace", ws, "--config", e.config)
	if code != 0 || strings.Contains(out, "note:") {
		t.Fatalf("vet: %d\nstdout: %q\nstderr: %q", code, out, se)
	}
	for _, n := range []string{factCheckNote, programNote} {
		if c := strings.Count(se, n+"\n"); c != 1 {
			t.Errorf("vet stderr has %q %d times, want once:\n%s", n, c, se)
		}
	}
	o := filepath.Join(e.work, "exports")
	code, out, se = e.run("export", "d", "--format", "pdf", "--out", o, "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatalf("export: %d %s%s", code, out, se)
	}
	if strings.Contains(out, "note:") || strings.Count(se, programNote+"\n") != 1 {
		t.Errorf("export: the notice belongs once on stderr only\nstdout: %q\nstderr: %q", out, se)
	}
	if _, err := os.Stat(filepath.Join(o, "d", "v1", "d.pdf")); err != nil {
		t.Error(err)
	}
}

// A user item with an old built-in's name wins over the alias: no notice, and the lists show the
// built-in by its new name only.
func TestUserItemWithAnOldNameBeatsTheAlias(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	put(t, filepath.Join(ws, "roles", "fact-check.json"), strings.Replace(reviewerJSON, "DESC", "My own fact check", 1))
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"), `{"title": "G", "reviewers": ["fact-check"]}`)
	code, out, se := e.run("vet", "guide", "--json", "--workspace", ws, "--config", e.config)
	if code != 0 || strings.Contains(se, "note:") {
		t.Fatalf("vet: %d\n%s\n%s", code, out, se)
	}
	if code, out, se := e.run("roles", "show", "fact-check", "--workspace", ws, "--config", e.config); code != 0 || strings.Contains(se, "note:") ||
		!strings.Contains(out, "My own fact check") || strings.Contains(out, "replaces the built-in") {
		t.Errorf("show: %d\n%s\n%s", code, out, se)
	}
	_, out, _ = e.run("roles", "list", "--workspace", ws, "--config", e.config)
	if !strings.Contains(out, "smith-role-reviewer-fact-checker (reviewer)  built-in") || !strings.Contains(out, "\nfact-check (reviewer)  roles/fact-check.json") {
		t.Errorf("list should show the built-in by its new name and the user's file by its own:\n%s", out)
	}
}

// With --json an alias notice never reaches stdout: it stays one JSON document.
func TestAliasNoticeLeavesJSONStdoutOneDocument(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws, _ := oldNameDoc(t, e)
	for _, args := range [][]string{{"vet", "d", "--json"}, {"roles", "show", "fact-check", "--json"}} {
		code, out, se := e.run(append(args, "--workspace", ws, "--config", e.config)...)
		if code != 0 {
			t.Fatalf("%v: %d %s%s", args, code, out, se)
		}
		var v any
		dec := json.NewDecoder(strings.NewReader(out))
		if err := dec.Decode(&v); err != nil || dec.More() {
			t.Errorf("%v: stdout is not one JSON document: %v\n%s", args, err, out)
		}
		if !strings.Contains(se, factCheckNote) {
			t.Errorf("%v: no notice on stderr:\n%s", args, se)
		}
	}
}
