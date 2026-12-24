package docsmith

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/cli"
	"docsmith/internal/testutil"
	"docsmith/skills"
)

// runAt runs a command with a fake home folder and a different working folder.
func runAt(t *testing.T, home, work string, args ...string) (int, string, string) {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)),
		WorkDir: work, TempDir: t.TempDir(), HomeDir: home, ConfigDir: filepath.Join(home, "cfg")}
	code := Run(args, c)
	return code, so.String(), se.String()
}

func TestSkillsListAndJSON(t *testing.T) {
	e := newEnv(t)
	code, out, se := e.run("skills", "list")
	if code != 0 || !strings.Contains(out, "docsmith-export  ") || !strings.Contains(out, "docsmith-review  ") {
		t.Fatalf("skills list: %d %s%s", code, out, se)
	}
	code, out, _ = e.run("skills", "list", "--json")
	var rows []struct{ Name, Description string }
	if err := json.Unmarshal([]byte(out), &rows); err != nil || code != 0 || len(rows) != len(skills.All()) || len(rows) < 8 {
		t.Fatalf("skills list --json: %d %v %s", code, err, out)
	}
	for _, r := range rows {
		if !strings.HasPrefix(r.Name, "docsmith-") || r.Description == "" {
			t.Errorf("row %+v", r)
		}
	}
}

func TestSkillsShowOneManyCommasAndUnknown(t *testing.T) {
	e := newEnv(t)
	ex, _ := skills.Find("export")
	it, _ := skills.Find("docsmith-iterate")
	_, one, _ := e.run("skills", "show", "export")
	_, same, _ := e.run("skills", "show", "docsmith-export")
	rules := "\n\n---\n\n" + strings.TrimRight(skills.Rules, "\n") + "\n"
	if one != strings.TrimRight(ex.Text, "\n")+rules || one != same {
		t.Errorf("show export:\n%.200s", one)
	}
	want := strings.TrimRight(it.Text, "\n") + "\n\n---\n\n" + strings.TrimRight(ex.Text, "\n") + rules
	for _, args := range [][]string{{"iterate", "export"}, {"iterate,export"}, {"iterate,,export,"}, {"iterate", "docsmith-export"}} {
		if code, out, se := e.run(append([]string{"skills", "show"}, args...)...); code != 0 || out != want {
			t.Errorf("show %v: %d %q %s", args, code, out[:min(len(out), 80)], se)
		}
	}
	if !strings.Contains(one, "**The old file**") {
		t.Error("show export does not end with the shared rules")
	}
	code, out, se := e.run("skills", "show", "export", "nope", "also-nope")
	if code != 2 || out != "" || !strings.Contains(se, "nope, also-nope") || !strings.Contains(se, "docsmith-iterate") {
		t.Errorf("unknown names: %d %q %q", code, out, se)
	}
	if code, _, _ := e.run("skills", "show"); code != 2 {
		t.Errorf("show with no name: exit %d", code)
	}
}

func TestSkillsHasNoInstallVerb(t *testing.T) {
	e := newEnv(t)
	if code, _, se := e.run("skills", "install", "claude"); code != 2 || !strings.Contains(se, `unknown verb "install"`) {
		t.Errorf("skills install: %d %s", code, se)
	}
}
