package reviews

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

// call runs one reviews verb the way cmd/smitten runs it: in memory, with the test's home, a
// fixed SOURCE_DATE_EPOCH (2026-01-01, so a run is named 2026-01-01-000000 and a run is closed on
// 2026-01-01) and a temp folder as the working directory.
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

// workspace is a doc with one version holding the sample review runs of the Clawd book, from
// testdata/journal. The runs start open: the fixture strips
// the book's run.json markers, so whether a run is closed in the book never leaks into a test.
func workspace(t *testing.T) fix {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "work.smit.json"), `{"formats": {"pdf": {}}}`)
	write(t, filepath.Join(dir, "documents", "doc", "doc.smit.json"), `{"current": "v1"}`)
	write(t, filepath.Join(dir, "documents", "doc", "v1", "manuscript.smit.json"), `{"title": "Doc"}`)
	book := filepath.Join(testutil.Root(), "testdata", "journal")
	testutil.CopyDir(t, filepath.Join(book, "reviews"), filepath.Join(dir, "documents", "doc", "v1", "reviews"))
	marks, err := filepath.Glob(filepath.Join(dir, "documents", "doc", "v1", "reviews", "*", "run.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range marks {
		if err := os.Remove(m); err != nil {
			t.Fatal(err)
		}
	}
	return fix{ws: dir, args: []string{"--workspace", dir, "--config", testutil.Config(t)}}
}

// run calls one verb of the fixture, with the fixture's workspace last.
func (f fix) run(t *testing.T, verb func([]string, cli.IO) int, extra ...string) (int, string, string) {
	t.Helper()
	return call(t, verb, append(append([]string{}, extra...), f.args...)...)
}

// version is the fixture's version folder, and runDir one review run inside it.
func (f fix) version() string { return filepath.Join(f.ws, "documents", "doc", "v1") }

func (f fix) runDir(name string) string { return filepath.Join(f.version(), "reviews", name) }

// one is the fixture's doc and version as a line names them.
const one = "doc/v1"

// runs are the book's four review runs, oldest first.
var runs = []string{"2026-12-24-225205", "2026-12-25-081113", "2026-12-25-090845", "2026-12-25-150109"}

// listRows reads the JSON array reviews list prints.
func listRows(t *testing.T, out string) []row {
	t.Helper()
	var rows []row
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return rows
}

// TestReviewsListReadsTheBooksRuns: one row per run folder, in name order, each open (the fixture
// strips the run.json markers) with the findings files it holds.
func TestReviewsListReadsTheBooksRuns(t *testing.T) {
	f := workspace(t)
	code, out, se := f.run(t, RunList, "--json")
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	rows := listRows(t, out)
	if len(rows) != len(runs) {
		t.Fatalf("got %d rows, want %d:\n%s", len(rows), len(runs), out)
	}
	for i, r := range rows {
		if r.Doc != "doc" || r.Version != "v1" || r.Run != runs[i] || r.Closed {
			t.Errorf("row %d: %+v, want %s %s open", i, r, one, runs[i])
		}
		if len(r.Findings) != 1 || r.Findings[0] != "goat.json" {
			t.Errorf("row %d findings: %v", i, r.Findings)
		}
	}
	// the text form is the same rows, one line each, and ends with how to see one in full
	code, out, se = f.run(t, RunList)
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != len(runs)+3 { // the headings, the hint and the line before it
		t.Fatalf("got %d lines:\n%s", len(lines), out)
	}
	if !strings.HasPrefix(testutil.Cells(lines[1]), "doc  v1  "+runs[0]+"  open  goat.json") {
		t.Errorf("first run: %q", lines[1])
	}
	if lines[len(lines)-1] != "Run smitten reviews show <doc> <version> <run> for one run in full." {
		t.Errorf("last line: %q", lines[len(lines)-1])
	}
}

