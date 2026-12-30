package manual

import (
	"cmp"
	"os"
	"sort"
	"strings"
	"testing"

	"smitten/internal/pool"
	"smitten/internal/review"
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

// Every built-in reviewer has a row that says who it is and what it cares about, in the words of its own
// file, and the gates have a table of their own.
func TestEveryReviewerSaysWhoItIs(t *testing.T) {
	page := Roles()
	gates, rest, ok := strings.Cut(whoTheyAre(), "In a review:")
	if !ok || !strings.Contains(page, gates) || !strings.Contains(page, rest) {
		t.Fatal("the roles page does not hold the two tables")
	}
	for _, r := range BuiltInReviewers {
		table := rest
		if strings.Contains(r.Name, "-gate-") {
			table = gates
		}
		var row []string
		for _, line := range strings.Split(table, "\n") {
			if strings.HasPrefix(line, "| `"+r.Name+"` |") {
				row = strings.Split(strings.Trim(line, "| "), " | ")
			}
		}
		if len(row) != 6 {
			t.Errorf("%s: %d cells, want 6: %q", r.Name, len(row), row)
			continue
		}
		data, _ := starters.Get(starters.Roles, r.Name)
		role, _ := pool.ParseReviewer(data, r.Name, r.Name)
		if strings.TrimPrefix(row[2], `\*`) != cmp.Or(role.Weight, "standard") || strings.HasPrefix(row[2], `\*`) != (role.Weight == "") ||
			strings.TrimPrefix(row[3], `\*`) != cmp.Or(role.Disposition, "fair") || strings.HasPrefix(row[3], `\*`) != (role.Disposition == "") || len(row[4]) < 20 {
			t.Errorf("%s: %q", r.Name, row)
		}
		if !role.Composite() && (row[5] != role.CaresAbout || !strings.HasPrefix(role.Who, row[4])) {
			t.Errorf("%s: %q is not what its file says", r.Name, row)
		}
	}
}

// The table of what makes up a reviewer names a field the reviewer file has, in every row.
func TestTheSettingsOfAReviewerAreFields(t *testing.T) {
	fields := map[string]bool{}
	for _, f := range pool.FieldDocs {
		fields[f.Name] = true
	}
	for _, s := range reviewerSettings {
		if !fields[s.Field] {
			t.Errorf("%q is not a field of a reviewer file", s.Field)
		}
	}
	if !strings.Contains(Roles(), madeOf()) {
		t.Error("the roles page does not hold the table")
	}
}

// The roles page says what every disposition does, and leaves no cell empty.
func TestTheDispositionsAreOnThePage(t *testing.T) {
	s := dispositions()
	if !strings.Contains(Roles(), s) {
		t.Fatal("the roles page does not hold the section")
	}
	for _, d := range review.Dispositions {
		if d.Means == "" || !strings.Contains(s, "| `"+d.Name+"` | "+d.Means+" |") {
			t.Errorf("%s is not in the table", d.Name)
		}
	}
	if strings.Contains(s, "| |") || strings.Contains(s, "|  |") {
		t.Errorf("an empty cell:\n%s", s)
	}
}
