package pool

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/rules"
)

const roleFields = `"type": "reviewer", "who": "w", "caresAbout": "c", "check": [], "outOfScope": "o", "alwaysMust": []`

func leafJSON(desc string) string {
	return `{"description": "` + desc + `", ` + roleFields + `}`
}

func compositeJSON(members string) string {
	return `{"type": "reviewer", "description": "a composite", "members": ` + members + `}`
}

// lookupOf serves reviewers from a map of file bytes; a name not in it is not found.
func lookupOf(t *testing.T, files map[string]string) Lookup {
	t.Helper()
	return func(name string) (*Reviewer, bool) {
		b, ok := files[name]
		if !ok {
			return nil, false
		}
		r, _ := ParseReviewer([]byte(b), "roles/"+name+".json", name)
		return r, true
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestCompositeParsesWithoutRoleFields(t *testing.T) {
	r, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", "weight": "heavy", "reads": "export",
		"members": [{"reviewer": "a", "weight": 2}, {"reviewer": "b", "weight": 1}]}`), "roles/c.json", "c")
	if len(fs) != 0 || r == nil || !r.Composite() {
		t.Fatalf("findings %v, reviewer %+v", fs, r)
	}
	if len(r.Members) != 2 || r.Members[0].Reviewer != "a" || r.Members[0].Weight != 2 || r.Weight != WeightHeavy || !r.Export {
		t.Errorf("composite read wrong: %+v", r)
	}
}

func TestNonCompositeStillNeedsItsRoleFields(t *testing.T) {
	_, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d"}`), "roles/x.json", "x")
	if len(fs) != 5 {
		t.Errorf("want 5 missing keys, got %v", fs)
	}
}

func TestCompositeRoleFieldHandling(t *testing.T) {
	for _, key := range []string{"caresAbout", "check", "outOfScope", "alwaysMust"} {
		val := `"x"`
		if key == "check" || key == "alwaysMust" {
			val = `[]`
		}
		src := `{"type": "reviewer", "description": "d", "` + key + `": ` + val + `, "members": [{"reviewer": "a", "weight": 1}]}`
		_, fs := ParseReviewer([]byte(src), "roles/c.json", "c")
		if len(fs) != 1 || fs[0].Rule != rules.BadOption || fs[0].File != "roles/c.json" || !strings.Contains(fs[0].Message, `"`+key+`"`) {
			t.Errorf("%s: findings %v", key, fs)
		}
	}
	// who is the composite's own personality: it parses clean and stays on the reviewer.
	r, fs := ParseReviewer([]byte(`{"type": "reviewer", "description": "d", "who": "A cast", "members": [{"reviewer": "a", "weight": 1}]}`), "roles/c.json", "c")
	if len(fs) != 0 || r == nil || r.Who != "A cast" {
		t.Errorf("who on a composite: findings %v, reviewer %+v", fs, r)
	}
}

func TestCompositeBadMembers(t *testing.T) {
	for name, members := range map[string]string{
		"empty list":      `[]`,
		"missing weight":  `[{"reviewer": "a"}]`,
		"zero weight":     `[{"reviewer": "a", "weight": 0}]`,
		"negative weight": `[{"reviewer": "a", "weight": -1}]`,
		"text weight":     `[{"reviewer": "a", "weight": "heavy"}]`,
		"missing name":    `[{"weight": 1}]`,
		"not a list":      `{"reviewer": "a", "weight": 1}`,
	} {
		_, fs := ParseReviewer([]byte(compositeJSON(members)), "roles/c.json", "c")
		if len(fs) != 1 || fs[0].Rule != rules.BadOption || fs[0].File != "roles/c.json" || !strings.Contains(fs[0].Message, "members") {
			t.Errorf("%s: findings %v", name, fs)
		}
	}
}

func TestExpandSharesAreWeightOverSum(t *testing.T) {
	get := lookupOf(t, map[string]string{
		"c": compositeJSON(`[{"reviewer": "a", "weight": 2}, {"reviewer": "b", "weight": 1}]`),
		"a": leafJSON("A"), "b": leafJSON("B"),
	})
	n, fs := Expand("c", get)
	if len(fs) != 0 || n == nil || len(n.Members) != 2 {
		t.Fatalf("findings %v, tree %+v", fs, n)
	}
	if !near(n.Members[0].Share, 2.0/3) || !near(n.Members[1].Share, 1.0/3) || !near(n.Members[0].Effective, 2.0/3) {
		t.Errorf("shares %v %v", n.Members[0].Share, n.Members[1].Share)
	}
}

