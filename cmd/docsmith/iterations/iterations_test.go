package iterations

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/cli"
	"docsmith/internal/testutil"
)

// call runs one iterations verb the way cmd/docsmith runs it: in memory, with the test's home, a
// fixed SOURCE_DATE_EPOCH (2026-01-01, so a round file is named 2026-01-01-000000.json) and a temp
// folder as the working directory.
func call(t *testing.T, run func([]string, cli.IO) int, args ...string) (int, string, string) {
	t.Helper()
	var so, se bytes.Buffer
	home := testutil.Home(t)
	work := t.TempDir()
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: testutil.Env(t, home),
		WorkDir: work, TempDir: t.TempDir(), HomeDir: work, ConfigDir: filepath.Join(work, "cfg")}
	code := run(args, c)
	return code, so.String(), se.String()
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fix is the test workspace and the arguments that name it.
type fix struct {
	ws   string
	args []string
}

// workspace is a doc with one version holding the dont-confuse-me book's own iteration round, so
// the tests read Joseph's real file and not an invented one.
func workspace(t *testing.T) fix {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "work.smith.json"), `{"formats": {"pdf": {}}}`)
	write(t, filepath.Join(dir, "documents", "doc", "doc.smith.json"), `{"current": "v1"}`)
	write(t, filepath.Join(dir, "documents", "doc", "v1", "manuscript.smith.json"), `{"title": "Doc"}`)
	book := filepath.Join(testutil.Workspace(), "documents", "dont-confuse-me", "v1")
	testutil.CopyDir(t, filepath.Join(book, "iterations"), filepath.Join(dir, "documents", "doc", "v1", "iterations"))
	return fix{ws: dir, args: []string{"--workspace", dir, "--config", testutil.Config(t)}}
}

// run calls one verb of the fixture, with the fixture's workspace last.
func (f fix) run(t *testing.T, verb func([]string, cli.IO) int, extra ...string) (int, string, string) {
	t.Helper()
	return call(t, verb, append(append([]string{}, extra...), f.args...)...)
}

// round is the book's round file as the fixture holds it, and dir the version's iterations folder.
const round = "2026-12-21-093554.json"

func (f fix) dir() string { return filepath.Join(f.ws, "documents", "doc", "v1", "iterations") }

func (f fix) path() string { return filepath.Join(f.dir(), round) }

// TestIterationsListReadsTheBooksRound: one row per round file, oldest first, with the round
// number and clean the file itself holds.
func TestIterationsListReadsTheBooksRound(t *testing.T) {
	f := workspace(t)
	code, out, se := f.run(t, RunList, "--json")
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	var rows []row
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Doc != "doc" || rows[0].Version != "v1" || rows[0].File != round ||
		rows[0].Round != 1 || !rows[0].Clean {
		t.Fatalf("got %+v, want one clean round 1", rows)
	}
	code, out, se = f.run(t, RunList)
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	if !strings.HasPrefix(out, "doc/v1  "+round+"  round 1  clean\n") {
		t.Errorf("text:\n%s", out)
	}
	if !strings.HasSuffix(out, "Run docsmith iterations show <doc> <version> <file> for one round in full.\n") {
		t.Errorf("the hint is missing:\n%s", out)
	}
	// a version with no rounds lists nothing and says so
	write(t, filepath.Join(f.ws, "documents", "doc", "v2", "manuscript.smith.json"), `{"title": "Doc"}`)
	code, out, se = f.run(t, RunList, "--doc", "doc", "--version", "v2")
	if code != 0 || se != "" || strings.Contains(out, round) {
		t.Errorf("a version with no rounds: exit %d %q %q", code, out, se)
	}
	if !strings.HasPrefix(out, "no iteration rounds\n") {
		t.Errorf("a version with no rounds printed %q", out)
	}
}

