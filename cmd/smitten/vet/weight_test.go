package vet

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// Each place a weight can be set, the closest winning, and who set it: the reviewer's own file, the manuscript, the
// doc, the workspace, the user's own settings, then standard. The text output puts a star before a default.
func TestTheClosestWeightWins(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	put := func(rel, body string) { write(t, filepath.Join(ws, filepath.FromSlash(rel)), body) }
	put("documents/doc/v1/manuscript.smit.json", `{"title":"Doc","reviewers":["hat-two"]}`)
	user := filepath.Join(t.TempDir(), "user.smit.json")
	write(t, user, `{}`)
	check := func(want, from, text string) {
		t.Helper()
		_, r := vetReport(t, ws, "--config", user)
		if len(r.Reviewers) != 1 || r.Reviewers[0].Weight != want || r.Reviewers[0].WeightFrom != from {
			t.Errorf("readers %+v, want weight %q from %q", r.Reviewers, want, from)
		}
		_, out, _ := call(t, testutil.Home(t), "vet", "doc", "--workspace", ws, "--config", user)
		if !strings.Contains(out, "reviewer hat-two (manuscript, "+text+", *fair)\n* is a default") {
			t.Errorf("vet does not say %q:\n%s", text, out)
		}
	}
	check("standard", "default", "*standard")
	write(t, user, `{"reviewerWeightDefault": "light"}`)
	check("light", "user", "*light from user")
	put("work.smit.json", `{"formats": {"pdf": {}}, "reviewerWeightDefault": "heavy"}`)
	check("heavy", "workspace", "*heavy from workspace")
	put("documents/doc/doc.smit.json", `{"current":"v1", "reviewerWeightDefault": "light"}`)
	check("light", "doc", "*light from doc")
	put("documents/doc/v1/manuscript.smit.json", `{"title":"Doc","reviewers":["hat-two"],"reviewerWeightDefault":"standard"}`)
	check("standard", "manuscript", "*standard from manuscript")
	put("roles/hat-two.json", hat("hat-two", `, "weight": "heavy"`))
	check("heavy", "reviewer", "heavy")
}

// The setting reaches a reader of the person's own that sets no weight, and no built-in, since each sets its own, nor a gate. A file that extends a
// built-in has the built-in's weight.
func TestTheWeightSettingLeavesASetWeightAlone(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	write(t, filepath.Join(ws, "work.smit.json"), `{"formats": {"pdf": {}, "png": {}}, "reviewerWeightDefault": "heavy"}`)
	write(t, filepath.Join(ws, "roles", "mine.json"), `{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skimmer"}`)
	for name, want := range map[string]string{"hat-two": "heavy from workspace", "smit-reviewer-what-if": "standard from reviewer", "smit-reviewer-skimmer": "light from reviewer",
		"mine": "light from reviewer", "smit-reviewer-gate-skeptic": "light from reviewer"} {
		_, r := vetReport(t, ws, "--reviewer", name)
		if len(r.Reviewers) != 1 || r.Reviewers[0].Weight+" from "+r.Reviewers[0].WeightFrom != want {
			t.Errorf("%s: %+v, want %s", name, r.Reviewers, want)
		}
	}
	write(t, filepath.Join(ws, "roles", "smit-reviewer-gate-skeptic.json"), hat("a gate of my own", ""))
	if _, r := vetReport(t, ws, "--reviewer", "smit-reviewer-gate-skeptic"); len(r.Reviewers) != 1 || r.Reviewers[0].Weight != "standard" || r.Reviewers[0].WeightFrom != "default" {
		t.Errorf("the setting reached a gate: %+v", r.Reviewers)
	}
}

// A word that is no weight is an error, and the message names the three.
func TestABadWeightSettingIsAnError(t *testing.T) {
	testutil.RequireTools(t)
	ws := compositeWorkspace(t)
	write(t, filepath.Join(ws, "work.smit.json"), `{"formats": {"pdf": {}}, "reviewerWeightDefault": "opus"}`)
	if code, r := vetReport(t, ws); code != 1 || len(r.Errors) == 0 || r.Errors[0].Rule != "bad-option" || !strings.Contains(r.Errors[0].Message, "light, standard or heavy") {
		t.Errorf("exit %d, %v", code, r.Errors)
	}
}
