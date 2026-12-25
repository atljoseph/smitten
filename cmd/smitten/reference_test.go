package smitten

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	gendocs "smitten/cmd/smitten/gendocs"
	"smitten/internal/assemble"
	"smitten/internal/cli"
	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/internal/snippets"
	"smitten/internal/testutil"
)

// kinds maps each detail group to its page and the number of entries in the table behind it.
type kind struct {
	name, page string
	cmd        []string // the command the verbs hang on
	count      int
}

func kinds() []kind {
	return []kind{
		{"settings", "settings.md", []string{"config"}, len(settings.KeyDocs)},
		{"rules", "rules.md", []string{"vet", "rules"}, len(rules.All())},
		{"syntax", "authoring.md", []string{"syntax"}, len(assemble.LibFuncs) + 2 + len(snippets.All)},
	}
}

// run runs the verb of a kind: config list, vet rules show, syntax list.
func (k kind) run(e *env, verb string, args ...string) (int, string, string) {
	return e.run(append(append(append([]string{}, k.cmd...), verb), args...)...)
}

func listNames(t *testing.T, out string) []string {
	t.Helper()
	var names []string
	rows, _, _ := strings.Cut(out, "\n\n")                                     // the hint
	for _, l := range strings.Split(strings.TrimRight(rows, "\n"), "\n")[1:] { // the first is the headings
		n, _, _ := strings.Cut(l, "  ")
		names = append(names, n)
	}
	return names
}

// syntax list goes down by branch and type instead: TestSyntaxListGoesDownByBranchAndType.
func TestReferenceListHasOneLinePerEntry(t *testing.T) {
	e := newEnv(t)
	for _, k := range kinds() {
		if k.name == "syntax" {
			continue
		}
		code, out, se := k.run(e, "list")
		names := listNames(t, out)
		if code != 0 || len(names) != k.count {
			t.Fatalf("%s list: code %d, %d lines, want %d: %s%s", k.name, code, len(names), k.count, out, se)
		}
		rows, _, _ := strings.Cut(out, "\n\n")
		for _, l := range strings.Split(rows, "\n") {
			if !strings.Contains(l, "  ") || strings.Contains(strings.TrimSpace(l), "\n") || len(l) > 400 {
				t.Errorf("%s list: not one short line: %q", k.name, l)
			}
		}
		code, out, _ = k.run(e, "list", "--json")
		var js []struct{ Name, Summary string }
		if err := json.Unmarshal([]byte(out), &js); err != nil || code != 0 || len(js) != k.count || js[0].Name != names[0] || js[0].Summary == "" {
			t.Errorf("%s list --json: %v %d %s", k.name, err, code, out)
		}
	}
}

// show prints the section of the page it is read from: the same table builds both.
func TestReferenceShowIsThePageSection(t *testing.T) {
	e := newEnv(t)
	pages, err := gendocs.Pages(cli.IO{Env: testutil.Env(t, e.home)})
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range kinds() {
		_, out, _ := k.run(e, "list", "--json")
		var rows []struct{ Name string }
		if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != k.count {
			t.Fatalf("%s list --json: %v, %d entries, want %d", k.name, err, len(rows), k.count)
		}
		var names []string
		for _, r := range rows {
			names = append(names, r.Name)
		}
		for _, n := range names {
			code, sec, se := k.run(e, "show", n)
			if code != 0 || !strings.HasPrefix(sec, "## ") || !strings.Contains(pages[k.page]+"\n", "\n"+sec+"\n") {
				t.Errorf("%s show %s: code %d, not a section of %s:\n%s%s", k.name, n, code, k.page, sec, se)
			}
		}
		code, two, _ := k.run(e, "show", names[0], names[1])
		_, a, _ := k.run(e, "show", names[0])
		_, b, _ := k.run(e, "show", names[1])
		_, c3, _ := k.run(e, "show", names[0]+","+names[1])
		if code != 0 || two != a+"\n"+b || c3 != two {
			t.Errorf("%s show two names: %q vs %q %q", k.name, two, a, b)
		}
		code, out, se := k.run(e, "show", names[0], "no-such-name")
		if code != 2 || out != "" || !strings.Contains(se, "unknown "+k.name+" entry no-such-name") || !strings.Contains(se, names[0]) {
			t.Errorf("%s show unknown: %d %q %q", k.name, code, out, se)
		}
		if code, out, _ := k.run(e, "show"); code != 2 || out != "" {
			t.Errorf("%s show with no name: %d %q", k.name, code, out)
		}
	}
}

