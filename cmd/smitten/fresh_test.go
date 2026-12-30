package smitten

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

// env is one in-memory call's world: its own folders, a temp user config and the real PATH.
type env struct {
	t       *testing.T
	home    string
	work    string
	config  string
	envList []string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	return &env{t: t, home: testutil.Home(t), work: t.TempDir(), config: testutil.Config(t)}
}

func (e *env) run(args ...string) (code int, out, errOut string) {
	return e.runIn(e.work, args...)
}

// runIn is run with the working folder set to dir, for the commands that walk up from it.
func (e *env) runIn(dir string, args ...string) (code int, out, errOut string) {
	e.t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: testutil.Env(e.t, e.home),
		WorkDir: dir, TempDir: e.t.TempDir(), HomeDir: e.work, ConfigDir: filepath.Join(e.work, "cfg")}
	code = Run(args, c)
	return code, so.String(), se.String()
}

// TestFreshFolderRunsClean is step 2's stop: workspaces new, then docs new, then vet run with no error on a
// fresh folder. The new doc holds only its title, and that is the one thing vet says; a line of text clears it.
func TestFreshFolderRunsClean(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	if code, out, errOut := e.run("workspaces", "new", ws, "--name", "mine", "--config", e.config); code != 0 {
		t.Fatalf("workspaces new: %d\n%s%s", code, out, errOut)
	}
	code, out, errOut := e.run("docs", "new", "first", "--as", "v1", "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatalf("docs new: %d\n%s", code, errOut)
	}
	if got := strings.TrimSpace(out); got != filepath.Join(ws, "documents", "first", "v1") || strings.Count(out, "\n") != 1 {
		t.Fatalf("docs new must print only the version folder, got %q", out)
	}
	code, out, errOut = e.run("vet", "first", "--workspace", "mine", "--config", e.config)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if code != 0 || errOut != "" || len(lines) != 3 || lines[0] != "warning empty-doc manuscript.typ: the doc holds only headings, no text" ||
		!strings.HasPrefix(lines[1], "no reviewers: ") || lines[2] != "first/v1: 0 errors, 1 warnings" {
		t.Fatalf("vet on a fresh doc: %d\nstdout: %q\nstderr: %q", code, out, errOut)
	}
	manuscript := filepath.Join(ws, "documents", "first", "v1", "manuscript.typ")
	if b, err := os.ReadFile(manuscript); err != nil || string(b) != "= first\n" {
		t.Fatalf("the new manuscript is %q, %v", b, err)
	}
	if err := os.WriteFile(manuscript, []byte("= first\n\nHello.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = e.run("vet", "first", "--json", "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatalf("vet --json: %d %s", code, errOut)
	}
	var rep struct {
		OK        bool
		Errors    []any
		Warnings  []any
		Reviewers []any
		Context   string
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if !rep.OK || len(rep.Errors) != 0 || len(rep.Warnings) != 0 || len(rep.Reviewers) != 0 || rep.Context != "= first\n\nHello.\n" {
		t.Fatalf("unexpected report: %+v", rep)
	}
}

func TestNewWorkspaceRegistersAndRefuses(t *testing.T) {
	e := newEnv(t)
	a, b := filepath.Join(e.work, "a"), filepath.Join(e.work, "b")
	if code, _, errOut := e.run("workspaces", "new", a, "--config", e.config); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := e.run("workspaces", "new", b, "--name", "second", "--config", e.config); code != 0 {
		t.Fatal(errOut)
	}
	raw, _ := os.ReadFile(e.config)
	var cfg struct {
		Default    string
		Workspaces map[string]string
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Default != "a" || len(cfg.Workspaces) != 2 || cfg.Workspaces["second"] != filepath.ToSlash(b) {
		t.Fatalf("config: %s", raw)
	}
	for _, d := range []string{"documents", "roles", "themes"} {
		if st, err := os.Stat(filepath.Join(a, d)); err != nil || !st.IsDir() {
			t.Errorf("%s missing", d)
		}
	}
	// feedback/ stays out of sight until something writes to it, and fonts/ until someone adds a font
	for _, d := range []string{"feedback", "fonts"} {
		if _, err := os.Stat(filepath.Join(a, d)); !os.IsNotExist(err) {
			t.Errorf("a new workspace has a %s folder: %v", d, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(a, "work.smit.json")); strings.TrimSpace(string(b)) != workspaceFile {
		t.Errorf("workspace file: %q", b)
	}
	// the same folder again, and the same name for another folder, are refused
	if code, _, _ := e.run("workspaces", "new", a, "--name", "other", "--config", e.config); code != 1 {
		t.Errorf("registered folder: exit %d", code)
	}
	if code, _, _ := e.run("workspaces", "new", filepath.Join(e.work, "c"), "--name", "a", "--config", e.config); code != 1 {
		t.Errorf("registered name: exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(e.work, "c")); err == nil {
		t.Error("a refused workspace left a folder")
	}
	// an unregistered folder that already holds a workspace is registered as it is, skipping files
	d := filepath.Join(e.work, "d")
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "work.smit.json"), []byte(`{"outDir": "seven"}`), 0o644)
	code, out, _ := e.run("workspaces", "new", d, "--config", e.config)
	if code != 0 || !strings.Contains(out, "skipped") {
		t.Fatalf("existing folder: %d %s", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "work.smit.json")); !strings.Contains(string(b), "seven") {
		t.Error("the existing file was overwritten")
	}
	// a bad user config is exit 2
	bad := filepath.Join(e.work, "bad.json")
	os.WriteFile(bad, []byte(`{"workspaces": `), 0o644)
	if code, _, _ := e.run("workspaces", "new", filepath.Join(e.work, "z"), "--config", bad); code != 2 {
		t.Errorf("bad config: exit %d", code)
	}
	if code, _, _ := e.run("workspaces", "new", "--config", e.config); code != 2 {
		t.Errorf("no folder: exit %d", code)
	}
}

func TestNewDoc(t *testing.T) {
	e := newEnv(t)
	ws := filepath.Join(e.work, "ws")
	e.run("workspaces", "new", ws, "--config", e.config)
	args := func(a ...string) []string { return append(a, "--workspace", ws, "--config", e.config) }
	if code, _, errOut := e.run(args("docs", "new", "guide", "--as", "v1", "--title", "My Guide")...); code != 0 {
		t.Fatal(errOut)
	}
	if b, _ := os.ReadFile(filepath.Join(ws, "documents", "guide", "doc.smit.json")); !strings.Contains(string(b), `"v1"`) {
		t.Errorf("doc file: %s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(ws, "documents", "guide", "v1", "manuscript.typ")); string(b) != "= My Guide\n" {
		t.Errorf("manuscript: %q", b)
	}
	for _, p := range []string{"sections", "assets/assets.smit.json", "manuscript.smit.json"} {
		if _, err := os.Stat(filepath.Join(ws, "documents", "guide", "v1", p)); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	cases := []struct {
		name string
		args []string
		code int
	}{
		{"existing doc", args("docs", "new", "guide", "--as", "v9"), 1},
		{"no label", args("docs", "new", "other"), 2},
		{"bad doc name", args("docs", "new", "Other", "--as", "v1"), 2},
		{"reserved doc name", args("docs", "new", "exports", "--as", "v1"), 1},
		{"device name", args("docs", "new", "con", "--as", "v1"), 1},
		{"reserved label", args("docs", "new", "other", "--as", "ABOUT.md"), 1},
		{"label ends in dot", args("docs", "new", "other", "--as", "v1."), 2},
		{"title with from", args("docs", "new", "guide", "--from", "v1", "--as", "v2", "--title", "x"), 2},
		{"source is not built yet", args("docs", "new", "other", "--as", "v1", "--source", "x.pdf"), 2},
		{"V1 clashes with v1", args("docs", "new", "guide", "--from", "v1", "--as", "V1"), 1},
		{"missing from", args("docs", "new", "guide", "--from", "nope", "--as", "v2"), 2},
		{"missing doc", args("docs", "new", "nodoc", "--from", "v1", "--as", "v2"), 2},
	}
	for _, c := range cases {
		if code, _, errOut := e.run(c.args...); code != c.code {
			t.Errorf("%s: exit %d, want %d (%s)", c.name, code, c.code, errOut)
		}
	}
	for _, n := range []string{"other", "nodoc"} {
		if _, err := os.Stat(filepath.Join(ws, n)); err == nil {
			t.Errorf("a refused docs new left the folder %s", n)
		}
	}
	// --from copies the version, leaves out reviews, iterations and extracted, keeps current
	v1 := filepath.Join(ws, "documents", "guide", "v1")
	for _, d := range []string{"reviews/r1", "iterations", "extracted"} {
		os.MkdirAll(filepath.Join(v1, d), 0o755)
		os.WriteFile(filepath.Join(v1, d, "x.json"), []byte("{}"), 0o644)
	}
	os.WriteFile(filepath.Join(v1, "intake.smit.json"), []byte("{}"), 0o644)
	if code, out, errOut := e.run(args("docs", "new", "guide", "--from", "v1", "--as", "v2")...); code != 0 || strings.TrimSpace(out) != filepath.Join(ws, "documents", "guide", "v2") {
		t.Fatalf("--from: %d %q %s", code, out, errOut)
	}
	for _, d := range []string{"reviews", "iterations", "extracted"} {
		if _, err := os.Stat(filepath.Join(ws, "documents", "guide", "v2", d)); err == nil {
			t.Errorf("%s was copied", d)
		}
	}
	if _, err := os.Stat(filepath.Join(ws, "documents", "guide", "v2", "intake.smit.json")); err != nil {
		t.Error("intake.smit.json was not copied")
	}
	if b, _ := os.ReadFile(filepath.Join(ws, "documents", "guide", "doc.smit.json")); !strings.Contains(string(b), `"v1"`) {
		t.Errorf("current changed: %s", b)
	}
	ents, _ := os.ReadDir(filepath.Join(ws, "documents", "guide"))
	for _, en := range ents {
		if strings.HasPrefix(en.Name(), ".") {
			t.Errorf("a temporary folder was left: %s", en.Name())
		}
	}
}

func TestNewReviewer(t *testing.T) {
	e := newEnv(t)
	ws := filepath.Join(e.work, "ws")
	e.run("workspaces", "new", ws, "--config", e.config)
	args := func(a ...string) []string { return append(a, "--workspace", ws, "--config", e.config) }
	if code, out, errOut := e.run(args("roles", "new", "--name", "parent", "--from", "smit-reviewer-fact-checker")...); code != 0 || strings.TrimSpace(out) != filepath.Join(ws, "roles", "parent.json") {
		t.Fatalf("%d %q %s", code, out, errOut)
	}
	for name, want := range map[string]int{"nul": 1, "Bad": 2} {
		if code, _, _ := e.run(args("roles", "new", "--name", name, "--from", "smit-reviewer-fact-checker")...); code != want {
			t.Errorf("%s: exit %d, want %d", name, code, want)
		}
	}
	if code, _, _ := e.run(args("roles", "new", "--name", "x", "--from", "nope")...); code != 2 {
		t.Errorf("unknown --from: exit %d", code)
	}
}

func TestConfig(t *testing.T) {
	e := newEnv(t)
	// no workspace: still prints, exit 0
	code, out, errOut := e.run("config", "--json", "--config", e.config)
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	var none map[string]any
	if err := json.Unmarshal([]byte(out), &none); err != nil || none["workspace"] != nil {
		t.Fatalf("no workspace: %s", out)
	}
	if uc := none["userConfig"].(map[string]any); uc["exists"] != false {
		t.Errorf("userConfig: %v", uc)
	}
	if code, _, _ := e.run("config", "--workspace", filepath.Join(e.work, "nope"), "--config", e.config); code != 2 {
		t.Errorf("missing --workspace: exit %d", code)
	}
	ws := filepath.Join(e.work, "ws")
	e.run("workspaces", "new", ws, "--config", e.config)
	e.run("docs", "new", "guide", "--as", "v1", "--workspace", ws, "--config", e.config)
	os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte(`{"outDir": "out", "page": {"footer": "F"}}`), 0o644)
	code, out, errOut = e.run("config", "guide", "v1", "--json", "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	var got struct {
		Workspace string
		NextRun   string
		Settings  map[string]struct {
			Value any
			From  string
			Path  string
		}
		Docs []struct {
			Name     string
			Current  string
			Versions []string
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err, out)
	}
	if got.Settings["theme"].From != "built-in" || got.Settings["outDir"].From != "workspace" || got.Settings["outDir"].Path != filepath.ToSlash(filepath.Join(ws, "out")) {
		t.Errorf("settings: %s", out)
	}
	if !strings.HasPrefix(got.NextRun, "20") || len(got.Docs) != 1 || got.Docs[0].Current != "v1" {
		t.Errorf("docs or nextRun: %s", out)
	}
	var raw map[string]map[string]any
	json.Unmarshal([]byte(out), &raw)
	if footer := raw["settings"]["page"].(map[string]any)["footer"].(map[string]any); footer["from"] != "workspace" {
		t.Errorf("page.footer: %v", footer)
	}
	if code, _, _ := e.run("config", "guide", "nope", "--workspace", ws, "--config", e.config); code != 2 {
		t.Errorf("missing version: exit %d", code)
	}
}

// workspaceFile is what workspaces new writes: the four folder keys with their defaults. It has
// feedback/ is fixed and has no key.
const workspaceFile = `{
  "srcDir": "documents",
  "outDir": "exports",
  "rolesDir": "roles",
  "themesDir": "themes"
}`
