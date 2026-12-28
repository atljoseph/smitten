package smitten

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// roles show prints a role with extends filled in, word for word the role vet puts in the prompt, for
// a role by itself and for one that is a member of a composite.
func TestShowFillsInWhatVetGivesTheReader(t *testing.T) {
	e := newEnv(t)
	ws := compositeWS(t, e)
	put(t, filepath.Join(ws, "roles", "mine.json"), `{"type": "reviewer", "description": "d", "extends": "smit-reviewer-what-if", "check": ["Own check"]}`)
	put(t, filepath.Join(ws, "roles", "both.json"), `{"type": "reviewer", "description": "d", "members": [{"reviewer": "mine", "weight": 1}, {"reviewer": "hat-a", "weight": 1}]}`)
	doc := "guide"
	for _, name := range []string{"mine", "both"} {
		code, out, se := e.run("roles", "show", name, "--json", "--workspace", ws, "--config", e.config)
		if code != 0 {
			t.Fatalf("%d %s", code, se)
		}
		var sh struct {
			Tiers []struct {
				Filled struct{ Weight, Reads, Role string }
			}
		}
		if err := json.Unmarshal([]byte(out), &sh); err != nil {
			t.Fatal(err)
		}
		role := strings.TrimRight(sh.Tiers[0].Filled.Role, "\n")
		if !strings.Contains(role, "- An instruction, rule or offer that backfires") || !strings.Contains(role, "- Own check") {
			t.Errorf("%s is not filled in:\n%s", name, role)
		}
		_, out, _ = e.run("vet", doc, "--json", "--reviewer", name, "--workspace", ws, "--config", e.config)
		var v struct{ Reviewers []struct{ Prompt string } }
		if err := json.Unmarshal([]byte(out), &v); err != nil || len(v.Reviewers) != 1 {
			t.Fatalf("%v %s", err, out)
		}
		if !strings.Contains(v.Reviewers[0].Prompt, role) {
			t.Errorf("%s: show and vet differ:\n%s\n---\n%s", name, role, v.Reviewers[0].Prompt)
		}
		_, text, _ := e.run("roles", "show", name, "--workspace", ws, "--config", e.config)
		if !strings.Contains(text, "filled in, as the reader gets it") || !strings.Contains(text, "  - Own check") {
			t.Errorf("text:\n%s", text)
		}
	}
	if _, list, _ := e.run("roles", "list", "--json", "--workspace", ws, "--config", e.config); !strings.Contains(list, `"extends":"smit-reviewer-what-if"`) {
		t.Errorf("roles list does not say what mine extends:\n%s", list)
	}
	if _, list, _ := e.run("roles", "list", "--workspace", ws, "--config", e.config); !strings.Contains(list, "reviewer (extends smit-reviewer-what-if)") {
		t.Errorf("roles list text does not say what mine extends:\n%s", list)
	}
	if _, plain, _ := e.run("roles", "show", "hat-a", "--workspace", ws, "--config", e.config); strings.Contains(plain, "filled in") {
		t.Errorf("a plain role is not printed twice:\n%s", plain)
	}
}
