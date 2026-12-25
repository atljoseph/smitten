package smitten

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"smitten/internal/manual"
)

// Every command sits under exactly one help heading, and --help shows the headings in order.
func TestEveryCommandSitsUnderOneHeading(t *testing.T) {
	seen := map[string]int{}
	for _, h := range helpGroups {
		for _, n := range h.Names {
			seen[n]++
		}
	}
	for k := range commands {
		top, _, _ := strings.Cut(k, " ")
		if seen[top] != 1 {
			t.Errorf("command %q sits under %d headings, want 1", k, seen[top])
		}
	}
	for n := range groups {
		if seen[n] != 1 {
			t.Errorf("group %q sits under %d headings, want 1", n, seen[n])
		}
	}
	for n, c := range seen {
		if _, ok := commands[n]; !ok {
			if _, ok := groups[n]; !ok {
				t.Errorf("heading lists %q, which is no command (%d)", n, c)
			}
		}
	}
	e := newEnv(t)
	code, out, _ := e.run("--help")
	last := -1
	for _, h := range helpGroups {
		i := strings.Index(out, "\n"+h.Title+": "+h.Text+"\n")
		if code != 0 || i <= last {
			t.Errorf("--help lacks %q in order:\n%s", h.Title, out)
		}
		last = i
	}
	if !strings.HasSuffix(out, "Run smitten man for the full manual, or smitten <thing> man for one part.\n") {
		t.Errorf("--help ends: %q", out[max(0, len(out)-120):])
	}
}

// The old names are gone; a bare group prints its usage and exits 2; an unknown verb exits 2.
func TestOldNamesAreGoneAndGroupsNeedAVerb(t *testing.T) {
	e := newEnv(t)
	for _, old := range []string{"list", "new-doc", "new-workspace", "list-reviewers", "new-theme", "docs-list"} {
		if code, _, se := e.run(old); code != 2 || !strings.Contains(se, `unknown command "`+old+`"`) {
			t.Errorf("%s: exit %d, want 2 and unknown command: %s", old, code, se)
		}
	}
	if code, _, se := e.run("docs", "--out", "x"); code != 2 || !strings.Contains(se, "usage: smitten docs <") {
		t.Errorf("docs --out is the old generator: exit %d, want 2: %s", code, se)
	}
	for n := range groups {
		code, out, se := e.run(n)
		if code != 2 || out != "" || !strings.Contains(se, "usage: smitten "+n+" <") {
			t.Errorf("bare %s: exit %d %q %q", n, code, out, se)
		}
		if code, _, se := e.run(n, "nope"); code != 2 || !strings.Contains(se, `unknown verb "nope"`) {
			t.Errorf("%s nope: exit %d %q", n, code, se)
		}
	}
}

// <thing> man is the generated page's text, and smitten man <thing> prints the same.
func TestManIsThePageText(t *testing.T) {
	e := newEnv(t)
	out := t.TempDir()
	if code, _, se := e.run("gendocs", "--out", out); code != 0 {
		t.Fatal(se)
	}
	for topic, page := range map[string]string{"roles": "roles.md", "themes": "themes.md"} {
		b, _ := os.ReadFile(filepath.Join(out, page))
		code, so, se := e.run(topic, "man")
		if code != 0 || len(so) < 500 || !strings.Contains(string(b), strings.TrimRight(so, "\n")) {
			t.Errorf("%s man (exit %d) is not in %s:\n%s%s", topic, code, page, so, se)
		}
	}
}

// manText reads a topic the way it can be read. A topic that is a command has `<topic> man`; a topic
// that has a man and is no command (settings, whose command is config) is read with
// `smitten man show <topic>`.
func manText(e *env, topic string) (int, string, string) {
	if _, ok := commands[topic+" man"]; ok {
		return e.run(append(strings.Fields(topic), "man")...)
	}
	return e.run(append([]string{"man", "show"}, strings.Fields(topic)...)...)
}

