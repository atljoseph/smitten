package vet

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/rules"
	"smitten/internal/testutil"
)

// hat is a plain test reviewer whose who line names it, so a prompt shows whose hat it holds.
func hat(name, extra string) string {
	return `{"type": "reviewer", "description": "` + name + ` reader", "who": "` + name + `-who", "caresAbout": "c", "check": ["` + name + `-check"], "outOfScope": "o", "alwaysMust": []` + extra + `}`
}

// compositeWorkspace has leaf reviewers hat-one (light, reads an export), hat-two and hat-three,
// the composite team (hat-one 2, hat-two 1; heavy), the composite nest (team 1, hat-three 1),
// and a manuscript that names nest.
func compositeWorkspace(t *testing.T) string {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "work.smit.json"), `{"formats": {"pdf": {}}}`)
	write(t, filepath.Join(ws, "roles", "hat-one.json"), hat("hat-one", `, "weight": "light", "reads": "export"`))
	write(t, filepath.Join(ws, "roles", "hat-two.json"), hat("hat-two", ""))
	write(t, filepath.Join(ws, "roles", "hat-three.json"), hat("hat-three", ""))
	write(t, filepath.Join(ws, "roles", "team.json"), `{"type": "reviewer", "description": "The team", "weight": "heavy",
  "members": [{"reviewer": "hat-one", "weight": 2}, {"reviewer": "hat-two", "weight": 1}]}`)
	write(t, filepath.Join(ws, "roles", "nest.json"), `{"type": "reviewer", "description": "The nest",
  "members": [{"reviewer": "team", "weight": 1}, {"reviewer": "hat-three", "weight": 1}]}`)
	write(t, filepath.Join(ws, "documents", "doc", "doc.smit.json"), `{"current":"v1"}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json"), `{"title":"Doc","reviewers":["nest"]}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.typ"), "= Doc\n\nHello.\n")
	return ws
}

