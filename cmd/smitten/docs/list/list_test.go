package list

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/settings"
	"smitten/internal/testutil"
)

func runList(t *testing.T, ws string, args ...string) (int, string, string) {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
	code := Run(append(args, "--workspace", ws, "--config", testutil.Config(t)), c)
	return code, so.String(), se.String()
}

func put(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// workspace builds guide (v1, v2, current v2) and reading-list (v1, current v1) in srcDir.
func workspace(t *testing.T, srcDir string) string {
	ws := t.TempDir()
	put(t, filepath.Join(ws, "work.smit.json"), `{"srcDir": "`+srcDir+`"}`)
	d := filepath.Join(ws, srcDir)
	put(t, filepath.Join(d, "guide", "doc.smit.json"), `{"current": "v2"}`)
	put(t, filepath.Join(d, "guide", "v1", "manuscript.smit.json"), `{"title": "Safe Cooking"}`)
	put(t, filepath.Join(d, "guide", "v2", "manuscript.smit.json"), `{"title": "Safe Cooking, second", "date": "2027-01-01", "formats": {"docx": {}}}`)
	put(t, filepath.Join(d, "reading-list", "doc.smit.json"), `{"current": "v1"}`)
	put(t, filepath.Join(d, "reading-list", "v1", "manuscript.smit.json"), `{"title": "Reading List"}`)
	put(t, filepath.Join(ws, "exports", "guide", "v2", "guide.pdf"), "x") // only guide v2 has an export folder
	return ws
}

// table is the text output for the workspace fixture, two spaces between cells; base is the built-in
// formats.
func table(name, ws, base string) string {
	return name + "  " + ws + "\n\n" +
		"DOC  VERSION  DATE  MAKES  TITLE\n" +
		"guide  v1  -  " + base + "  Safe Cooking\n" +
		"guide  v2 *  2027-01-01  " + base + ", docx  Safe Cooking, second\n" +
		"reading-list  v1  -  " + base + "  Reading List\n\n" +
		"* is the current version.\n"
}

// builtIn returns the formats export makes with nothing set, so the tests follow the built-in default.
func builtIn(t *testing.T) []string {
	t.Helper()
	l, fs := settings.LoadBuiltIn()
	if len(fs) > 0 {
		t.Fatalf("built-in findings: %v", fs)
	}
	return settings.Merge(l).FormatNames()
}

func TestListTable(t *testing.T) {
	ws := workspace(t, "documents")
	code, out, e := runList(t, ws)
	want := table(filepath.Base(ws), ws, strings.Join(builtIn(t), ", "))
	if code != 0 || testutil.Cells(out) != want {
		t.Fatalf("exit %d, stderr %q\n got:\n%s\nwant:\n%s", code, e, out, want)
	}
	// --paths prints the folders instead
	d := filepath.Join(ws, "documents")
	want = filepath.Base(ws) + "  " + ws + "\n\nDOC  VERSION  FOLDER  EXPORTS\n" +
		"guide  v1  " + filepath.Join(d, "guide") + "  (not exported)\n" +
		"guide  v2 *  " + filepath.Join(d, "guide") + "  " + filepath.Join(ws, "exports", "guide", "v2") + "\n" +
		"reading-list  v1  " + filepath.Join(d, "reading-list") + "  (not exported)\n\n* is the current version.\n"
	if code, out, e = runList(t, ws, "--paths"); code != 0 || testutil.Cells(out) != want {
		t.Errorf("--paths: exit %d, stderr %q\n got:\n%s\nwant:\n%s", code, e, out, want)
	}
}

func TestListWords(t *testing.T) {
	ws := workspace(t, "documents")
	_, reading, _ := runList(t, ws, "READING") // doc name, any case; one version, so no mark for the current one
	want := filepath.Base(ws) + "  " + ws + "\n\nDOC  VERSION  DATE  MAKES  TITLE\nreading-list  v1  -  " + strings.Join(builtIn(t), ", ") + "  Reading List\n"
	if testutil.Cells(reading) != want {
		t.Errorf("READING: got %q, want %q", reading, want)
	}
	for _, words := range [][]string{{"second"}, {"safe", "SECOND"}} { // title only; every word must match
		_, out, _ := runList(t, ws, words...)
		if !strings.Contains(out, "Safe Cooking, second\n") || strings.Contains(out, "Reading List") {
			t.Errorf("%v: got %q", words, out)
		}
	}
	code, out, e := runList(t, ws, "reading", "cooking") // one word misses
	if code != 0 || out != "" || !strings.HasPrefix(e, `no doc in this workspace has "reading cooking"`) {
		t.Errorf("no match: exit %d, stdout %q, stderr %q", code, out, e)
	}
}

func TestListJSON(t *testing.T) {
	ws := workspace(t, "documents")
	f, _ := json.Marshal(builtIn(t))
	code, out, e := runList(t, ws, "reading", "--json")
	want := `[{"doc":"reading-list","version":"v1","current":true,"title":"Reading List","formats":` + string(f) + `}]` + "\n"
	if code != 0 || out != want {
		t.Fatalf("exit %d, stderr %q, stdout %q, want %q", code, e, out, want)
	}
	_, out, _ = runList(t, ws, "second", "--json") // date and exports are present for guide v2
	f2, _ := json.Marshal(append(builtIn(t), "docx"))
	want = `[{"doc":"guide","version":"v2","current":true,"title":"Safe Cooking, second","formats":` + string(f2) +
		`,"date":"2027-01-01","exports":` + strconv.Quote(filepath.Join(ws, "exports", "guide", "v2")) + `}]` + "\n"
	if out != want {
		t.Errorf("stdout %q, want %q", out, want)
	}
	code, out, _ = runList(t, ws, "nothing-here", "--json")
	var got []any
	if code != 0 || json.Unmarshal([]byte(out), &got) != nil || len(got) != 0 {
		t.Errorf("no match with --json: exit %d, stdout %q, want []", code, out)
	}
}

func TestListCustomSrcDir(t *testing.T) {
	code, out, e := runList(t, workspace(t, "manuscripts"), "reading")
	if code != 0 || !strings.Contains(testutil.Cells(out), "\nreading-list  v1  -  "+strings.Join(builtIn(t), ", ")+"  Reading List\n") {
		t.Fatalf("exit %d, stderr %q, stdout %q", code, e, out)
	}
}

// An empty workspace says so on stderr, and stdout stays empty.
func TestListNoDocs(t *testing.T) {
	ws := t.TempDir()
	put(t, filepath.Join(ws, "work.smit.json"), `{}`)
	code, out, e := runList(t, ws)
	if code != 0 || out != "" || !strings.Contains(e, "no docs in this workspace yet") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, e)
	}
}