// smitten man <topic> equals <topic> man for every topic, the whole manual holds every topic, and
// the topics that are commands are the commands that have a man verb.
func TestTopLevelMan(t *testing.T) {
	e := newEnv(t)
	var withMan []string
	for k := range commands {
		if topic, ok := strings.CutSuffix(k, " man"); ok {
			withMan = append(withMan, topic)
		}
	}
	slices.Sort(withMan)
	got := topics()
	var commandTopics []string
	for _, tp := range got {
		if _, ok := commands[tp+" man"]; ok {
			commandTopics = append(commandTopics, tp)
		}
	}
	sorted := slices.Clone(commandTopics)
	slices.Sort(sorted)
	if !slices.Equal(sorted, withMan) {
		t.Fatalf("topics that are commands %v, commands with a man verb %v", sorted, withMan)
	}
	for _, want := range []string{"docs", "roles", "themes", "workspaces"} {
		if !slices.Contains(got, want) {
			t.Errorf("topic %s is missing", want)
		}
	}
	_, whole, _ := e.run("man")
	if !strings.Contains(whole, "# smitten manual") || !strings.Contains(whole, "Library") {
		t.Errorf("the manual has no overview:\n%.300s", whole)
	}
	last := -1
	for _, topic := range got {
		code, one, se := manText(e, topic)
		code2, viaMan, se2 := e.run(append([]string{"man", "show"}, strings.Fields(topic)...)...)
		if code != 0 || code2 != 0 || one != viaMan {
			t.Errorf("man show %s differs from %s man (%d %d %s %s)", topic, topic, code, code2, se, se2)
		}
		i := strings.Index(whole, strings.TrimRight(one, "\n"))
		if i <= last {
			t.Errorf("the manual does not hold %s in order", topic)
		}
		last = i
	}
	_, two, _ := e.run("man", "show", "roles", "themes")
	_, comma, _ := e.run("man", "show", "roles,themes,")
	_, r, _ := e.run("roles", "man")
	_, thm, _ := e.run("themes", "man")
	if two != comma || two != strings.TrimRight(r, "\n")+"\n\n---\n\n"+thm {
		t.Errorf("man with two topics:\n%s", two)
	}
	code, out, se := e.run("man", "show", "roles", "nope", "themez")
	if code != 2 || out != "" || !strings.Contains(se, "nope, themez") || !strings.Contains(se, strings.Join(got, ", ")) {
		t.Errorf("unknown topics: %d %q %q", code, out, se)
	}
	// themes fonts is a topic of two words, found with spaces, a comma or quotes.
	_, f, _ := e.run("themes", "fonts", "man")
	_, c, _ := e.run("themes", "colors", "man")
	_, th, _ := e.run("themes", "man")
	_, mixed, _ := e.run("man", "show", "themes", "fonts,themes colors", "themes")
	if want := strings.TrimRight(f, "\n") + "\n\n---\n\n" + strings.TrimRight(c, "\n") + "\n\n---\n\n" + th; mixed != want {
		t.Errorf("man show of two-word topics:\n%s", mixed)
	}
	for _, old := range [][]string{{"man", "reviewers"}, {"man", "themes", "fonts"}} {
		if code, out, se := e.run(old...); code != 2 || out != "" || !strings.Contains(se, "use smitten man show <topic>") {
			t.Errorf("%v: %d %q %q", old, code, out, se)
		}
	}
	if code, _, se := e.run("man", "show"); code != 2 || !strings.Contains(se, "name a topic") {
		t.Errorf("man show with no topic: %d %q", code, se)
	}
	if !strings.Contains(manual.Distinction, "roles list") {
		t.Error("the distinction paragraph names the old commands")
	}
}

// man list names every topic with one line and closes with the way to read one; --json is an array.
func TestManpageList(t *testing.T) {
	e := newEnv(t)
	code, out, se := e.run("man", "list")
	if code != 0 || se != "" {
		t.Fatalf("man list: %d %q", code, se)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	topicsNow := topics()
	if len(lines) != len(topicsNow)+3 || lines[len(lines)-1] != "Run smitten man show <topic> for one in full." || lines[len(lines)-2] != "" {
		t.Fatalf("man list has %d lines for %d topics:\n%s", len(lines), len(topicsNow), out)
	}
	for i, tp := range topicsNow {
		if l := lines[i+1]; !strings.HasPrefix(l, tp+" ") || strings.TrimSpace(strings.TrimPrefix(l, tp)) == "" { // the first line is the headings
			t.Errorf("line %d is %q, want topic %q and a summary", i+1, l, tp)
		}
	}
	for _, want := range []string{"install", "image", "qr", "themes fonts", "themes colors", "themes headers", "themes footers"} {
		if !slices.Contains(topicsNow, want) {
			t.Errorf("%s is not a topic", want)
		}
	}
	code, js, _ := e.run("man", "list", "--json")
	var rows []struct{ Topic, Summary string }
	if err := json.Unmarshal([]byte(js), &rows); err != nil || code != 0 || len(rows) != len(topicsNow) || rows[0].Topic != topicsNow[0] || rows[0].Summary == "" {
		t.Errorf("man list --json: %d %v %.200s", code, err, js)
	}
}

// The word manpage was renamed man: the old command and the old verb exit 2 and say to use man.
func TestOldManpageWordSaysUseMan(t *testing.T) {
	e := newEnv(t)
	for _, args := range [][]string{{"manpage"}, {"manpage", "list"}, {"roles", "manpage"}, {"themes", "fonts", "manpage"}} {
		if code, out, se := e.run(args...); code != 2 || out != "" || !strings.Contains(se, "use man") {
			t.Errorf("%v: %d %q %q", args, code, out, se)
		}
	}
	if code, _, _ := e.run("man", "list"); code != 0 {
		t.Errorf("man list: %d", code)
	}
}

// The words topic and the README hold one list.
func TestWordsAreInTheReadme(t *testing.T) {
	b, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), manual.WordList()) {
		t.Errorf("README.md does not hold the list of manual.Words; it should read:\n%s", manual.WordList())
	}
}
