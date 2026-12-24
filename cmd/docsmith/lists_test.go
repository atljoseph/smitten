package docsmith

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/manual"
)

const proofreaderJSON = `{"type": "proofreader", "description": "mine", "kind": "KIND", "who": "w", "caresAbout": "c", "check": [], "outOfScope": "o", "alwaysMust": []}`
const reviewerJSON = `{"type": "reviewer", "description": "DESC", "who": "w", "caresAbout": "c", "check": [], "outOfScope": "o", "alwaysMust": []}`

func put(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// listWorkspace makes a registered workspace with one doc (guide v1 using the reviewer parent and the
// proofreader guide-update) and one custom file of each kind, plus a reviewer named like a built-in.
func listWorkspace(t *testing.T, e *env, name string) string {
	t.Helper()
	ws := filepath.Join(e.work, name)
	if code, _, errOut := e.run("workspaces", "new", ws, "--name", name, "--config", e.config); code != 0 {
		t.Fatal(errOut)
	}
	put(t, filepath.Join(ws, "roles", "parent.json"), strings.Replace(reviewerJSON, "DESC", "A parent reads it", 1))
	put(t, filepath.Join(ws, "roles", "smith-role-reviewer-fact-checker.json"), strings.Replace(reviewerJSON, "DESC", "My own fact check", 1))
	put(t, filepath.Join(ws, "roles", "guide-update.json"), strings.Replace(proofreaderJSON, "KIND", "update", 1))
	put(t, filepath.Join(ws, "documents", "guide", "doc.smith.json"), `{"current": "v1"}`)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"),
		`{"title": "G", "reviewers": ["parent"], "proofreaders": {"update": "guide-update"}}`)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.typ"), "= G\n")
	return ws
}

func TestListDocsReplacesList(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	code, out, errOut := e.run("docs", "list", "--workspace", ws, "--config", e.config)
	if code != 0 || !strings.Contains(out, "Workspace: one") || !strings.Contains(out, "guide") {
		t.Errorf("docs list: %d\n%s%s", code, out, errOut)
	}
	if code, _, errOut := e.run("list", "--workspace", ws, "--config", e.config); code != 2 || !strings.Contains(errOut, "unknown command") {
		t.Errorf("list should be gone: %d %s", code, errOut)
	}
}

func TestListBuiltinsOnlyWithNoFlagsAndNoAutodetect(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	e.work = ws // the current folder is inside a workspace: it must not be read
	for typ, want := range map[string]string{"reviewer": "smith-role-reviewer-fact-checker (reviewer)  built-in", "proofreader": "smith-role-proofreader-update (proofreader)  built-in  (iterate: update)  "} {
		code, out, errOut := e.run("roles", "list", "--type", typ, "--config", e.config)
		if code != 0 || !strings.Contains(out, want) || strings.Contains(out, "---") || strings.Contains(out, "parent") || strings.Contains(out, "guide-update") || strings.Contains(out, "blank") {
			t.Errorf("%s: %d\n%s%s", typ, code, out, errOut)
		}
	}
}

func TestListWithWorkspaceSplitsBuiltinsAndWorkspace(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	code, out, errOut := e.run("roles", "list", "--workspace", "one", "--config", e.config)
	if code != 0 {
		t.Fatal(errOut)
	}
	i := strings.Index(out, "\n\n---\n\n== workspace one\n")
	if i < 0 || !strings.Contains(out[:i], "smith-role-reviewer-fact-checker (reviewer)  built-in  Links each current fact") {
		t.Fatalf("no split:\n%s", out)
	}
	rest := out[i:]
	for _, w := range []string{"parent (reviewer)  roles/parent.json  A parent reads it\n    used by: guide/v1", "smith-role-reviewer-fact-checker (reviewer) (replaces the built-in)  roles/smith-role-reviewer-fact-checker.json  My own fact check\n    used by: no doc"} {
		if !strings.Contains(rest, w) {
			t.Errorf("workspace block lacks %q:\n%s", w, rest)
		}
	}
	// by folder as well as by name
	if code, out2, _ := e.run("roles", "list", "--workspace", ws, "--config", e.config); code != 0 || out2 != out {
		t.Errorf("folder form differs: %d\n%s", code, out2)
	}
	_, pr, _ := e.run("roles", "list", "--type", "proofreader", "--workspace", "one", "--config", e.config)
	if !strings.Contains(pr, "smith-role-proofreader-intake (proofreader)  built-in  (iterate: intake)  ") || !strings.Contains(pr, "\n\n---\n\n== workspace one\nguide-update (proofreader)  roles/guide-update.json  (iterate: update)  mine\n    used by: guide/v1") {
		t.Errorf("roles list --type proofreader:\n%s", pr)
	}
}