// TestReviewsListFiltersOpenAndClosed: --open leaves a closed run out and --closed shows only it;
// both together is a usage error.
func TestReviewsListFiltersOpenAndClosed(t *testing.T) {
	f := workspace(t)
	closed := runs[1]
	if code, _, se := f.run(t, RunClose, "doc", "v1", closed, "--json"); code != 0 || se != "" {
		t.Fatalf("close: exit %d, stderr %q", code, se)
	}
	code, out, se := f.run(t, RunList, "--open", "--json")
	if code != 0 || se != "" {
		t.Fatalf("--open: exit %d, stderr %q", code, se)
	}
	rows := listRows(t, out)
	if len(rows) != len(runs)-1 {
		t.Fatalf("--open gave %d rows, want %d", len(rows), len(runs)-1)
	}
	for _, r := range rows {
		if r.Run == closed {
			t.Errorf("--open listed the closed run %s", closed)
		}
	}
	code, out, se = f.run(t, RunList, "--closed", "--json")
	if code != 0 || se != "" {
		t.Fatalf("--closed: exit %d, stderr %q", code, se)
	}
	rows = listRows(t, out)
	if len(rows) != 1 || rows[0].Run != closed || !rows[0].Closed {
		t.Fatalf("--closed gave %+v", rows)
	}
	if code, _, se := f.run(t, RunList, "--open", "--closed"); code != 2 || se == "" {
		t.Errorf("--open --closed: exit %d, stderr %q", code, se)
	}
}

// TestReviewsCloseWritesTheDayAndReopenTakesItAway: close writes run.json with the day smitten
// acted (SOURCE_DATE_EPOCH, so 2026-01-01) and reopen writes only {"closed": false}.
func TestReviewsCloseWritesTheDayAndReopenTakesItAway(t *testing.T) {
	f := workspace(t)
	code, out, se := f.run(t, RunClose, "doc", "v1", runs[0])
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	if !strings.HasPrefix(out, one+"  "+runs[0]+"  closed on 2026-01-01\n") {
		t.Errorf("close printed %q", out)
	}
	b, err := os.ReadFile(filepath.Join(f.runDir(runs[0]), "run.json"))
	if err != nil || string(b) != "{\n  \"closed\": true,\n  \"closedOn\": \"2026-01-01\"\n}\n" {
		t.Fatalf("run.json: %q %v", b, err)
	}
	// the same run reopened through --json, then listed as open again
	code, out, se = f.run(t, RunReopen, "doc", "v1", runs[0], "--json")
	if code != 0 || se != "" {
		t.Fatalf("reopen: exit %d, stderr %q", code, se)
	}
	var got statusOut
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.Doc != "doc" || got.Version != "v1" || got.Run != runs[0] || got.Closed || got.ClosedOn != "" ||
		got.Path != filepath.Join(f.runDir(runs[0]), "run.json") {
		t.Errorf("reopen: %+v", got)
	}
	if b, err = os.ReadFile(filepath.Join(f.runDir(runs[0]), "run.json")); err != nil || string(b) != "{\n  \"closed\": false\n}\n" {
		t.Errorf("run.json after reopen: %q %v", b, err)
	}
	if code, out, _ = f.run(t, RunList, "--open", "--json"); code != 0 || len(listRows(t, out)) != len(runs) {
		t.Errorf("after reopen --open: exit %d %s", code, out)
	}
	// a run that is not there is exit 2 and names the runs the version holds
	code, _, se = f.run(t, RunClose, "doc", "v1", "no-such-run")
	if code != 2 || !strings.Contains(se, "no-such-run") || !strings.Contains(se, runs[0]) {
		t.Errorf("a missing run: exit %d, stderr %q", code, se)
	}
}