func TestExpandNestedEffectiveIsTheProduct(t *testing.T) {
	get := lookupOf(t, map[string]string{
		"outer": compositeJSON(`[{"reviewer": "inner", "weight": 1}, {"reviewer": "c", "weight": 3}]`),
		"inner": compositeJSON(`[{"reviewer": "a", "weight": 2}, {"reviewer": "b", "weight": 2}]`),
		"a":     leafJSON("A"), "b": leafJSON("B"), "c": leafJSON("C"),
	})
	n, fs := Expand("outer", get)
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	in := n.Members[0]
	if !near(in.Share, 0.25) || !near(in.Members[0].Share, 0.5) || !near(in.Members[0].Effective, 0.125) {
		t.Errorf("inner share %v, a share %v effective %v", in.Share, in.Members[0].Share, in.Members[0].Effective)
	}
	if got := n.Leaves(); len(got) != 3 || got[0].Reviewer != "a" || !near(got[2].Effective, 0.75) {
		t.Errorf("leaves %+v", got)
	}
}

func TestExpandUnknownMember(t *testing.T) {
	get := lookupOf(t, map[string]string{"c": compositeJSON(`[{"reviewer": "a", "weight": 1}, {"reviewer": "ghost", "weight": 1}]`), "a": leafJSON("A")})
	_, fs := Expand("c", get)
	if len(fs) != 1 || fs[0].Rule != rules.UnknownReviewer || !strings.Contains(fs[0].Message, `"ghost"`) {
		t.Errorf("findings %v", fs)
	}
}

func TestExpandCycleNamesTheLoopOnce(t *testing.T) {
	files := map[string]string{
		"a": compositeJSON(`[{"reviewer": "b", "weight": 1}]`),
		"b": compositeJSON(`[{"reviewer": "a", "weight": 1}]`),
		"c": compositeJSON(`[{"reviewer": "a", "weight": 1}]`),
		"s": compositeJSON(`[{"reviewer": "s", "weight": 1}]`),
	}
	get := lookupOf(t, files)
	if _, fs := Expand("a", get); len(fs) != 1 || fs[0].Rule != rules.ReviewerCycle || !strings.Contains(fs[0].Message, "a -> b -> a") {
		t.Errorf("a: %v", fs)
	}
	if _, fs := Expand("b", get); len(fs) != 0 {
		t.Errorf("b is in the loop a owns, so it says nothing: %v", fs)
	}
	if _, fs := Expand("c", get); len(fs) != 0 {
		t.Errorf("c is outside the loop: %v", fs)
	}
	if _, fs := Expand("s", get); len(fs) != 1 || !strings.Contains(fs[0].Message, "s -> s") {
		t.Errorf("s: %v", fs)
	}
}

// export's CheckUsed follows a composite a manuscript or a standard names into its members: a good
// one (a built-in member, a nested composite) is clean, a missing member or a loop is reported.
func TestCheckUsedFollowsComposites(t *testing.T) {
	ws := t.TempDir()
	put := func(name, body string) {
		p := filepath.Join(ws, "roles", name+".json")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("mine", leafJSON("mine"))
	put("inner", compositeJSON(`[{"reviewer": "smith-fact-checker", "weight": 1}, {"reviewer": "mine", "weight": 1}]`))
	put("outer", compositeJSON(`[{"reviewer": "inner", "weight": 1}]`))
	put("lost", compositeJSON(`[{"reviewer": "ghost", "weight": 1}]`))
	put("loop-a", compositeJSON(`[{"reviewer": "loop-b", "weight": 1}]`))
	put("loop-b", compositeJSON(`[{"reviewer": "loop-a", "weight": 1}]`))
	label := func(p string) string { return filepath.Base(p) }
	if fs := CheckUsed(ws, "", label, []string{"outer"}); len(fs) != 0 {
		t.Errorf("a good nested composite: %v", fs)
	}
	if fs := CheckUsed(ws, "", label, []string{"lost"}); len(fs) != 1 || fs[0].Rule != rules.UnknownReviewer || fs[0].File != "lost.json" {
		t.Errorf("a missing member: %v", fs)
	}
	if fs := CheckUsed(ws, "", label, []string{"loop-a"}); len(fs) != 1 || fs[0].Rule != rules.ReviewerCycle {
		t.Errorf("a loop: %v", fs)
	}
}

// Two branches that reach the same leaf are not a cycle; the leaf is one hat with the shares added.
func TestExpandDiamondIsNotACycleAndMergesTheLeaf(t *testing.T) {
	get := lookupOf(t, map[string]string{
		"top": compositeJSON(`[{"reviewer": "l", "weight": 1}, {"reviewer": "r", "weight": 1}]`),
		"l":   compositeJSON(`[{"reviewer": "x", "weight": 1}]`),
		"r":   compositeJSON(`[{"reviewer": "x", "weight": 1}]`),
		"x":   leafJSON("X"),
	})
	n, fs := Expand("top", get)
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	got := n.Leaves()
	if len(got) != 1 || !near(got[0].Effective, 1) {
		t.Errorf("leaves %+v", got)
	}
}