func TestListAllWorkspacesAndConflict(t *testing.T) {
	e := newEnv(t)
	listWorkspace(t, e, "zeta")
	listWorkspace(t, e, "alpha")
	code, out, errOut := e.run("roles", "list", "--all-workspaces", "--config", e.config)
	if code != 0 {
		t.Fatal(errOut)
	}
	a, z := strings.Index(out, "== workspace alpha\n"), strings.Index(out, "\n\n---\n\n== workspace zeta\n")
	if a < 0 || z < a || strings.Count(out, "---") != 2 || !strings.Contains(out[:a], "smith-role-reviewer-fact-checker (reviewer)  built-in  Links") {
		t.Errorf("all-workspaces:\n%s", out)
	}
	if code, _, errOut := e.run("roles", "list", "--all-workspaces", "--workspace", "alpha", "--config", e.config); code != 2 || !strings.Contains(errOut, "cannot be used together") {
		t.Errorf("conflict: %d %s", code, errOut)
	}
}

func TestListJSON(t *testing.T) {
	e := newEnv(t)
	listWorkspace(t, e, "one")
	code, out, errOut := e.run("roles", "list", "--workspace", "one", "--json", "--config", e.config)
	var got struct {
		BuiltIn    []map[string]any `json:"builtIn"`
		Workspaces []struct {
			Name  string
			Items []map[string]any
		} `json:"workspaces"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || len(got.Workspaces) != 1 || got.Workspaces[0].Name != "one" || len(got.Workspaces[0].Items) == 0 {
		t.Errorf("%d %v\n%s%s", code, err, out, errOut)
	}
	if !strings.Contains(out, `"replacesBuiltIn":true`) || !strings.Contains(out, `"usedBy":["guide/v1"]`) {
		t.Errorf("json fields: %s", out)
	}
}

func TestListWorkspaces(t *testing.T) {
	e := newEnv(t)
	if code, _, errOut := e.run("workspaces", "list", "--config", e.config); code != 1 || !strings.Contains(errOut, "no workspaces are registered") {
		t.Errorf("empty: %d %s", code, errOut)
	}
	listWorkspace(t, e, "zeta")
	ws := listWorkspace(t, e, "alpha")
	code, out, errOut := e.run("workspaces", "list", "--config", e.config)
	want := "alpha  " + filepath.ToSlash(ws) + "\nzeta  "
	if code != 0 || !strings.Contains(out, want) || !strings.Contains(out, "zeta  "+filepath.ToSlash(filepath.Join(e.work, "zeta"))+"  (default)") {
		t.Errorf("text: %d\n%s%s", code, out, errOut)
	}
	_, js, _ := e.run("workspaces", "list", "--json", "--config", e.config)
	var got struct {
		Default    string
		Workspaces []struct{ Name, Folder string }
	}
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Default != "zeta" || len(got.Workspaces) != 2 || got.Workspaces[0].Name != "alpha" {
		t.Errorf("json: %v %s", err, js)
	}
}

func TestNewWorkspaceCopiesNoStarters(t *testing.T) {
	e := newEnv(t)
	ws := filepath.Join(e.work, "ws")
	if code, out, errOut := e.run("workspaces", "new", ws, "--config", e.config); code != 0 || strings.Contains(out, "smith-fact-checker") {
		t.Fatalf("%d %s%s", code, out, errOut)
	}
	for _, d := range []string{"roles"} {
		ents, err := os.ReadDir(filepath.Join(ws, d))
		if err != nil || len(ents) != 0 {
			t.Errorf("%s: want an empty folder, got %v %v", d, ents, err)
		}
	}
}

func TestBuiltinReviewerResolvesWithoutACopy(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	os.Remove(filepath.Join(ws, "roles", "smith-role-reviewer-fact-checker.json"))
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"), `{"title": "G", "reviewers": ["smith-fact-checker"]}`)
	code, out, errOut := e.run("vet", "guide", "--json", "--workspace", ws, "--config", e.config)
	var rep struct {
		OK        bool
		Errors    []map[string]any
		Reviewers []struct{ Name, Description string }
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err, out, errOut)
	}
	if code != 0 || !rep.OK || len(rep.Reviewers) != 1 || rep.Reviewers[0].Name != "smith-fact-checker" || rep.Reviewers[0].Description == "" {
		t.Errorf("vet: %d %s", code, out)
	}
	if code, out, _ := e.run("vet", "guide", "--reviewer", "smith-fact-checker", "--workspace", ws, "--config", e.config); code != 0 || !strings.Contains(out, "reviewer smith-fact-checker") {
		t.Errorf("--reviewer: %d %s", code, out)
	}
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"), `{"title": "G", "reviewers": ["nope"]}`)
	if _, out, _ := e.run("vet", "guide", "--workspace", ws, "--config", e.config); !strings.Contains(out, "unknown-reviewer") {
		t.Errorf("a name in neither place: %s", out)
	}
}

func TestNewProofreader(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	args := func(a ...string) []string { return append(a, "--workspace", ws, "--config", e.config) }
	code, out, errOut := e.run(args("roles", "new", "--name", "mine", "--type", "proofreader", "--from", "smith-role-proofreader-update")...)
	target := filepath.Join(ws, "roles", "mine.json")
	if code != 0 || strings.TrimSpace(out) != target {
		t.Fatalf("%d %q %s", code, out, errOut)
	}
	if b, _ := os.ReadFile(target); !strings.Contains(string(b), `"kind": "update"`) {
		t.Errorf("--from smith-role-proofreader-update copies the update proofreader: %s", b)
	}
	if code, _, _ := e.run(args("roles", "new", "--name", "mine", "--type", "proofreader", "--from", "smith-role-proofreader-update")...); code != 1 {
		t.Errorf("overwrite: exit %d", code)
	}
	if code, _, _ := e.run(args("roles", "new", "--name", "second", "--from", "guide-update")...); code != 0 {
		t.Error("copy from the workspace failed")
	}
	if b, _ := os.ReadFile(filepath.Join(ws, "roles", "second.json")); !strings.Contains(string(b), `"mine"`) {
		t.Errorf("second: %s", b)
	}
	if code, _, _ := e.run(args("roles", "new", "--name", "ed", "--from", "smith-role-proofreader-edit")...); code != 0 {
		t.Error("copy from a built-in failed")
	}
	if code, _, _ := e.run(args("proofreaders", "new", "--name", "x", "--from", "nope")...); code != 2 {
		t.Errorf("unknown --from: exit %d", code)
	}
	if code, _, _ := e.run(args("proofreaders", "new", "--name", "x", "--from", "blank")...); code != 2 {
		t.Errorf("blank is no proofreader: exit %d", code)
	}
}

// proofreadReport runs vet <doc> --proofread update --json and returns the proofreader object.
func proofreadReport(t *testing.T, e *env, ws string) (int, map[string]string, string) {
	t.Helper()
	code, out, errOut := e.run("vet", "guide", "--proofread", "update", "--json", "--workspace", ws, "--config", e.config)
	var rep struct{ Proofreader map[string]string }
	json.Unmarshal([]byte(out), &rep)
	return code, rep.Proofreader, errOut
}

func TestProofreadSelectionOrder(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	ms := filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json")
	put(t, ms, `{"title": "G"}`)
	// 1. nothing named, no file called update: the built-in
	code, p, errOut := proofreadReport(t, e, ws)
	if code != 0 || p["name"] != "smith-role-proofreader-update" || p["from"] != "built-in" || p["kind"] != "update" ||
		!strings.Contains(p["prompt"], "The old file:\n{{oldFile}}") || !strings.Contains(p["prompt"], "{{context}}") || !strings.Contains(p["prompt"], "Who you are: A careful proofreader") {
		t.Fatalf("built-in: %d %v %s", code, p, errOut)
	}
	// 2. a workspace file called update beats the built-in
	put(t, filepath.Join(ws, "roles", "update.json"), strings.Replace(proofreaderJSON, "KIND", "update", 1))
	if code, p, errOut = proofreadReport(t, e, ws); code != 0 || p["name"] != "update" || p["from"] != "workspace" || !strings.Contains(p["prompt"], "Who you are: w") {
		t.Fatalf("workspace: %d %v %s", code, p, errOut)
	}
	// 3. the manuscript's own choice beats both
	put(t, ms, `{"title": "G", "proofreaders": {"update": "guide-update"}}`)
	if code, p, errOut = proofreadReport(t, e, ws); code != 0 || p["name"] != "guide-update" || p["from"] != "manuscript" {
		t.Fatalf("manuscript: %d %v %s", code, p, errOut)
	}
	// the manuscript may name a built-in too
	put(t, ms, `{"title": "G", "proofreaders": {"update": "update", "edit": "edit"}}`)
	os.Remove(filepath.Join(ws, "roles", "update.json"))
	if code, p, errOut = proofreadReport(t, e, ws); code != 0 || p["name"] != "update" || p["from"] != "manuscript" {
		t.Fatalf("built-in by name: %d %v %s", code, p, errOut)
	}
}

func TestProofreadKindMismatchAndUnknownName(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	ms := filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json")
	put(t, filepath.Join(ws, "roles", "other.json"), strings.Replace(proofreaderJSON, "KIND", "edit", 1))
	put(t, ms, `{"title": "G", "proofreaders": {"update": "other"}}`)
	if code, _, errOut := proofreadReport(t, e, ws); code != 2 || !strings.Contains(errOut, `"other"`) || !strings.Contains(errOut, "kind") {
		t.Errorf("named, wrong kind: %d %s", code, errOut)
	}
	// a workspace file called update, with another kind, is refused the same way
	put(t, ms, `{"title": "G"}`)
	put(t, filepath.Join(ws, "roles", "update.json"), strings.Replace(proofreaderJSON, "KIND", "edit", 1))
	if code, _, errOut := proofreadReport(t, e, ws); code != 2 || !strings.Contains(errOut, "kind") {
		t.Errorf("workspace file, wrong kind: %d %s", code, errOut)
	}
	os.Remove(filepath.Join(ws, "roles", "update.json"))
	put(t, ms, `{"title": "G", "proofreaders": {"update": "ghost"}}`)
	if code, _, errOut := proofreadReport(t, e, ws); code != 2 || !strings.Contains(errOut, `"ghost"`) {
		t.Errorf("named nowhere: %d %s", code, errOut)
	}
	put(t, ms, `{"title": "G", "proofreaders": {"rewrite": "update"}}`)
	if code, _, errOut := proofreadReport(t, e, ws); code != 2 || !strings.Contains(errOut, `"rewrite"`) {
		t.Errorf("not a kind: %d %s", code, errOut)
	}
}

func TestWorkspaceVetChecksProofreaderFiles(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	put(t, filepath.Join(ws, "roles", "bad.json"), strings.Replace(proofreaderJSON, "KIND", "rewrite", 1))
	code, out, _ := e.run("vet", "--workspace", ws, "--config", e.config)
	if code != 1 || !strings.Contains(out, "roles/bad.json") || !strings.Contains(out, "kind") {
		t.Errorf("%d %s", code, out)
	}
}

func TestRolesDirIsASettingAndExportRefusesIt(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	put(t, filepath.Join(ws, "work.smith.json"), `{"rolesDir": "pr"}`)
	put(t, filepath.Join(ws, "pr", "update.json"), strings.Replace(proofreaderJSON, "KIND", "update", 1))
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"), `{"title": "G"}`)
	if code, p, errOut := proofreadReport(t, e, ws); code != 0 || p["from"] != "workspace" {
		t.Errorf("rolesDir: %d %v %s", code, p, errOut)
	}
	if code, _, errOut := e.run("export", "guide", "--out", filepath.Join(ws, "pr"), "--workspace", ws, "--config", e.config); code == 0 || !strings.Contains(errOut, "export folder") {
		t.Errorf("export into rolesDir: %d %s", code, errOut)
	}
}

// Reviewers and proofreaders are told apart in the roles page and in the help of the list and new commands.
func TestReviewersAndProofreadersAreToldApart(t *testing.T) {
	e := newEnv(t)
	out := t.TempDir()
	e.run("gendocs", "--out", out)
	b, _ := os.ReadFile(filepath.Join(out, "roles.md"))
	if !strings.Contains(string(b), manual.Distinction) {
		t.Errorf("roles.md lacks the distinction paragraph")
	}
	for _, name := range []string{"roles list", "roles new"} {
		s := commands[name].Summary + " " + commands[name].Detail
		if !strings.Contains(s, "reviewer") || !strings.Contains(s, "proofreader") {
			t.Errorf("the help of %s does not tell reviewers and proofreaders apart: %s", name, s)
		}
	}
}

// Each text list ends with the line that says how to see one in full; --json leaves it out.
func TestListEndsWithTheShowHint(t *testing.T) {
	e := newEnv(t)
	listWorkspace(t, e, "one")
	for _, noun := range []string{"roles", "themes"} {
		_, out, _ := e.run(noun, "list", "--workspace", "one", "--config", e.config)
		want := "\nRun docsmith " + noun + " show <name> for one in full.\n"
		if !strings.HasSuffix(out, want) || strings.Count(out, "Run docsmith") != 1 {
			t.Errorf("%s list does not end with the hint:\n%s", noun, out)
		}
		_, js, _ := e.run(noun, "list", "--workspace", "one", "--json", "--config", e.config)
		if strings.Contains(js, "Run docsmith") {
			t.Errorf("%s list --json has the hint: %s", noun, js)
		}
	}
	for _, args := range [][]string{{"themes", "fonts", "list"}, {"themes", "colors", "list"}, {"themes", "headers", "list"}, {"themes", "footers", "list"}} {
		if _, out, _ := e.run(append(args, "--config", e.config)...); strings.Contains(out, "Run docsmith") {
			t.Errorf("%v has a show hint, and has no show: %s", args, out)
		}
	}
}

// A list line names the item's source: built-in, or its path in the workspace.
func TestListLinesNameTheirSource(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	put(t, filepath.Join(ws, "themes", "mine", "template.typ"), "x")
	_, out, _ := e.run("themes", "list", "--workspace", "one", "--config", e.config)
	_, built, _ := strings.Cut(out, "default  built-in  ")
	if built == "" || !strings.Contains(out, "mine  themes/mine/  ") {
		t.Errorf("themes list:\n%s", out)
	}
	_, js, _ := e.run("roles", "list", "--workspace", "one", "--json", "--config", e.config)
	if !strings.Contains(js, `"source":"built-in"`) || !strings.Contains(js, `"source":"roles/parent.json"`) {
		t.Errorf("json: %s", js)
	}
}
