package vet

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/review"
	"smitten/internal/testutil"
)

// Each place a disposition can be set, the first that is set winning: the command, the reviewer's own file,
// the manuscript, the doc, the workspace, the user's own settings, then fair. The words of the one that wins are in the prompt, right
// before the document, and no other's are.
func TestTheClosestDispositionWins(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	put := func(rel, body string) { write(t, filepath.Join(ws, filepath.FromSlash(rel)), body) }
	put("documents/doc/v1/manuscript.smit.json", `{"title":"Doc","reviewers":["hat-two"]}`)
	check := func(step, want string, extra ...string) string {
		t.Helper()
		code, r := vetReport(t, ws, extra...)
		if code != 0 || len(r.Reviewers) != 1 {
			t.Fatalf("%s: exit %d, %v, readers %v", step, code, r.Errors, r.Reviewers)
		}
		got := r.Reviewers[0]
		if from := map[string]string{"nothing set": "default", "the user's own": "user", "workspace": "workspace", "doc": "doc", "manuscript": "manuscript",
			"the reviewer's own fair": "reviewer", "the command": "command", "the command, for one reviewer": "command"}[step]; got.Disposition != want || got.DispositionFrom != from {
			t.Errorf("%s: disposition %q from %q, want %q from %q", step, got.Disposition, got.DispositionFrom, want, from)
		}
		block := review.DispositionBlock(want)
		if (want == review.Fair) != (block == "") || !strings.Contains(got.Prompt, block+"{{context}}") {
			t.Errorf("%s: the words of %s are not right before the document:\n%s", step, want, got.Prompt)
		}
		if n := strings.Count(got.Prompt, "## Disposition: "); (want == review.Fair && n != 0) || (want != review.Fair && n != 1) {
			t.Errorf("%s: %d dispositions in the prompt", step, n)
		}
		return got.Prompt
	}
	unset := check("nothing set", "fair")
	user := filepath.Join(t.TempDir(), "user.smit.json")
	write(t, user, `{"reviewerDispositionDefault": "hard"}`)
	check("the user's own", "hard", "--config", user)
	put("work.smit.json", `{"formats": {"pdf": {}}, "reviewerDispositionDefault": "easy"}`)
	check("workspace", "easy", "--config", user)
	put("documents/doc/doc.smit.json", `{"current":"v1", "reviewerDispositionDefault": "hard"}`)
	check("doc", "hard")
	put("documents/doc/v1/manuscript.smit.json", `{"title":"Doc","reviewers":["hat-two"],"reviewerDispositionDefault":"roast"}`)
	check("manuscript", "roast")
	put("roles/hat-two.json", hat("hat-two", `, "disposition": "fair"`))
	if own := check("the reviewer's own fair", "fair"); own != unset {
		t.Errorf("a fair prompt is not the prompt with nothing set:\n%s\n---\n%s", own, unset)
	}
	check("the command", "hard", "--disposition", "hard")
	check("the command, for one reviewer", "easy", "--disposition", "easy", "--reviewer", "hat-two")
	if _, out, _ := call(t, testutil.Home(t), "vet", "doc", "--disposition", "hard", "--workspace", ws, "--config", testutil.Config(t)); !strings.Contains(out, "reviewer hat-two (manuscript, *standard, hard)") {
		t.Errorf("vet does not say how the reader reads:\n%s", out)
	}
}

// The settings do not reach a gate, also not a workspace's own one; its file and the command do. Nor
// do they reach a built-in reader, which sets its own; they are for the readers a person makes.
func TestAGateKeepsItsDisposition(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	write(t, filepath.Join(ws, "work.smit.json"), `{"formats": {"pdf": {}, "png": {}}, "reviewerDispositionDefault": "easy"}`)
	const gate = "smit-reviewer-gate-skeptic"
	is := func(name, want string, extra ...string) {
		t.Helper()
		_, r := vetReport(t, ws, append(extra, "--reviewer", name)...)
		if len(r.Reviewers) == 1 && want == "fair" && r.Reviewers[0].DispositionFrom != "reviewer" {
			t.Errorf("%s: the disposition of a gate comes from %q", name, r.Reviewers[0].DispositionFrom)
		}
		if len(r.Reviewers) != 1 || r.Reviewers[0].Disposition != want {
			t.Errorf("%s %v: %v, want %s", name, extra, r.Reviewers, want)
		}
	}
	for _, g := range []string{gate, "smit-reviewer-gate-layout", "smit-reviewer-gate-combined"} {
		is(g, "fair")
	}
	is("smit-reviewer-skeptic", "hard")
	is("smit-reviewer-layout-checker", "hard")
	is("hat-two", "easy")
	is(gate, "easy", "--disposition", "easy")
	own := `{"type": "reviewer", "description": "d", "extends": "` + gate + `"`
	write(t, filepath.Join(ws, "roles", gate+".json"), own+`}`)
	is(gate, "fair")
	write(t, filepath.Join(ws, "roles", gate+".json"), own+`, "disposition": "easy"}`)
	is(gate, "easy")
}