func TestReferenceCommandsAreManpageTopicsInHelp(t *testing.T) {
	e := newEnv(t)
	_, all, _ := e.run("man")
	for _, k := range kinds() {
		top := k.cmd[0]
		if !slices.Contains(helpGroups[0].Names, top) && !slices.Contains(helpGroups[1].Names, top) {
			t.Errorf("%s is not under Library or Workbench", top)
		}
		code, out, _ := e.run(top, "man")
		cmd := strings.Join(k.cmd, " ")
		if code != 0 || !strings.Contains(out, "smitten "+cmd+" list") || !strings.Contains(out, "smitten "+cmd+" show") || !strings.Contains(all, strings.TrimRight(out, "\n")) {
			t.Errorf("%s man: %d %q", top, code, out)
		}
		if !slices.Contains(topics(), top) {
			t.Errorf("%s is not a man topic", top)
		}
	}
	_, help, _ := e.run("--help")
	for _, want := range []string{
		"  vet           ", "(rules list, rules show, man)\n",
		"(formats list, man)\n", "(list, show, man)\n",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("--help lacks %q", want)
		}
	}
	for _, top := range []string{"vet", "export", "config", "syntax"} {
		for _, l := range strings.Split(help, "\n") {
			if strings.HasPrefix(l, "  "+top+" ") && !strings.HasSuffix(l, "man)") {
				t.Errorf("help line of %s does not end with its verbs: %q", top, l)
			}
		}
	}
}

func TestOldReferenceGroupsAreGone(t *testing.T) {
	e := newEnv(t)
	for _, old := range []string{"settings", "rules", "functions", "layout", "typst"} {
		if code, _, se := e.run(old, "list"); code != 2 || !strings.Contains(se, "unknown command \""+old+"\"") {
			t.Errorf("%s list: %d %q", old, code, se)
		}
	}
}

func TestBareVerbsPrintUsage(t *testing.T) {
	e := newEnv(t)
	for args, want := range map[string]string{
		"syntax":    "usage: smitten syntax <list|show|find|try|gallery|templates|man>",
		"vet rules": "smitten vet rules list",
	} {
		code, out, se := e.run(strings.Fields(args)...)
		if code != 2 || out != "" || !strings.Contains(se, want) {
			t.Errorf("%s: %d %q %q", args, code, out, se)
		}
	}
}

// config, vet and export keep taking a doc and a version.
func TestDocCommandsKeepWorkingBesideTheVerbs(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	for _, a := range [][]string{{"workspaces", "new", ws, "--name", "mine"}, {"docs", "new", "first", "--as", "v1", "--workspace", ws}} {
		if code, _, se := e.run(append(a, "--config", e.config)...); code != 0 {
			t.Fatalf("%v: %d %s", a, code, se)
		}
	}
	for _, a := range [][]string{
		{"config", "--workspace", ws},
		{"config", "first", "--workspace", ws},
		{"config", "first", "v1", "--workspace", ws},
		{"config", "first", "--json", "--workspace", ws},
		{"vet", "first", "--workspace", ws},
	} {
		code, _, se := e.run(append(a, "--config", e.config)...)
		if code != 0 {
			t.Errorf("%v: %d %s", a, code, se)
		}
	}
}

func TestReservedDocNames(t *testing.T) {
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	if code, _, se := e.run("workspaces", "new", ws, "--name", "mine", "--config", e.config); code != 0 {
		t.Fatal(se)
	}
	for _, n := range []string{"list", "show", "man", "rules", "formats"} {
		code, _, se := e.run("docs", "new", n, "--as", "v1", "--workspace", ws, "--config", e.config)
		if code != 2 || !strings.Contains(se, "reserved") {
			t.Errorf("docs new %s: %d %q", n, code, se)
		}
	}
	if _, err := os.Stat(filepath.Join(ws, "documents", "rules")); err == nil {
		t.Error("a reserved name made a folder")
	}
}