// TestReviewsSaveNamesTheRunFromTheClock: with no --run the run is named with the time config's
// nextRun gives (SOURCE_DATE_EPOCH, so 2026-01-01-000000), and with --run it is that run.
func TestReviewsSaveNamesTheRunFromTheClock(t *testing.T) {
	f := workspace(t)
	src := filepath.Join(t.TempDir(), "findings.json")
	book := filepath.Join(testutil.Root(), "testdata", "journal", "reviews", runs[0], "goat.json")
	b, err := os.ReadFile(book)
	if err != nil {
		t.Fatal(err)
	}
	write(t, src, string(b))
	rev := []string{"--reviewer", "goat", "--file", src}

	code, out, se := f.run(t, RunSave, append([]string{"doc", "v1"}, rev...)...)
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	want := filepath.Join(f.version(), "reviews", "2026-01-01-000000", "goat.json")
	if strings.TrimRight(out, "\n") != want {
		t.Errorf("printed %q, want %q", out, want)
	}
	if saved, err := os.ReadFile(want); err != nil || string(saved) != string(b) {
		t.Errorf("the saved file is not the file given: %q %v", saved, err)
	}
	// with --run the run is the one named, and --json says what was written
	code, out, se = f.run(t, RunSave, append(append([]string{"doc", "v1"}, rev...), "--run", "my-review", "--json")...)
	if code != 0 || se != "" {
		t.Fatalf("--run: exit %d, stderr %q", code, se)
	}
	var got saved
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.Reviewer != "goat" || got.Run != "my-review" || got.File != "goat.json" ||
		got.Path != filepath.Join(f.version(), "reviews", "my-review", "goat.json") {
		t.Errorf("--run: %+v", got)
	}
	if _, err := os.Stat(got.Path); err != nil {
		t.Errorf("nothing was written: %v", err)
	}
	// a second reader of the same run is a second file beside the first
	if code, _, se = f.run(t, RunSave, append(append([]string{"doc", "v1"}, rev...), "--run", "my-review")...); code != 0 || se != "" {
		t.Errorf("the same run again: exit %d, stderr %q", code, se)
	}
}

// TestReviewsSaveRefusesAFileThatDoesNotFit: a bad severity, an unknown key and an empty findings
// list with no summary are each refused, and nothing is written.
func TestReviewsSaveRefusesAFileThatDoesNotFit(t *testing.T) {
	f := workspace(t)
	for _, tc := range []struct{ name, reviewer, body, want string }{
		{"a bad severity", "r1", `{"reviewer":"r1","manuscriptHash":"h","from":"manuscript","reads":"manuscript","findings":[{"where":"w","quote":"q","issue":"i","fix":"f","severity":"mustt"}]}`, "severity"},
		{"an unknown key", "r2", `{"reviewer":"r2","manuscriptHash":"h","from":"manuscript","reads":"manuscript","notes":"x","findings":[]}`, "notes"},
		{"no findings and no summary", "r3", `{"reviewer":"r3","manuscriptHash":"h","from":"manuscript","reads":"manuscript","findings":[]}`, "summary"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := filepath.Join(t.TempDir(), "findings.json")
			write(t, src, tc.body)
			code, out, se := f.run(t, RunSave, append([]string{"doc", "v1", "--reviewer", tc.reviewer, "--file", src}, f.args...)...)
			if code != 1 || out != "" || !strings.Contains(se, tc.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out, se)
			}
			if ents, err := os.ReadDir(filepath.Join(f.version(), "reviews")); err != nil || len(ents) != len(runs) {
				t.Errorf("the runs changed: %v %v", ents, err)
			}
		})
	}
}

// TestReviewsSaveRefusesAReviewerThatIsNotTheFilesOwn: --reviewer names the file, so it must be the
// reviewer the file says it is, and a name that is not a name is a usage error.
func TestReviewsSaveRefusesAReviewerThatIsNotTheFilesOwn(t *testing.T) {
	f := workspace(t)
	src := filepath.Join(t.TempDir(), "findings.json")
	write(t, src, `{"reviewer":"goat","manuscriptHash":"h","from":"manuscript","reads":"manuscript","summary":"s","findings":[]}`)
	code, out, se := f.run(t, RunSave, "doc", "v1", "--reviewer", "someone-else", "--file", src)
	if code != 1 || out != "" || !strings.Contains(se, "goat") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, se)
	}
	for _, bad := range []string{"run", "../x", "a/b"} {
		if code, _, se := f.run(t, RunSave, "doc", "v1", "--reviewer", bad, "--file", src); code != 2 || se == "" {
			t.Errorf("--reviewer %q: exit %d, stderr %q", bad, code, se)
		}
	}
	if code, _, se := f.run(t, RunSave, "doc", "v1", "--file", src); code != 2 || !strings.Contains(se, "--reviewer") {
		t.Errorf("no --reviewer: exit %d, stderr %q", code, se)
	}
	if code, _, se := f.run(t, RunSave, "doc", "v1", "--reviewer", "goat"); code != 2 || !strings.Contains(se, "--file") {
		t.Errorf("no --file: exit %d, stderr %q", code, se)
	}
}

