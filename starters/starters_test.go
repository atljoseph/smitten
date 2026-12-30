package starters_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/pool"
	"smitten/internal/proofread"
	"smitten/starters"
)

// Every embedded role passes the checks vet runs on it, for the type it says.
func TestEveryStarterPassesVet(t *testing.T) {
	dir := t.TempDir()
	if len(starters.Names(starters.Roles)) == 0 {
		t.Fatal("a starter folder is empty")
	}
	for _, n := range starters.Names(starters.Roles) {
		b, _ := starters.Get(starters.Roles, n)
		p := filepath.Join(dir, "r-"+n+".json")
		os.WriteFile(p, b, 0o644)
		m, fs := pool.ParseMeta(b, n)
		if len(fs) != 0 {
			t.Errorf("role %s: %v", n, fs)
		}
		switch m.Type {
		case pool.TypeReviewer:
			r, fs := pool.LoadReviewer(p, n, n)
			if len(fs) != 0 {
				t.Errorf("reviewer %s: %v", n, fs)
			}
			if own := string(b); !strings.Contains(own, `"weight": "`) || !strings.Contains(own, `"disposition": "`) {
				t.Errorf("reviewer %s does not set its own weight and disposition", n)
			}
			if r != nil && len(pool.CheckReferences(dir, r, n)) != 0 {
				t.Errorf("reviewer %s sets a reference; starters set none", n)
			}
		case pool.TypeProofreader:
			if _, fs := proofread.Parse(b, n, n); len(fs) != 0 {
				t.Errorf("proofreader %s: %v", n, fs)
			}
		case pool.TypeIterator:
			if _, fs := pool.ParseIterator(b, n, n); len(fs) != 0 {
				t.Errorf("iterator %s: %v", n, fs)
			}
		default:
			t.Errorf("role %s: unknown type %q", n, m.Type)
		}
	}
	if _, ok := starters.Get(starters.Roles, "smit-reviewer-fact-checker"); !ok {
		t.Error("no smit-reviewer-fact-checker")
	}
	if _, ok := starters.Get(starters.Roles, "blank"); ok {
		t.Error("the blank starter is gone")
	}
}
