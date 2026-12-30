package smitten

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// roles weights prints one line per weight from the pool table, then where weight is set; --json is an array.
func TestReviewersWeights(t *testing.T) {
	e := newEnv(t)
	code, out, se := e.run("roles", "weights")
	want := "WEIGHT    MODEL           WHAT IT IS\n" +
		"light     Claude: Haiku   the smallest model the agent can pick\n" +
		"standard  Claude: Sonnet  the middle one; what a reviewer with no weight gets\n" +
		"heavy     Claude: Opus    the largest model the agent can pick\n\n" +
		"A reviewer sets its weight in the \"weight\" field of its file; left out, it is the reviewerWeightDefault setting, else standard.\n"
	if code != 0 || se != "" || out != want {
		t.Fatalf("roles weights: %d %q\n%s", code, se, out)
	}
	code, js, _ := e.run("roles", "weights", "--json")
	var rows []struct {
		Weight string
		Means  string
		Models map[string]string
	}
	if err := json.Unmarshal([]byte(js), &rows); err != nil || code != 0 || len(rows) != 3 || rows[0].Weight != "light" || rows[2].Models["Claude"] != "Opus" {
		t.Errorf("roles weights --json: %d %v %s", code, err, js)
	}
	if code, _, se := e.run("roles", "weights", "extra"); code != 2 || !strings.Contains(se, "takes only --json") {
		t.Errorf("an argument: %d %q", code, se)
	}
	if tree := commandsTree(t); !strings.Contains(tree, "roles          list{jwad} · show{jw} · new{name! from! w d j} · weights{j}\n") {
		t.Errorf("the tree lacks the weights verb:\n%s", tree)
	}
	_, man, _ := e.run("roles", "man")
	if !strings.Contains(man, "smitten roles weights") {
		t.Error("roles man does not name roles weights")
	}
	skill, err := os.ReadFile("../../skills/review.md")
	if err != nil || !strings.Contains(string(skill), "smitten roles weights") {
		t.Errorf("the review skill does not name roles weights: %v", err)
	}
}
