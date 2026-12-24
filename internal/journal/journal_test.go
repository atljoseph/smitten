package journal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/cli"
	"docsmith/internal/testutil"
)

// versionDir is the dont-confuse-me v1 folder of the test workspace: Joseph's own review runs
// and iteration rounds.
func versionDir(t *testing.T) string {
	t.Helper()
	p := filepath.Join(testutil.Workspace(), "documents", "dont-confuse-me", "v1")
	if _, err := os.Stat(filepath.Join(p, "reviews")); err != nil {
		t.Fatalf("the book's reviews folder is missing: %v", err)
	}
	return p
}

func read(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestFindingsSchemaAcceptsTheBooksRealFiles: the four findings files of the book pass, the three
// empty ones with their summary and the one with two findings.
func TestFindingsSchemaAcceptsTheBooksRealFiles(t *testing.T) {
	all, err := filepath.Glob(filepath.Join(versionDir(t), "reviews", "*", "*.json"))
	var runs []string
	for _, p := range all {
		// A closed run holds a run.json marker beside its findings file; the marker is not a
		// findings file, so the test skips it and the book's closed state never matters here.
		if filepath.Base(p) != "run.json" {
			runs = append(runs, p)
		}
	}
	if err != nil || len(runs) != 4 {
		t.Fatalf("the book holds %d findings files, want 4: %v", len(runs), err)
	}
	withFindings, summaries := 0, 0
	for _, p := range runs {
		probs := ValidateFindings(read(t, p))
		if len(probs) != 0 {
			t.Errorf("%s: %v", filepath.Base(filepath.Dir(p)), probs)
		}
		data, err := DecodeFindings(read(t, p))
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(p), err)
			continue
		}
		if data.Reviewer != "jack-of-all-trades" || data.From != "manuscript" || data.Reads != "manuscript" || len(data.ManuscriptHash) != 64 {
			t.Errorf("%s: %+v", filepath.Base(p), data)
		}
		if len(data.Findings) == 0 {
			summaries++
			if data.Summary != "no issues found" {
				t.Errorf("%s: summary %q", filepath.Base(p), data.Summary)
			}
		} else {
			withFindings++
			for _, f := range data.Findings {
				if f.Severity != "could" || f.Where == "" || f.Quote == "" || f.Issue == "" || f.Fix == "" || f.Result != "done" || f.Hat != "first-timer" {
					t.Errorf("%s: finding %+v", filepath.Base(p), f)
				}
			}
		}
	}
	if withFindings != 1 || summaries != 3 {
		t.Errorf("the book holds %d files with findings and %d clean ones, want 1 and 3", withFindings, summaries)
	}
}

