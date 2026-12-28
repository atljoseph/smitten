package manual

import (
	"os"
	"sort"
	"strings"
	"testing"

	"smitten/starters"
)

// The two tables name every built-in role once, and nothing else.
func TestTablesNameEveryBuiltInRole(t *testing.T) {
	want := append([]string(nil), starters.Names(starters.Roles)...)
	var got []string
	for _, r := range OtherBuiltIns {
		got = append(got, r.Name)
	}
	for _, r := range BuiltInReviewers {
		got = append(got, r.Name)
	}
	sort.Strings(want)
	sort.Strings(got)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("the tables and starters/roles differ:\n%v\n%v", got, want)
	}
	for _, line := range strings.Split(builtInReviewers(), "\n") {
		if strings.HasPrefix(line, "| `") && strings.Contains(line, "|  |") {
			t.Errorf("an empty cell: %s", line)
		}
	}
}

// The review skill runs the default set the table shows.
func TestReviewSkillNamesTheDefaultSet(t *testing.T) {
	b, err := os.ReadFile("../../skills/review.md")
	if err != nil {
		t.Fatal(err)
	}
	if want := "`" + strings.Join(DefaultReviewers(), "`, `") + "`"; !strings.Contains(string(b), want) {
		t.Errorf("skills/review.md does not name the default set as %s", want)
	}
}

// Every reader the starting list names is built in, by its full name.
func TestReviewersForAreBuiltIn(t *testing.T) {
	for _, d := range ReviewersFor {
		for _, n := range d.Names {
			if _, ok := starters.Get(starters.Roles, n); !ok {
				t.Errorf("%s: %q is not a built-in role", d.Doc, n)
			}
		}
	}
}
