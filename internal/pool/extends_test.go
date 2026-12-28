package pool

import (
	"strings"
	"testing"

	"smitten/internal/rules"
	"smitten/starters"
)

func builtIn(t *testing.T, name string) *Reviewer {
	t.Helper()
	b, ok := starters.Get(starters.Roles, name)
	if !ok {
		t.Fatal(name)
	}
	r, _ := ParseReviewer(b, name, name)
	return r
}

func TestExtendsAddsListsAndReplacesTheRest(t *testing.T) {
	base := builtIn(t, "smit-reviewer-skimmer")
	r, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skimmer", "who": "Mine", "check": ["Own check"], "alwaysMust": ["Own must"]}`), "roles/r.json", "r")
	if len(fs) != 0 {
		t.Fatalf("findings %v", fs)
	}
	if r.Who != "Mine" || r.CaresAbout != base.CaresAbout || r.OutOfScope != base.OutOfScope {
		t.Errorf("who %q, cares %q, out %q", r.Who, r.CaresAbout, r.OutOfScope)
	}
	if n := len(base.Check); len(r.Check) != n+1 || r.Check[0] != base.Check[0] || r.Check[n] != "Own check" {
		t.Errorf("check: %q", r.Check)
	}
	if n := len(base.AlwaysMust); len(r.AlwaysMust) != n+1 || r.AlwaysMust[n] != "Own must" {
		t.Errorf("alwaysMust: %q", r.AlwaysMust)
	}
	if !r.Export || r.Format != "png" || r.Weight != WeightLight {
		t.Errorf("reads and weight are the built-in's when left out: %v %q %q", r.Export, r.Format, r.Weight)
	}
	if again := builtIn(t, "smit-reviewer-skimmer"); len(again.Check) != len(base.Check) {
		t.Error("the built-in itself changed")
	}
}

func TestExtendsOwnReadsAndWeightReplace(t *testing.T) {
	r, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skimmer", "weight": "heavy", "reads": "manuscript"}`), "roles/r.json", "r")
	if len(fs) != 0 || r.Export || r.Weight != WeightHeavy {
		t.Errorf("%+v %v", r, fs)
	}
}

// replace makes the file's own list stand alone; the lists it does not name still add up.
func TestReplaceTakesThePlaceOfAList(t *testing.T) {
	base := builtIn(t, "smit-reviewer-skimmer")
	r, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skimmer", "replace": ["check"], "check": ["Own check"], "alwaysMust": ["Own must"]}`), "roles/r.json", "r")
	if len(fs) != 0 || len(r.Check) != 1 || r.Check[0] != "Own check" || len(r.AlwaysMust) != len(base.AlwaysMust)+1 {
		t.Errorf("%q %q %v", r.Check, r.AlwaysMust, fs)
	}
}

// A role that extends a built-in which itself extends one gets the checks of both.
func TestExtendsFillsInTheWholeWayDown(t *testing.T) {
	r, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skeptic", "check": ["Own check"]}`), "roles/r.json", "r")
	gate, full := builtIn(t, "smit-reviewer-gate-skeptic"), builtIn(t, "smit-reviewer-skeptic")
	if len(fs) != 0 || len(full.Check) <= len(gate.Check) || len(r.Check) != len(full.Check)+1 || r.Check[0] != gate.Check[0] {
		t.Errorf("%q %v", r.Check, fs)
	}
}

func TestReplaceRefusals(t *testing.T) {
	for extra, want := range map[string]string{
		`"extends": "smit-reviewer-skimmer", "replace": ["who"]`:                                                "takes check, alwaysMust and references",
		`"extends": "smit-reviewer-skimmer", "replace": ["check"]`:                                              "does not set",
		`"who": "w", "caresAbout": "c", "outOfScope": "o", "check": [], "alwaysMust": [], "replace": ["check"]`: "needs extends",
	} {
		_, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", `+extra+`}`), "roles/r.json", "r")
		if len(fs) != 1 || !strings.Contains(fs[0].Message, want) {
			t.Errorf("%s: %v; want %q", extra, fs, want)
		}
	}
}

func TestExtendsRefusals(t *testing.T) {
	for extra, want := range map[string]string{
		`"extends": "nobody"`:                      "not a built-in reviewer",
		`"extends": "smit-iterator-plain-spoken"`:  "not a reviewer",
		`"extends": "smit-reviewer-gate-combined"`: "composite",
		`"extends": "smit-reviewer-what-if", "members": [{"reviewer": "smit-reviewer-what-if", "weight": 1}]`: "not both",
	} {
		_, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", `+extra+`}`), "roles/r.json", "r")
		if len(fs) != 1 || fs[0].Rule != rules.BadOption || fs[0].File != "roles/r.json" || !strings.Contains(fs[0].Message, want) {
			t.Errorf("%s: %v; want %q", extra, fs, want)
		}
	}
}