// TestIterationsShowPrintsTheRound: the round file's own keys, and the schema checked before they
// are printed.
func TestIterationsShowPrintsTheRound(t *testing.T) {
	f := workspace(t)
	code, out, se := f.run(t, RunShow, "doc", "v1", round, "--json")
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	var got struct {
		Doc     string          `json:"doc"`
		Version string          `json:"version"`
		File    string          `json:"file"`
		Round   json.RawMessage `json:"round"`
		Errors  []string        `json:"errors"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.Doc != "doc" || got.Version != "v1" || got.File != round || len(got.Errors) != 0 {
		t.Errorf("%+v", got)
	}
	var body struct {
		Round    int    `json:"round"`
		Intended string `json:"intended"`
		Clean    bool   `json:"clean"`
		Review   string `json:"review"`
	}
	if err := json.Unmarshal(got.Round, &body); err != nil {
		t.Fatal(err)
	}
	if body.Round != 1 || !body.Clean || body.Intended == "" || body.Review != "2026-12-21-081113" {
		t.Errorf("the round's own keys: %+v", body)
	}
	// the text form prints the file's own JSON, indented
	code, out, se = f.run(t, RunShow, "doc", "v1", round)
	if code != 0 || se != "" {
		t.Fatalf("text: exit %d, stderr %q", code, se)
	}
	if !strings.HasPrefix(out, "doc/v1  "+round+"\n\n{\n") || !strings.Contains(out, "\n  \"round\": 1,") {
		t.Errorf("text:\n%s", out)
	}
	// the name may be given without its .json
	if code, _, se = f.run(t, RunShow, "doc", "v1", strings.TrimSuffix(round, ".json"), "--json"); code != 0 || se != "" {
		t.Errorf("the name without .json: exit %d, stderr %q", code, se)
	}
}

// TestIterationsShowOfAMissingFile: exit 2, naming the rounds the version holds.
func TestIterationsShowOfAMissingFile(t *testing.T) {
	f := workspace(t)
	code, out, se := f.run(t, RunShow, "doc", "v1", "nope.json")
	if code != 2 || out != "" || !strings.Contains(se, "nope.json") || !strings.Contains(se, round) {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, se)
	}
	if code, _, se := f.run(t, RunShow, "doc", "v9", round); code != 2 || !strings.Contains(se, "v9") {
		t.Errorf("a missing version: exit %d, stderr %q", code, se)
	}
	if code, _, se := f.run(t, RunShow, "doc", "v1"); code != 2 || !strings.Contains(se, "<doc> <version> <file>") {
		t.Errorf("too few words: exit %d, stderr %q", code, se)
	}
}

// TestIterationsSaveNamesTheFileFromTheClock: with no --run the file is named with the time
// config's nextRun gives, and with --run it is that name, with or without its .json.
func TestIterationsSaveNamesTheFileFromTheClock(t *testing.T) {
	f := workspace(t)
	src := filepath.Join(t.TempDir(), "round.json")
	b, err := os.ReadFile(f.path())
	if err != nil {
		t.Fatal(err)
	}
	write(t, src, string(b))

	code, out, se := f.run(t, RunSave, "doc", "v1", "--file", src)
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	want := filepath.Join(f.dir(), "2026-01-01-000000.json")
	if strings.TrimRight(out, "\n") != want {
		t.Errorf("printed %q, want %q", out, want)
	}
	if saved, err := os.ReadFile(want); err != nil || string(saved) != string(b) {
		t.Errorf("the saved file is not the file given: %q %v", saved, err)
	}
	for _, name := range []string{"my-round", "my-round.json"} {
		if err := os.RemoveAll(filepath.Join(f.dir(), "my-round.json")); err != nil {
			t.Fatal(err)
		}
		code, out, se = f.run(t, RunSave, "doc", "v1", "--file", src, "--run", name, "--json")
		if code != 0 || se != "" {
			t.Fatalf("--run %s: exit %d, stderr %q", name, code, se)
		}
		var got saved
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		if got.File != "my-round.json" || got.Path != filepath.Join(f.dir(), "my-round.json") {
			t.Errorf("--run %s: %+v", name, got)
		}
	}
}

// TestIterationsSaveNeverReplacesARound: a name a round already has is refused, with or without its
// .json, and the first round keeps its bytes.
func TestIterationsSaveNeverReplacesARound(t *testing.T) {
	f := workspace(t)
	before := mustRead(t, f.path())
	src := filepath.Join(t.TempDir(), "round.json")
	write(t, src, `{"round": 2, "intended": "another round", "clean": true}`)
	for _, name := range []string{round, strings.TrimSuffix(round, ".json")} {
		code, out, se := f.run(t, RunSave, "doc", "v1", "--file", src, "--run", name)
		if code != 1 || out != "" || !strings.Contains(se, "already holds the round "+round) {
			t.Errorf("--run %s: exit %d, stdout %q, stderr %q", name, code, out, se)
		}
	}
	if after := mustRead(t, f.path()); string(after) != string(before) {
		t.Error("the first round was replaced")
	}
}

// TestIterationsSaveRefusesAFileThatDoesNotFit: an unknown key, a missing required key and a fix
// with an unknown key are each refused and nothing is written; the book's own round is accepted.
func TestIterationsSaveRefusesAFileThatDoesNotFit(t *testing.T) {
	f := workspace(t)
	for _, tc := range []struct{ name, body, want string }{
		{"an unknown key", `{"round":1,"intended":"x","clean":true,"whychanged":["a"]}`, "whychanged"},
		{"a missing round", `{"intended":"x","clean":true}`, "round"},
		{"a fix with an unknown key", `{"round":1,"intended":"x","clean":true,"fixes":[{"reviewers":["r"],"request":"q","done":"d","why":"because"}]}`, "fixes[0].why"},
		{"an intended that is a number", `{"round":1,"intended":1,"clean":true}`, "intended"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := filepath.Join(t.TempDir(), "round.json")
			write(t, src, tc.body)
			code, out, se := f.run(t, RunSave, "doc", "v1", "--file", src)
			if code != 1 || out != "" || !strings.Contains(se, tc.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out, se)
			}
			ents, err := os.ReadDir(f.dir())
			if err != nil || len(ents) != 1 || ents[0].Name() != round {
				t.Errorf("the rounds changed: %v %v", ents, err)
			}
		})
	}
	// the book's own round, and the older shape, are both accepted
	for i, body := range []string{
		string(mustRead(t, f.path())),
		`{"round":2,"intended":["make it shorter","fix the index"],"clean":false,"proofreader":"not run this round","vet":"ok","changed":["a"],"feedbackUsed":[],"whyNotClean":"the index"}`,
	} {
		src := filepath.Join(t.TempDir(), "round.json")
		write(t, src, body)
		if code, _, se := f.run(t, RunSave, "doc", "v1", "--file", src, "--run", "saved-"+string(rune('a'+i))); code != 0 || se != "" {
			t.Errorf("refused a round that fits: exit %d, stderr %q", code, se)
		}
	}
	if code, _, se := f.run(t, RunSave, "doc", "v1"); code != 2 || !strings.Contains(se, "--file") {
		t.Errorf("no --file: exit %d, stderr %q", code, se)
	}
}

// TestIterationsListReportsABadRoundFile: a round file that does not fit the schema is listed with
// what it holds and reported, and the exit code says so.
func TestIterationsListReportsABadRoundFile(t *testing.T) {
	f := workspace(t)
	write(t, filepath.Join(f.dir(), "2026-12-22-000000.json"), `{"round":"one","intended":"x","clean":true}`)
	code, out, se := f.run(t, RunList, "--json")
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	// stdout holds the one JSON document, so the problem behind the exit code goes to stderr
	if !strings.Contains(se, "iterations/2026-12-22-000000.json: round: is not a whole number") {
		t.Errorf("stderr %q", se)
	}
	var rows []row
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[1].File != "2026-12-22-000000.json" || rows[1].Round != 0 || rows[1].Clean {
		t.Fatalf("got %+v", rows)
	}
	code, out, _ = f.run(t, RunList)
	if code != 1 || !strings.Contains(out, "iterations/2026-12-22-000000.json: round: is not a whole number") {
		t.Errorf("the text form: exit %d\n%s", code, out)
	}
	// and reviews of it: iterations show refuses the file and names the problem
	if code, out, _ = f.run(t, RunShow, "doc", "v1", "2026-12-22-000000.json", "--json"); code != 1 || !strings.Contains(out, "round") {
		t.Errorf("show: exit %d %s", code, out)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