// registry writes a user config in t.TempDir() that registers the given name -> folder pairs.
func registry(t *testing.T, ws map[string]string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"workspaces": ws})
	p := testutil.Config(t)
	put(t, p, string(b))
	return p
}

func runAll(t *testing.T, cfg string, args ...string) (int, string, string) {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
	code := Run(append(args, "--config", cfg), c)
	return code, so.String(), se.String()
}

func TestListAllWorkspaces(t *testing.T) {
	base := strings.Join(builtIn(t), ", ")
	wa, wb := workspace(t, "documents"), workspace(t, "documents")
	// registered out of order; the names, not the folders, set the order
	cfg := registry(t, map[string]string{"zeta": wa, "alpha": wb})
	code, out, e := runAll(t, cfg, "--all-workspaces")
	want := table("alpha", wb, base) + "\n---\n\n" + table("zeta", wa, base)
	if code != 0 || testutil.Cells(out) != want || e != "" {
		t.Fatalf("exit %d, stderr %q\n got:\n%s\nwant:\n%s", code, e, out, want)
	}
	// a workspace with no matching doc is left out, with no separator
	only := workspace(t, "documents")
	if err := os.RemoveAll(filepath.Join(only, "documents", "reading-list")); err != nil {
		t.Fatal(err)
	}
	cfg = registry(t, map[string]string{"a": only, "b": wb})
	code, out, e = runAll(t, cfg, "--all-workspaces", "reading")
	if code != 0 || e != "" || strings.Contains(out, "---") || !strings.HasPrefix(out, "b   "+wb+"\n") {
		t.Fatalf("filtered: exit %d, stderr %q, stdout %q", code, e, out)
	}
	code, out, e = runAll(t, cfg, "--all-workspaces", "zzz")
	if code != 0 || out != "" || strings.Count(e, "\n") != 1 || !strings.HasPrefix(e, `no doc in these workspaces has "zzz"`) {
		t.Fatalf("no match: exit %d, stdout %q, stderr %q", code, out, e)
	}
}

func TestListAllWorkspacesMissingFolder(t *testing.T) {
	ws, gone := workspace(t, "documents"), filepath.Join(t.TempDir(), "gone")
	cfg := registry(t, map[string]string{"a": gone, "b": ws})
	code, out, e := runAll(t, cfg, "--all-workspaces")
	if code != 1 || !strings.HasPrefix(out, "b   "+ws+"\n") ||
		e != "docs list: workspace \"a\" at "+gone+" holds no work.smit.json\n" {
		t.Fatalf("exit %d, stderr %q, stdout %q", code, e, out)
	}
}

func TestListAllWorkspacesUsage(t *testing.T) {
	ws := workspace(t, "documents")
	code, out, e := runAll(t, registry(t, map[string]string{"a": ws}), "--all-workspaces", "--workspace", "a")
	if code != 2 || out != "" || !strings.Contains(e, "--all-workspaces and --workspace cannot be used together") {
		t.Fatalf("conflict: exit %d, stdout %q, stderr %q", code, out, e)
	}
	code, out, e = runAll(t, registry(t, map[string]string{}), "--all-workspaces")
	if code != 1 || out != "" || !strings.Contains(e, "no workspaces are registered") {
		t.Fatalf("empty: exit %d, stdout %q, stderr %q", code, out, e)
	}
}

func TestListAllWorkspacesJSON(t *testing.T) {
	wa, wb := workspace(t, "documents"), workspace(t, "documents")
	cfg := registry(t, map[string]string{"zeta": wa, "alpha": wb})
	code, out, e := runAll(t, cfg, "--all-workspaces", "--json", "reading")
	f, _ := json.Marshal(builtIn(t))
	entry := func(n string) string {
		return `{"workspace":"` + n + `","doc":"reading-list","version":"v1","current":true,"title":"Reading List","formats":` + string(f) + `}`
	}
	want := "[" + entry("alpha") + "," + entry("zeta") + "]\n"
	if code != 0 || out != want {
		t.Fatalf("exit %d, stderr %q, stdout %q, want %q", code, e, out, want)
	}
	_, out, _ = runAll(t, cfg, "--all-workspaces", "--json", "zzz")
	if out != "[]\n" {
		t.Errorf("no match: %q", out)
	}
}
