package pool

import (
	"testing"

	"smitten/starters"
)

// extends keeps the built-in's disposition unless the file sets its own, and a file that sets none says so,
// so the settings can.
func TestDispositionOfAReviewerFile(t *testing.T) {
	if r, fs := loadWeight(t, ""); len(fs) != 0 || r.Disposition != "" {
		t.Errorf("unset: %q %v", r.Disposition, fs)
	}
	if r, fs := loadWeight(t, `, "disposition": "fair"`); len(fs) != 0 || r.Disposition != "fair" {
		t.Errorf("fair: %q %v", r.Disposition, fs)
	}
	r, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skeptic", "disposition": "easy"}`), "r.json", "r")
	if len(fs) != 0 || r.Disposition != "easy" {
		t.Errorf("extends: %v %v", r, fs)
	}
	if f := Fill("r", func(string) (*Reviewer, bool) { return r, true }); f == nil || f.Disposition != "easy" {
		t.Errorf("roles show does not say it: %+v", f)
	}
}

// Every built-in reviewer sets its own disposition, so no setting changes it by surprise. A new one needs a row here.
func TestTheDispositionOfEachBuiltIn(t *testing.T) {
	want := map[string]string{
		"smit-reviewer-gate-skeptic": "fair", "smit-reviewer-gate-layout": "fair", "smit-reviewer-gate-combined": "fair",
		"smit-reviewer-first-timer": "fair", "smit-reviewer-skimmer": "fair", "smit-reviewer-strunk-and-white": "fair",
		"smit-reviewer-fact-checker": "hard", "smit-reviewer-layout-checker": "hard", "smit-reviewer-hungry-reader": "hard",
		"smit-reviewer-skeptic": "hard", "smit-reviewer-what-if": "hard", "smit-reviewer-safe-to-send": "hard",
		"smit-reviewer-fry-goat": "roast",
	}
	for _, n := range starters.Names(starters.Roles) {
		data, _ := starters.Get(starters.Roles, n)
		if !isReviewer(data) {
			continue
		}
		if r, _ := ParseReviewer(data, n, n); r == nil || r.Disposition == "" || r.Disposition != want[n] {
			t.Errorf("%s: want the disposition %q: %+v", n, want[n], r)
		}
		delete(want, n)
	}
	if len(want) != 0 {
		t.Errorf("not built in: %v", want)
	}
}