// TestFindingsSchemaRefusesAFileThatDoesNotFit: a bad severity, an unknown key at either level, a
// missing key, an empty findings list with no summary and a bad word.
func TestFindingsSchemaRefusesAFileThatDoesNotFit(t *testing.T) {
	good := `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","summary":"no issues found","findings":[]}`
	if probs := ValidateFindings([]byte(good)); len(probs) != 0 {
		t.Fatalf("a clean file: %v", probs)
	}
	for _, tc := range []struct{ name, in, want string }{
		{"a bad severity", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","findings":[{"where":"w","quote":"q","issue":"i","fix":"f","severity":"mustt"}]}`, "severity"},
		{"an unknown top-level key", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","notes":"x","findings":[]}`, "notes"},
		{"an unknown finding key", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","findings":[{"where":"w","quote":"q","issue":"i","fix":"f","severity":"must","hat":"h","note":"n"}]}`, "findings[0].note"},
		{"an empty list with no summary", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","findings":[]}`, "summary"},
		{"an empty summary with an empty list", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","summary":"","findings":[]}`, "summary"},
		{"a missing reviewer", `{"manuscriptHash":"abc","from":"manuscript","reads":"manuscript","summary":"s","findings":[]}`, "reviewer"},
		{"an empty manuscriptHash", `{"reviewer":"r","manuscriptHash":"","from":"manuscript","reads":"manuscript","summary":"s","findings":[]}`, "manuscriptHash"},
		{"a bad from", `{"reviewer":"r","manuscriptHash":"abc","from":"everywhere","reads":"manuscript","summary":"s","findings":[]}`, "from"},
		{"a bad result", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","findings":[{"where":"w","quote":"q","issue":"i","fix":"f","severity":"must","result":"fixed"}]}`, "result"},
		{"a bad decision", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","findings":[{"where":"w","quote":"q","issue":"i","fix":"f","severity":"must","decision":"no"}]}`, "decision"},
		{"a missing fix", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","findings":[{"where":"w","quote":"q","issue":"i","severity":"must"}]}`, "fix"},
		{"findings is not a list", `{"reviewer":"r","manuscriptHash":"abc","from":"manuscript","reads":"manuscript","findings":"none"}`, "findings"},
		{"not JSON at all", `{`, "is not valid JSON"},
		{"not an object", `[]`, "is not a JSON object"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probs := ValidateFindings([]byte(tc.in))
			if len(probs) == 0 {
				t.Fatalf("accepted: %s", tc.in)
			}
			var lines []string
			for _, p := range probs {
				lines = append(lines, p.String())
			}
			joined := strings.Join(lines, "\n")
			if !strings.Contains(joined, tc.want) {
				t.Errorf("the problems do not name %q:\n%s", tc.want, joined)
			}
		})
	}
}

// TestFindingsSchemaNamesEveryKeyItHolds: the message of an unknown key lists the keys.
func TestFindingsSchemaNamesEveryKeyItHolds(t *testing.T) {
	probs := ValidateFindings([]byte(`{"nope":1}`))
	if len(probs) == 0 {
		t.Fatal("accepted an empty file")
	}
	msg := probs[0].String()
	for _, k := range []string{"reviewer", "manuscriptHash", "from", "reads", "summary", "findings"} {
		if !strings.Contains(msg, k) {
			t.Errorf("the message does not name the key %s: %s", k, msg)
		}
	}
}

// TestRoundSchemaAcceptsTheBooksRealRounds: the dont-confuse-me round and the older clawd round,
// which is written in the older shape.
func TestRoundSchemaAcceptsTheBooksRealRounds(t *testing.T) {
	dcm := filepath.Join(versionDir(t), "iterations", "2026-12-21-093554.json")
	clawd := filepath.Join(testutil.Root(), "testdata", "rounds", "2026-12-18-035524.json")
	for _, p := range []string{dcm, clawd} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if probs := ValidateRound(read(t, p)); len(probs) != 0 {
			t.Errorf("%s: %v", filepath.Base(p), probs)
		}
	}
}

// TestRoundSchemaRefusesAFileThatDoesNotFit: an unknown key, a missing required key, a bad fixes
// entry and a bad date are each refused.
func TestRoundSchemaRefusesAFileThatDoesNotFit(t *testing.T) {
	good := `{"round":1,"intended":"make it shorter","clean":true}`
	if probs := ValidateRound([]byte(good)); len(probs) != 0 {
		t.Fatalf("a small round: %v", probs)
	}
	if probs := ValidateRound([]byte(`{"round":1,"intended":["one","two"],"clean":false,"proofreader":"not run this round"}`)); len(probs) != 0 {
		t.Fatalf("the older shape: %v", probs)
	}
	for _, tc := range []struct{ name, in, want string }{
		{"an unknown key", `{"round":1,"intended":"x","clean":true,"whychanged":["a"]}`, "whychanged"},
		{"a missing round", `{"intended":"x","clean":true}`, "round"},
		{"a missing intended", `{"round":1,"clean":true}`, "intended"},
		{"a missing clean", `{"round":1,"intended":"x"}`, "clean"},
		{"a round that is not a number", `{"round":"one","intended":"x","clean":true}`, "round"},
		{"a fix with an unknown key", `{"round":1,"intended":"x","clean":true,"fixes":[{"reviewers":["r"],"request":"q","done":"d","why":"because"}]}`, "fixes[0].why"},
		{"a fix with no reviewers", `{"round":1,"intended":"x","clean":true,"fixes":[{"request":"q","done":"d"}]}`, "fixes[0].reviewers"},
		{"an empty reviewer in a fix", `{"round":1,"intended":"x","clean":true,"fixes":[{"reviewers":[""],"request":"q","done":"d"}]}`, "fixes[0].reviewers[0]"},
		{"a compare with an unknown key", `{"round":1,"intended":"x","clean":true,"compare":{"oldFile":"a","newFile":"b","lostPercent":0.4,"lostWords":["a"],"note":"n","loss":1}}`, "compare.loss"},
		{"a vet that is not a string", `{"round":1,"intended":"x","clean":true,"vet":{"ok":true}}`, "vet"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probs := ValidateRound([]byte(tc.in))
			if len(probs) == 0 {
				t.Fatalf("accepted: %s", tc.in)
			}
			var lines []string
			for _, p := range probs {
				lines = append(lines, p.String())
			}
			if joined := strings.Join(lines, "\n"); !strings.Contains(joined, tc.want) {
				t.Errorf("the problems do not name %q:\n%s", tc.want, joined)
			}
		})
	}
}

// TestRunStatusSchema: run.json holds closed and closedOn, a closedOn is a date, and an unknown
// key is refused.
func TestRunStatusSchema(t *testing.T) {
	for _, in := range []string{`{"closed":false}`, `{"closed":true,"closedOn":"2026-12-21"}`} {
		if probs := ValidateRun([]byte(in)); len(probs) != 0 {
			t.Errorf("%s: %v", in, probs)
		}
	}
	for _, tc := range []struct{ in, want string }{
		{`{"closed":"yes"}`, "closed"},
		{`{"closed":true}`, "closedOn"},
		{`{"closed":true,"closedOn":"21-12-2026"}`, "closedOn"},
		{`{"closed":true,"closedOn":"2026-12-21","by":"joseph"}`, "by"},
	} {
		probs := ValidateRun([]byte(tc.in))
		if len(probs) == 0 || !strings.Contains(probs[0].String(), tc.want) {
			t.Errorf("%s: %v, want a problem naming %q", tc.in, probs, tc.want)
		}
	}
}

// TestStatusJSON: what reviews close and reopen write.
func TestStatusJSON(t *testing.T) {
	c := cli.IO{Env: []string{"SOURCE_DATE_EPOCH=1767225600"}}
	if got := string(StatusJSON(c, true)); got != "{\n  \"closed\": true,\n  \"closedOn\": \"2026-01-01\"\n}\n" {
		t.Errorf("closed: %q", got)
	}
	if got := string(StatusJSON(c, false)); got != "{\n  \"closed\": false\n}\n" {
		t.Errorf("open: %q", got)
	}
}

// TestNextRunAndDateReadSourceDateEpoch: the run name and the date come from SOURCE_DATE_EPOCH
// when it is set, as config's nextRun does, and from now when it is not.
func TestNextRunAndDateReadSourceDateEpoch(t *testing.T) {
	c := cli.IO{Env: []string{"SOURCE_DATE_EPOCH=1767225600"}}
	if got := NextRun(c); got != "2026-01-01-000000" {
		t.Errorf("nextRun: %q", got)
	}
	if got := Date(c); got != "2026-01-01" {
		t.Errorf("date: %q", got)
	}
	bad := cli.IO{Env: []string{"SOURCE_DATE_EPOCH=not-a-number"}}
	if got := NextRun(bad); !strings.HasPrefix(got, "20") || len(got) != len("2006-01-02-150405") {
		t.Errorf("a bad SOURCE_DATE_EPOCH: %q", got)
	}
}

// TestRunsAndRounds: the run folders and the round files of a version folder, in name order, with
// run.json left out of the findings files.
func TestRunsAndRounds(t *testing.T) {
	dir := t.TempDir()
	mk := func(p, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk(filepath.Join(dir, "reviews", "b-run", "one.json"), `{"reviewer":"one","manuscriptHash":"h","from":"manuscript","reads":"manuscript","summary":"s","findings":[]}`)
	mk(filepath.Join(dir, "reviews", "a-run", "run.json"), `{"closed":true,"closedOn":"2026-01-01"}`)
	mk(filepath.Join(dir, "reviews", "a-run", "two.json"), `{"reviewer":"two","manuscriptHash":"h","from":"manuscript","reads":"manuscript","summary":"s","findings":[]}`)
	mk(filepath.Join(dir, "reviews", ".hidden", "x.json"), `{}`)
	mk(filepath.Join(dir, "iterations", "2026-01-02-000000.json"), `{"round":1,"intended":"x","clean":true}`)
	mk(filepath.Join(dir, "iterations", "2026-01-01-000000.json"), `{"round":1,"intended":"x","clean":true}`)

	runs := Runs(dir)
	if len(runs) != 2 {
		t.Fatalf("runs: %+v", runs)
	}
	if runs[0].Name != "a-run" || !runs[0].Status.Closed || runs[0].Status.ClosedOn != "2026-01-01" {
		t.Errorf("a-run: %+v", runs[0])
	}
	if strings.Join(runs[0].Files, ",") != "two.json" || strings.Join(runs[1].Files, ",") != "one.json" {
		t.Errorf("files: %+v %+v", runs[0], runs[1])
	}
	rounds := Rounds(dir)
	if len(rounds) != 2 || rounds[0].File != "2026-01-01-000000.json" || rounds[1].File != "2026-01-02-000000.json" {
		t.Errorf("rounds: %+v", rounds)
	}
	if got := Rounds(filepath.Join(dir, "none")); len(got) != 0 {
		t.Errorf("a folder with no iterations: %+v", got)
	}
}

// TestReadStatusOfAMissingFileIsOpen, and a file that does not fit is reported.
func TestReadStatus(t *testing.T) {
	dir := t.TempDir()
	st, probs := ReadStatus(dir)
	if st.Closed || st.ClosedOn != "" || len(probs) != 0 {
		t.Errorf("a missing run.json: %+v %v", st, probs)
	}
	if err := os.WriteFile(filepath.Join(dir, "run.json"), []byte(`{"closed":"yes"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	st, probs = ReadStatus(dir)
	if st.Closed || len(probs) != 1 {
		t.Errorf("a bad run.json: %+v %v", st, probs)
	}
}

// TestVersions: the versions of a workspace, narrowed by --doc and --version.
func TestVersions(t *testing.T) {
	ws := t.TempDir()
	mk := func(p, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{
		"documents/a-doc/doc.smith.json", "documents/b-doc/doc.smith.json",
		"documents/a-doc/v1/manuscript.smith.json", "documents/b-doc/v1/manuscript.smith.json",
		"documents/b-doc/v2/manuscript.smith.json",
	} {
		mk(filepath.Join(ws, p), `{}`)
	}
	got, err := Versions(ws, "", "")
	if err != nil || len(got) != 3 || got[0].Doc != "a-doc" || got[1].Doc != "b-doc" || got[1].Version != "v1" || got[2].Version != "v2" {
		t.Fatalf("every version: %+v %v", got, err)
	}
	got, err = Versions(ws, "b-doc", "")
	if err != nil || len(got) != 2 || got[0].Dir != filepath.Join(ws, "documents", "b-doc", "v1") {
		t.Errorf("one doc: %+v %v", got, err)
	}
	got, err = Versions(ws, "b-doc", "v2")
	if err != nil || len(got) != 1 || got[0].Version != "v2" {
		t.Errorf("one version: %+v %v", got, err)
	}
	if _, err = Versions(ws, "no-doc", ""); err == nil || !strings.Contains(err.Error(), "no-doc") {
		t.Errorf("a doc that is not there: %v", err)
	}
	if _, err = Versions(ws, "b-doc", "v9"); err == nil || !strings.Contains(err.Error(), "v9") {
		t.Errorf("a version that is not there: %v", err)
	}
	if _, err = Versions(ws, "", "v1"); err == nil {
		t.Error("--version with no --doc")
	}
}

// TestCompactObject keeps a file's own bytes as one compact JSON document, and says false for
// something that is not a JSON object.
func TestCompactObject(t *testing.T) {
	got, ok := CompactObject([]byte("{\n  \"round\": 1,\n  \"clean\": true\n}"))
	if !ok || string(got) != `{"round":1,"clean":true}` {
		t.Errorf("%q %v", got, ok)
	}
	if _, ok := CompactObject([]byte(`[`)); ok {
		t.Error("not JSON")
	}
	if _, ok := CompactObject([]byte(`[]`)); ok {
		t.Error("not an object")
	}
}