// TestReviewsShowPrintsEveryFileAndRefusesABadOne: the run's status and each findings file, and
// every schema problem when a file does not fit.
func TestReviewsShowPrintsEveryFileAndRefusesABadOne(t *testing.T) {
	f := workspace(t)
	code, out, se := f.run(t, RunShow, "doc", "v1", runs[0], "--json")
	if code != 0 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	var got struct {
		Doc       string `json:"doc"`
		Version   string `json:"version"`
		Run       string `json:"run"`
		Closed    bool   `json:"closed"`
		ClosedOn  string `json:"closedOn"`
		Reviewers []struct {
			File     string          `json:"file"`
			Findings json.RawMessage `json:"findings"`
		} `json:"reviewers"`
		Errors []string `json:"errors"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.Doc != "doc" || got.Version != "v1" || got.Run != runs[0] || got.Closed || got.ClosedOn != "" || len(got.Errors) != 0 {
		t.Errorf("%+v", got)
	}
	if len(got.Reviewers) != 1 || got.Reviewers[0].File != "goat.json" {
		t.Fatalf("reviewers: %+v", got.Reviewers)
	}
	var file shownFindings
	if err := json.Unmarshal(got.Reviewers[0].Findings, &file); err != nil {
		t.Fatal(err)
	}
	if file.Reviewer != "goat" || file.From != "manuscript" || len(file.Findings) != 2 ||
		file.Findings[0].Severity != "must" || file.Findings[0].Where == "" {
		t.Errorf("the file's own keys: %+v", file)
	}
	// the text form prints the run's status and the file's own JSON, indented
	code, out, se = f.run(t, RunShow, "doc", "v1", runs[0])
	if code != 0 || se != "" {
		t.Fatalf("text: exit %d, stderr %q", code, se)
	}
	if !strings.HasPrefix(out, one+"  "+runs[0]+"  open\n\ngoat.json\n{\n") ||
		!strings.Contains(out, "\n  \"reviewer\": \"goat\",\n") {
		t.Errorf("text:\n%s", out)
	}
	// a file that does not fit is refused with every problem named, and the run is still printed
	write(t, filepath.Join(f.runDir(runs[0]), "broken.json"), `{"reviewer":"broken","manuscriptHash":"h","from":"manuscript","reads":"manuscript","findings":[{"where":"w","quote":"q","issue":"i","fix":"f","severity":"mustt"}],"extra":1}`)
	code, out, se = f.run(t, RunShow, "doc", "v1", runs[0], "--json")
	if code != 1 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	for _, want := range []string{"reviews/" + runs[0] + "/broken.json: extra", "findings[0].severity", "is not one of must, should, could"} {
		if !strings.Contains(out, want) {
			t.Errorf("the problems do not name %q:\n%s", want, out)
		}
	}
	code, out, se = f.run(t, RunShow, "doc", "v1", runs[0])
	if code != 1 || !strings.Contains(out, "broken.json") || !strings.Contains(out, "unknown key") {
		t.Errorf("the text form: exit %d\n%s\n%s", code, out, se)
	}
}

// TestReviewsShowChecksOffEachFinding: the book's own round answers both findings of its first run,
// so each is done and names that round; without the round file the state stands and no round is
// named; a finding with no result is open.
func TestReviewsShowChecksOffEachFinding(t *testing.T) {
	f := workspace(t)
	const file = "2026-12-24-225206.json"
	b, err := os.ReadFile(filepath.Join(testutil.Root(), "testdata", "journal", "iterations", file))
	if err != nil {
		t.Fatal(err)
	}
	read := func() []check {
		t.Helper()
		code, out, se := f.run(t, RunShow, "doc", "v1", runs[0], "--json")
		if code != 0 || se != "" {
			t.Fatalf("exit %d, stderr %q", code, se)
		}
		var got showOut
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatal(err)
		}
		if len(got.Checkoff) != 2 {
			t.Fatalf("checkoff: %+v", got.Checkoff)
		}
		return got.Checkoff
	}
	for _, k := range read() {
		if k.State != "done" || len(k.Rounds) != 0 {
			t.Errorf("with no round: %+v", k)
		}
	}
	write(t, filepath.Join(f.version(), "iterations", file), string(b))
	for _, k := range read() {
		if k.Reviewer != "goat" || k.State != "done" || strings.Join(k.Rounds, " ") != file {
			t.Errorf("with the round: %+v", k)
		}
	}
	_, out, _ := f.run(t, RunShow, "doc", "v1", runs[0])
	if !strings.Contains(out, "\nCheck-off\n  done  goat: ") || !strings.Contains(out, "(iterations/"+file+")") {
		t.Errorf("text:\n%s", out)
	}
	path := filepath.Join(f.runDir(runs[0]), "goat.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, strings.Replace(string(raw), "\"decision\": \"accept\",\n      \"result\": \"done\"", "\"decision\": \"accept\"", 1))
	if got := read(); got[0].State != "open" || got[1].State != "done" {
		t.Errorf("a finding with no result: %+v", got)
	}
}

// TestReviewsShowOfAMissingRun: exit 2, naming what the version or the workspace holds.
func TestReviewsShowOfAMissingRun(t *testing.T) {
	f := workspace(t)
	code, out, se := f.run(t, RunShow, "doc", "v1", "nope")
	if code != 2 || out != "" || !strings.Contains(se, "nope") || !strings.Contains(se, runs[0]) {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, se)
	}
	if code, _, se := f.run(t, RunShow, "doc", "v9", runs[0]); code != 2 || !strings.Contains(se, "v9") {
		t.Errorf("a missing version: exit %d, stderr %q", code, se)
	}
	if code, _, se := f.run(t, RunShow, "no-doc", "v1", runs[0]); code != 2 || !strings.Contains(se, "no-doc") {
		t.Errorf("a missing doc: exit %d, stderr %q", code, se)
	}
	if code, _, se := f.run(t, RunShow, "doc", "v1"); code != 2 || !strings.Contains(se, "<doc> <version> <run>") {
		t.Errorf("too few words: exit %d, stderr %q", code, se)
	}
}

// TestReviewsListScopesByDocAndVersion: with no --doc every doc's every version, with --doc that
// doc's versions, and with both one version. A doc or version that is not there is exit 2.
func TestReviewsListScopesByDocAndVersion(t *testing.T) {
	f := workspace(t)
	clean := `{"reviewer":"one","manuscriptHash":"h","from":"manuscript","reads":"manuscript","summary":"s","findings":[]}`
	for _, v := range []string{"v1", "v2"} {
		write(t, filepath.Join(f.ws, "documents", "other", v, "manuscript.smit.json"), `{"title": "Other"}`)
		write(t, filepath.Join(f.ws, "documents", "other", v, "reviews", "r", "one.json"), clean)
	}
	write(t, filepath.Join(f.ws, "documents", "other", "doc.smit.json"), `{"current": "v2"}`)

	code, out, _ := f.run(t, RunList, "--json")
	if code != 0 || len(listRows(t, out)) != len(runs)+2 {
		t.Fatalf("every version: exit %d\n%s", code, out)
	}
	if code, out, _ = f.run(t, RunList, "--doc", "other", "--json"); code != 0 || len(listRows(t, out)) != 2 {
		t.Fatalf("--doc: exit %d\n%s", code, out)
	}
	if code, out, _ = f.run(t, RunList, "--doc", "other", "--version", "v2", "--json"); code != 0 {
		t.Fatalf("--doc --version: exit %d\n%s", code, out)
	}
	rows := listRows(t, out)
	if len(rows) != 1 || rows[0].Version != "v2" {
		t.Fatalf("--doc --version: %+v", rows)
	}
	// The skills name a version as <doc>/<version>. It came back as "no review runs".
	if code, out, _ = f.run(t, RunList, "--doc", "other/v2", "--json"); code != 0 {
		t.Fatalf("--doc other/v2: exit %d\n%s", code, out)
	}
	if rows := listRows(t, out); len(rows) != 1 || rows[0].Version != "v2" {
		t.Fatalf("--doc other/v2: %+v", rows)
	}
	if code, _, se := f.run(t, RunList, "--doc", "other/v9"); code != 2 || !strings.Contains(se, "v9") {
		t.Errorf("a missing version as other/v9: exit %d, stderr %q", code, se)
	}
	if code, _, se := f.run(t, RunList, "--version", "v1"); code != 2 || !strings.Contains(se, "--doc") {
		t.Errorf("--version with no --doc: exit %d, stderr %q", code, se)
	}
	if code, _, se := f.run(t, RunList, "--doc", "other", "--version", "v9"); code != 2 || !strings.Contains(se, "v9") {
		t.Errorf("a missing version: exit %d, stderr %q", code, se)
	}
	if code, _, se := f.run(t, RunList, "--doc", "nope"); code != 2 || !strings.Contains(se, "nope") {
		t.Errorf("a missing doc: exit %d, stderr %q", code, se)
	}
	if code, _, se := f.run(t, RunList, "extra"); code != 2 {
		t.Errorf("an argument: exit %d, stderr %q", code, se)
	}
}

// TestReviewsListReportsABrokenRunJSON: a run.json that does not fit the schema is listed as open
// and reported, and the exit code says so.
func TestReviewsListReportsABrokenRunJSON(t *testing.T) {
	f := workspace(t)
	write(t, filepath.Join(f.runDir(runs[0]), "run.json"), `{"closed": "yes"}`)
	code, out, se := f.run(t, RunList, "--json")
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	// stdout holds the one JSON document, so the problem behind the exit code goes to stderr
	if !strings.Contains(se, "run.json: closed: is not true or false") {
		t.Errorf("stderr %q", se)
	}
	rows := listRows(t, out)
	if len(rows) != len(runs) || rows[0].Run != runs[0] || rows[0].Closed {
		t.Fatalf("the run is not listed as open: %+v", rows)
	}
	code, out, _ = f.run(t, RunList)
	if code != 1 || !strings.Contains(out, "run.json: closed: is not true or false") {
		t.Errorf("the text form: exit %d\n%s", code, out)
	}
	// the same file makes reviews show refuse the run
	if code, out, _ = f.run(t, RunShow, "doc", "v1", runs[0], "--json"); code != 1 || !strings.Contains(out, "closed") {
		t.Errorf("show: exit %d %s", code, out)
	}
}

// shownFindings is the shape of one findings file, read back out of reviews show.
type shownFindings struct {
	Reviewer string `json:"reviewer"`
	From     string `json:"from"`
	Findings []struct {
		Where    string `json:"where"`
		Severity string `json:"severity"`
	} `json:"findings"`
}

// TestReviewsCloseKeepsTheFirstDay: a run closed before stays closed on its first day.
func TestReviewsCloseKeepsTheFirstDay(t *testing.T) {
	f := workspace(t)
	mark := filepath.Join(f.runDir(runs[0]), "run.json")
	was := `{"closed": true, "closedOn": "2025-12-25"}`
	write(t, mark, was)
	code, out, se := f.run(t, RunClose, "doc", "v1", runs[0])
	if code != 0 || se != "" || !strings.Contains(out, "closed on 2025-12-25") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, se)
	}
	if b, err := os.ReadFile(mark); err != nil || string(b) != was {
		t.Errorf("run.json: %q %v", b, err)
	}
}

// TestReviewsWithAnUnreadableRunFile: a run.json that is there and cannot be read is reported by list
// and show, and close and reopen leave it alone.
func TestReviewsWithAnUnreadableRunFile(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("a file nobody may read needs a system with file modes and a user who is not root")
	}
	f := workspace(t)
	mark := filepath.Join(f.runDir(runs[0]), "run.json")
	was := `{"closed": true, "closedOn": "2025-12-25"}`
	write(t, mark, was)
	if err := os.Chmod(mark, 0); err != nil {
		t.Fatal(err)
	}
	if code, out, se := f.run(t, RunList); code != 1 || !strings.Contains(out+se, "cannot be read") {
		t.Errorf("list: exit %d, stdout %q, stderr %q", code, out, se)
	}
	if code, out, se := f.run(t, RunShow, "doc", "v1", runs[0]); code != 1 || !strings.Contains(out+se, "cannot be read") {
		t.Errorf("show: exit %d, stdout %q, stderr %q", code, out, se)
	}
	for name, verb := range map[string]func([]string, cli.IO) int{"close": RunClose, "reopen": RunReopen} {
		if code, _, se := f.run(t, verb, "doc", "v1", runs[0]); code != 2 || !strings.Contains(se, "cannot read") {
			t.Errorf("%s: exit %d, stderr %q", name, code, se)
		}
	}
	if err := os.Chmod(mark, 0o644); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(mark); err != nil || string(b) != was {
		t.Errorf("run.json: %q %v", b, err)
	}
}
