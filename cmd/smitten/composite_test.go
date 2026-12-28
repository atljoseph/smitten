package smitten

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// compositeWS has two plain reviewers, crew (hat-a 2, hat-b 1) and nest (crew 1, hat-b 1).
func compositeWS(t *testing.T, e *env) string {
	ws := listWorkspace(t, e, "one")
	put(t, filepath.Join(ws, "roles", "hat-a.json"), strings.Replace(reviewerJSON, "DESC", "Hat A", 1))
	put(t, filepath.Join(ws, "roles", "hat-b.json"), strings.Replace(reviewerJSON, "DESC", "Hat B", 1))
	put(t, filepath.Join(ws, "roles", "crew.json"), `{"type": "reviewer", "description": "The crew", "members": [{"reviewer": "hat-a", "weight": 2}, {"reviewer": "hat-b", "weight": 1}]}`)
	put(t, filepath.Join(ws, "roles", "nest.json"), `{"type": "reviewer", "description": "The nest", "members": [{"reviewer": "crew", "weight": 1}, {"reviewer": "hat-b", "weight": 1}]}`)
	return ws
}

type treeNode struct {
	Reviewer  string
	Weight    float64
	Share     float64
	Effective float64
	Members   []treeNode
}

type shownJSON struct {
	Name  string
	Tiers []struct{ Content map[string]any }
	Tree  []treeNode
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestReviewersShowJSONHasTheTreeWithShares(t *testing.T) {
	e := newEnv(t)
	ws := compositeWS(t, e)
	code, out, se := e.run("roles", "show", "crew", "nest", "--workspace", ws, "--config", e.config, "--json")
	if code != 0 {
		t.Fatalf("%d %s", code, se)
	}
	var got []shownJSON
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var s shownJSON
		if err := json.Unmarshal([]byte(line), &s); err != nil {
			t.Fatal(err, line)
		}
		got = append(got, s)
	}
	crew, nest := got[0], got[1]
	if _, has := crew.Tiers[0].Content["tree"]; has || crew.Tiers[0].Content["members"] == nil {
		t.Errorf("the file is shown as written, the tree is generated beside it: %v", crew.Tiers[0].Content)
	}
	if len(crew.Tree) != 2 || !near(crew.Tree[0].Share, 2.0/3) || !near(crew.Tree[1].Share, 1.0/3) || !near(crew.Tree[0].Effective, 2.0/3) {
		t.Errorf("crew tree: %+v", crew.Tree)
	}
	n := nest.Tree[0] // crew inside nest
	if n.Reviewer != "crew" || !near(n.Share, 0.5) || len(n.Members) != 2 || !near(n.Members[0].Share, 2.0/3) || !near(n.Members[0].Effective, 1.0/3) {
		t.Errorf("nest tree: %+v", nest.Tree)
	}
}

func TestReviewersShowTextPrintsFileThenTreeInPercent(t *testing.T) {
	e := newEnv(t)
	ws := compositeWS(t, e)
	code, out, se := e.run("roles", "show", "nest", "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatalf("%d %s", code, se)
	}
	i, j := strings.Index(out, `"members"`), strings.Index(out, "tree:")
	if i < 0 || j < i {
		t.Fatalf("want the file, then a tree:\n%s", out)
	}
	for _, want := range []string{"crew  weight 1  share 50%  effective 50%", "hat-a  weight 2  share 67%  effective 33%", "hat-b  weight 1  share 33%  effective 17%", "hat-b  weight 1  share 50%  effective 50%"} {
		if !strings.Contains(out[j:], want) {
			t.Errorf("tree lacks %q:\n%s", want, out[j:])
		}
	}
	if _, plain, _ := e.run("roles", "show", "hat-a", "--workspace", ws, "--config", e.config); strings.Contains(plain, "tree:") {
		t.Errorf("a plain reviewer has no tree:\n%s", plain)
	}
}

func TestReviewersListMarksTheComposite(t *testing.T) {
	e := newEnv(t)
	ws := compositeWS(t, e)
	_, out, _ := e.run("roles", "list", "--workspace", ws, "--config", e.config, "--json")
	var l struct {
		Workspaces []struct {
			Items []struct {
				Name      string
				Type      string
				Composite *bool
			}
		}
		BuiltIn []struct {
			Name      string
			Type      string
			Composite *bool
		}
	}
	if err := json.Unmarshal([]byte(out), &l); err != nil {
		t.Fatal(err)
	}
	// a composite reviewer is marked true, another reviewer false; a proofreader has no key at all
	want := map[string]bool{"crew": true, "nest": true, "hat-a": false, "hat-b": false, "parent": false, "smith-fact-checker": false}
	for _, it := range l.Workspaces[0].Items {
		if it.Type == "proofreader" {
			if it.Composite != nil {
				t.Errorf("%s: a proofreader has no composite key, got %v", it.Name, *it.Composite)
			}
			continue
		}
		if it.Composite == nil || *it.Composite != want[it.Name] {
			t.Errorf("%s: composite %v", it.Name, it.Composite)
		}
	}
	for _, it := range l.BuiltIn {
		if it.Type != "reviewer" {
			if it.Composite != nil {
				t.Errorf("built-in %s: only a reviewer has a composite key, got %v", it.Name, *it.Composite)
			}
			continue
		}
		if it.Composite == nil || *it.Composite != (it.Name == "smit-reviewer-gate-combined") { // the gate is the one built-in composite
			t.Errorf("built-in %s: composite %v", it.Name, it.Composite)
		}
	}
	_, text, _ := e.run("roles", "list", "--workspace", ws, "--config", e.config)
	if !strings.Contains(testutil.Cells(text), "crew  reviewer (composite)  roles/  ") || !strings.Contains(testutil.Cells(text), "\nhat-a  reviewer  roles/  ") {
		t.Errorf("only a composite is tagged:\n%s", text)
	}
}

func TestReviewersNewFromACompositeCopiesIt(t *testing.T) {
	e := newEnv(t)
	ws := compositeWS(t, e)
	code, _, se := e.run("roles", "new", "--name", "crew-two", "--from", "crew", "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatalf("%d %s", code, se)
	}
	a, _ := os.ReadFile(filepath.Join(ws, "roles", "crew.json"))
	b, err := os.ReadFile(filepath.Join(ws, "roles", "crew-two.json"))
	if err != nil || string(a) != string(b) {
		t.Errorf("copy differs: %v\n%s\n%s", err, a, b)
	}
}
