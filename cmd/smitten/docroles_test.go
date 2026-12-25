package smitten

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/pool"
	"smitten/starters"

	"smitten/internal/testutil"
)

// docRoles is a workspace with two docs, a and b, for the tests of a doc's own roles/ folder.
func docRoles(t *testing.T) (*env, string) {
	t.Helper()
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	for _, args := range [][]string{{"workspaces", "new", ws, "--name", "mine"},
		{"docs", "new", "a", "--as", "v1", "--workspace", ws}, {"docs", "new", "b", "--as", "v1", "--workspace", ws}} {
		if code, _, errOut := e.run(append(args, "--config", e.config)...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	return e, ws
}

func reviewer(desc string) string { return strings.Replace(reviewerJSON, "DESC", desc, 1) }

// A role is found in the doc first, then the workspace, then the built-ins, and one doc's roles are
// not found from another.
func TestADocsOwnRoleIsFoundFirst(t *testing.T) {
	_, ws := docRoles(t)
	const built = "smit-reviewer-fact-checker"
	from := func(doc, name string) string {
		it, err := pool.Read(ws, doc, starters.Roles, name)
		if err != nil {
			return err.Error()
		}
		return it.From
	}
	if got := from("a", built); got != pool.FromBuiltIn {
		t.Errorf("no files: %s", got)
	}
	put(t, filepath.Join(ws, "roles", built+".json"), reviewer("workspace"))
	if got := from("a", built); got != pool.FromWorkspace {
		t.Errorf("a workspace file: %s", got)
	}
	put(t, filepath.Join(ws, "documents", "a", "roles", built+".json"), reviewer("doc"))
	if got := from("a", built); got != pool.FromDoc {
		t.Errorf("a doc file: %s", got)
	}
	if got := from("b", built); got != pool.FromWorkspace {
		t.Errorf("the other doc: %s", got)
	}
	put(t, filepath.Join(ws, "documents", "a", "roles", "goat.json"), reviewer("doc"))
	if pool.Has(ws, "b", starters.Roles, "goat") || pool.Has(ws, "", starters.Roles, "goat") {
		t.Error("a doc's role was found outside the doc")
	}
}

// roles new --doc writes in the doc; vet finds the role there and not from another doc; roles list
// and show say where it is; docs new --from takes it along.
func TestRolesNewDocAndWhereItIsSeen(t *testing.T) {
	e, ws := docRoles(t)
	run := func(want int, args ...string) string {
		t.Helper()
		code, out, errOut := e.run(append(args, "--workspace", ws, "--config", e.config)...)
		if code != want {
			t.Fatalf("%v: exit %d, want %d\n%s%s", args, code, want, out, errOut)
		}
		return out + errOut
	}
	file := filepath.Join(ws, "documents", "a", "roles", "goat.json")
	if out := run(0, "roles", "new", "--name", "goat", "--from", "smit-reviewer-fact-checker", "--doc", "a"); !strings.Contains(out, file) {
		t.Errorf("roles new printed %q", out)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal(err)
	}
	run(1, "roles", "new", "--name", "goat", "--from", "smit-reviewer-fact-checker", "--doc", "a")
	run(2, "roles", "new", "--name", "x", "--from", "goat", "--doc", "a/v1")
	run(2, "roles", "new", "--name", "x", "--from", "goat", "--doc", "nope")
	if out := run(1, "docs", "new", "a", "--as", "roles"); !strings.Contains(out, "reserved") {
		t.Errorf("a version named roles: %s", out)
	}

	for _, d := range []string{"a", "b"} {
		p := filepath.Join(ws, "documents", d, "v1", "manuscript.smit.json")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		put(t, p, strings.Replace(string(b), "{", "{\n  \"reviewers\": [\"goat\"],", 1))
	}
	run(0, "vet", "a")
	if out := run(1, "vet", "b"); !strings.Contains(out, `"goat"`) {
		t.Errorf("vet b: %s", out)
	}
	if out := testutil.Cells(run(0, "roles", "list")); !strings.Contains(out, "\ngoat  reviewer  documents/a/roles/  a/v1  ") {
		t.Errorf("roles list: %s", out)
	}
	if out := run(0, "roles", "show", "goat"); !strings.Contains(out, "doc (documents/a/roles/goat.json)") {
		t.Errorf("roles show: %s", out)
	}
	if out := testutil.Cells(run(0, "roles", "list", "--doc", "a")); !strings.Contains(out, "\ngoat  manuscript.smit.json  documents/a/roles/goat.json") {
		t.Errorf("roles list --doc: %s", out)
	}

	run(0, "docs", "new", "c", "--as", "v1", "--from", "a/v1")
	if _, err := os.Stat(filepath.Join(ws, "documents", "c", "roles", "goat.json")); err != nil {
		t.Errorf("docs new --from left the role behind: %v", err)
	}
	// two docs hold it now, so the bare name no longer says which
	if out := run(2, "roles", "new", "--name", "ram", "--from", "goat"); !strings.Contains(out, "<doc>/goat") {
		t.Errorf("a name two docs hold: %s", out)
	}
	run(0, "roles", "new", "--name", "ram", "--from", "a/goat")
	if _, err := os.Stat(filepath.Join(ws, "roles", "ram.json")); err != nil {
		t.Error(err)
	}
}