func vetReport(t *testing.T, ws string, extra ...string) (int, Report) {
	t.Helper()
	args := append([]string{"vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t)}, extra...)
	code, out, errOut := call(t, testutil.Home(t), args...)
	if errOut != "" {
		t.Fatalf("stderr: %s", errOut)
	}
	return code, report(t, out)
}

func TestCompositeIsOneReaderWearingEachHatOnce(t *testing.T) {
	testutil.RequireTools(t)
	code, r := vetReport(t, compositeWorkspace(t))
	if code != 0 || !r.OK {
		t.Fatalf("exit %d, errors %v", code, r.Errors)
	}
	by := map[string]ReviewerItem{}
	var names []string
	for _, x := range r.Reviewers {
		by[x.Name] = x
		names = append(names, x.Name)
	}
	if strings.Join(names, " ") != "nest" {
		t.Fatalf("the readers are the composite the manuscript names, not one per member: %v", names)
	}
	nest := by["nest"]
	if !nest.Composite || len(nest.Members) != 2 || nest.Members[0].Reviewer != "team" || len(nest.Members[0].Members) != 2 {
		t.Fatalf("nest tree: %+v", nest.Members)
	}
	if nest.Weight != "standard" || nest.Reads != "manuscript" {
		t.Errorf("the composite's own weight and reads are used, not a hat's: weight %q reads %v", nest.Weight, nest.Reads)
	}
	p := nest.Prompt
	for _, want := range []string{"Hat: hat-one, 33% of your attention", "Hat: hat-two, 17% of your attention", "Hat: hat-three, 50% of your attention",
		"hat-one-who", "hat-two-who", "hat-three-who", "does not change what is a must", "names its hat"} {
		if strings.Count(p, want) != 1 {
			t.Errorf("want %q once in the prompt:\n%s", want, p)
		}
	}
	if strings.Count(p, "{{context}}") != 1 || strings.Count(p, "Title: Doc") != 1 || strings.Contains(p, "{{export") {
		t.Errorf("the manuscript must be read once, as a manuscript:\n%s", p)
	}
	if e := nest.Members[0].Members[0].Effective; e < 0.333 || e > 0.334 {
		t.Errorf("effective of hat-one in nest: %v", e)
	}
}

// A composite may carry its own who: the aggregate is still a personality, not only a tree of hats.
func TestCompositeWhoNamesThePersonality(t *testing.T) {
	testutil.RequireTools(t)
	ws := t.TempDir()
	write(t, filepath.Join(ws, "work.smit.json"), `{"formats": {"pdf": {}}}`)
	write(t, filepath.Join(ws, "roles", "hat-one.json"), hat("hat-one", ""))
	write(t, filepath.Join(ws, "roles", "hat-two.json"), hat("hat-two", ""))
	write(t, filepath.Join(ws, "roles", "cast.json"), `{"type": "reviewer", "description": "The cast", "who": "A cast who has seen a hundred drafts",
  "members": [{"reviewer": "hat-one", "weight": 2}, {"reviewer": "hat-two", "weight": 1}]}`)
	write(t, filepath.Join(ws, "documents", "doc", "doc.smit.json"), `{"current":"v1"}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json"), `{"title":"Doc","reviewers":["cast"]}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.typ"), "= Doc\n\nHello.\n")
	code, r := vetReport(t, ws)
	if code != 0 || !r.OK {
		t.Fatalf("exit %d, errors %v", code, r.Errors)
	}
	p := r.Reviewers[0].Prompt
	for _, want := range []string{"Who you are: A cast who has seen a hundred drafts", "hat-one-who", "hat-two-who",
		"You are one reader wearing several hats"} {
		if strings.Count(p, want) != 1 {
			t.Errorf("want %q once in the prompt:\n%s", want, p)
		}
	}
}

func TestCompositeProblemsAreReported(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	write(t, filepath.Join(ws, "roles", "lost.json"), `{"type": "reviewer", "description": "d", "members": [{"reviewer": "hat-two", "weight": 1}, {"reviewer": "ghost", "weight": 1}]}`)
	write(t, filepath.Join(ws, "roles", "ca.json"), `{"type": "reviewer", "description": "d", "members": [{"reviewer": "cb", "weight": 1}]}`)
	write(t, filepath.Join(ws, "roles", "cb.json"), `{"type": "reviewer", "description": "d", "members": [{"reviewer": "ca", "weight": 1}]}`)
	write(t, filepath.Join(ws, "roles", "both.json"), `{"type": "reviewer", "description": "d", "caresAbout": "x", "members": [{"reviewer": "hat-two", "weight": 1}]}`)
	code, r := vetReport(t, ws)
	if code != 1 || r.OK {
		t.Fatalf("exit %d, ok %v", code, r.OK)
	}
	got := map[string]rules.Finding{}
	for _, f := range r.Errors {
		if _, dup := got[f.Rule]; dup {
			t.Errorf("rule %s reported twice: %v", f.Rule, r.Errors)
		}
		got[f.Rule] = f
	}
	if f := got["unknown-reviewer"]; !strings.HasSuffix(f.File, "/roles/lost.json") || !strings.Contains(f.Message, `"ghost"`) {
		t.Errorf("unknown member: %v", f)
	}
	if f := got["reviewer-cycle"]; !strings.Contains(f.Message, "ca -> cb -> ca") {
		t.Errorf("cycle: %v", f)
	}
	if f := got["bad-option"]; !strings.HasSuffix(f.File, "/roles/both.json") || !strings.Contains(f.Message, `"caresAbout"`) {
		t.Errorf("role field in a composite: %v", f)
	}
	if len(r.Errors) != 3 {
		t.Errorf("want exactly three findings, got %v", r.Errors)
	}
}

// The iterate skill runs a gate after an edit, on any doc: vet gives the prompt of each built-in one
// though the manuscript names none of them, and the gate wears the other two as its hats.
func TestTheBuiltInGateRunsOnADocThatDoesNotNameIt(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	for name, want := range map[string][]string{
		"smit-reviewer-gate-skeptic":  {"{{context}}"},
		"smit-reviewer-gate-layout":   {"{{export:png}}"},
		"smit-reviewer-gate-combined": {"{{export:png}}", "Hat: smit-reviewer-gate-skeptic, 50%", "Hat: smit-reviewer-gate-layout, 50%"},
	} {
		code, r := vetReport(t, ws, "--reviewer", name)
		if code != 0 || len(r.Reviewers) != 1 {
			t.Fatalf("%s: exit %d, %d readers, errors %v", name, code, len(r.Reviewers), r.Errors)
		}
		x := r.Reviewers[0]
		if x.Name != name || x.Weight != "light" || x.Skipped != "" {
			t.Errorf("%s: name %q, weight %q, skipped %q", name, x.Name, x.Weight, x.Skipped)
		}
		for _, w := range want {
			if strings.Count(x.Prompt, w) != 1 {
				t.Errorf("%s: want %q once in the prompt:\n%s", name, w, x.Prompt)
			}
		}
	}
}

// A role file with a gate's name replaces the built-in gate: the workspace's for every doc, a doc's own
// over that one. The combined gate wears it, and the slow reader that extends the built-in gate does not.
func TestAWorkspaceOrADocReplacesAGate(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	const gate = "smit-reviewer-gate-skeptic"
	mine := func(must string) string {
		return `{"type": "reviewer", "description": "d", "extends": "` + gate + `", "alwaysMust": ["` + must + `"]}`
	}
	prompt := func(name string) string {
		code, r := vetReport(t, ws, "--reviewer", name)
		if code != 0 || len(r.Reviewers) != 1 {
			t.Fatalf("%s: exit %d, %d readers, errors %v", name, code, len(r.Reviewers), r.Errors)
		}
		return r.Reviewers[0].Prompt
	}
	const kept = "You are a gate: one quick look"
	for _, step := range []struct{ file, want, not string }{
		{"roles/" + gate + ".json", "FROM THE WORKSPACE", "FROM THE DOC"},
		{"documents/doc/roles/" + gate + ".json", "FROM THE DOC", "FROM THE WORKSPACE"},
	} {
		write(t, filepath.Join(ws, filepath.FromSlash(step.file)), mine(step.want))
		for _, name := range []string{gate, "smit-reviewer-gate-combined"} {
			p := prompt(name)
			if !strings.Contains(p, step.want) || strings.Contains(p, step.not) || !strings.Contains(p, kept) {
				t.Errorf("%s with %s: want %q and %q, not %q, in the prompt:\n%s", name, step.file, step.want, kept, step.not, p)
			}
		}
		if p := prompt("smit-reviewer-skeptic"); strings.Contains(p, step.want) {
			t.Errorf("smit-reviewer-skeptic took the gate of %s", step.file)
		}
	}
}