// A composite reads in its own disposition, never in a member's.
func TestACompositeHasItsOwnDisposition(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	write(t, filepath.Join(ws, "roles", "hat-two.json"), hat("hat-two", `, "disposition": "roast"`))
	if _, r := vetReport(t, ws); r.Reviewers[0].Disposition != "fair" || strings.Contains(r.Reviewers[0].Prompt, "## Disposition") {
		t.Errorf("a member's disposition reached the composite: %q", r.Reviewers[0].Disposition)
	}
	write(t, filepath.Join(ws, "roles", "nest.json"), `{"type": "reviewer", "description": "The nest", "disposition": "hard",
  "members": [{"reviewer": "team", "weight": 1}, {"reviewer": "hat-three", "weight": 1}]}`)
	if _, r := vetReport(t, ws); r.Reviewers[0].Disposition != "hard" || strings.Count(r.Reviewers[0].Prompt, "## Disposition: hard") != 1 {
		t.Errorf("the composite's own disposition is not used: %q", r.Reviewers[0].Disposition)
	}
}

// A word that is no disposition is an error wherever it is written, and the message names the four.
func TestABadDispositionIsAnError(t *testing.T) {
	testutil.RequireTools(t)
	const four = "easy, fair, hard or roast"
	for file, body := range map[string]string{
		"work.smit.json":                        `{"formats": {"pdf": {}}, "reviewerDispositionDefault": "harsh"}`,
		"documents/doc/doc.smit.json":           `{"current":"v1", "reviewerDispositionDefault": ""}`,
		"documents/doc/v1/manuscript.smit.json": `{"title":"Doc","reviewers":["nest"],"reviewerDispositionDefault":"Hard"}`,
		"roles/hat-two.json":                    hat("hat-two", `, "disposition": "yolo"`),
	} {
		ws := compositeWorkspace(t)
		write(t, filepath.Join(ws, filepath.FromSlash(file)), body)
		code, r := vetReport(t, ws)
		if code != 1 || len(r.Errors) == 0 || r.Errors[0].Rule != "bad-option" || !strings.Contains(r.Errors[0].Message, four) {
			t.Errorf("%s: exit %d, %v", file, code, r.Errors)
		}
	}
	ws := compositeWorkspace(t)
	for _, c := range [][2]string{{"doc", "harsh"}, {"", "hard"}} {
		args := []string{"vet"}
		if c[0] != "" {
			args = append(args, c[0])
		}
		code, _, errOut := call(t, testutil.Home(t), append(args, "--disposition", c[1], "--workspace", ws, "--config", testutil.Config(t))...)
		if want := map[bool]string{true: four, false: "needs a doc"}[c[0] != ""]; code != 2 || !strings.Contains(errOut, want) {
			t.Errorf("%v: exit %d, %s", c, code, errOut)
		}
	}
}

// An empty list of reviewers says why, so nobody takes it for a review that found nothing.
func TestAnEmptyListOfReviewersSaysWhy(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	doc := filepath.Join(ws, "documents", "doc", "v1")
	if _, r := vetReport(t, ws); len(r.Reviewers) == 0 || r.NoReviewers != "" {
		t.Errorf("a doc with reviewers says %q", r.NoReviewers)
	}
	write(t, filepath.Join(doc, "manuscript.smit.json"), `{"title":"Doc"}`)
	if _, r := vetReport(t, ws); len(r.Reviewers) != 0 || !strings.Contains(r.NoReviewers, "names none") {
		t.Errorf("no reviewers named: %q", r.NoReviewers)
	}
	if _, out, _ := call(t, testutil.Home(t), "vet", "doc", "--workspace", ws, "--config", testutil.Config(t)); !strings.Contains(out, "no reviewers: ") {
		t.Errorf("the text output does not say it:\n%s", out)
	}
	write(t, filepath.Join(doc, "manuscript.typ"), "= T\n\n#include \"sections/gone.typ\"\n")
	if _, r := vetReport(t, ws); !strings.Contains(r.NoReviewers, "error to fix first") {
		t.Errorf("a doc that cannot be read: %q", r.NoReviewers)
	}
}
