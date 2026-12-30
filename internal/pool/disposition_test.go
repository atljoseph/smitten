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
	r, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skeptic", "disposition": "hard"}`), "r.json", "r")
	if len(fs) != 0 || r.Disposition != "hard" {
		t.Errorf("extends: %v %v", r, fs)
	}
	if f := Fill("r", func(string) (*Reviewer, bool) { return r, true }); f == nil || f.Disposition != "hard" {
		t.Errorf("roles show does not say it: %+v", f)
	}
}

// No built-in reviewer sets one: a setting would not reach it, nor a reviewer that extends it.
func TestNoBuiltInSetsADisposition(t *testing.T) {
	for _, n := range starters.Names(starters.Roles) {
		data, _ := starters.Get(starters.Roles, n)
		if isReviewer(data) {
			if r, _ := ParseReviewer(data, n, n); r == nil || r.Disposition != "" {
				t.Errorf("%s: %+v", n, r)
			}
		}
	}
}
