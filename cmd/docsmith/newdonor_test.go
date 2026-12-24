package docsmith

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// donorWorkspace is a temp workspace with a workspace reviewer (ws-reader), a reviewer the doc's
// manuscript names (doc-reader), and a manuscript that also names the built-in
// smith-role-reviewer-fact-checker.
func donorWorkspace(t *testing.T, e *env) string {
	t.Helper()
	ws := themeWorkspace(t, e, "donors", "smith-default")
	put(t, filepath.Join(ws, "roles", "ws-reader.json"), reviewerJSON)
	put(t, filepath.Join(ws, "roles", "doc-reader.json"), reviewerJSON)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"),
		`{"title": "G", "theme": "smith-default", "reviewers": ["doc-reader", "smith-role-reviewer-fact-checker"]}`)
	return ws
}

func TestNewWithoutNameShowsTheUsage(t *testing.T) {
	e := newEnv(t)
	ws := donorWorkspace(t, e)
	for _, kind := range []string{"roles", "themes"} {
		code, out, se := e.run(kind, "new", "--from", "smith-default", "--workspace", ws, "--config", e.config)
		cmd := kind + " new"
		if code != 2 || out != "" || !strings.Contains(se, "--name") || !strings.Contains(se, commands[cmd].Usage) {
			t.Errorf("%s without --name: %d %q %q", cmd, code, out, se)
		}
	}
	if code, _, se := e.run("roles", "new", "x", "--from", "smith-role-reviewer-fact-checker", "--workspace", ws, "--config", e.config); code != 2 || !strings.Contains(se, "--name") {
		t.Errorf("a positional name must be refused with the usage: %d %q", code, se)
	}
}

func TestNewWithoutFromListsTheDonorsAndWritesNothing(t *testing.T) {
	e := newEnv(t)
	ws := donorWorkspace(t, e)
	before := tree(t, ws)
	code, out, se := e.run("roles", "new", "--name", "x", "--workspace", ws, "--config", e.config)
	if code != 2 || out != "" {
		t.Fatalf("exit %d, stdout %q", code, out)
	}
	for _, want := range []string{
		"ws-reader  workspace  donors",
		"doc-reader  manuscript  guide/v1",
		"smith-role-reviewer-fact-checker  manuscript  guide/v1", // the nearest tier wins, listed once
		"smith-role-proofreader-update  built-in  built-in",      // the built-in proofreaders are donors too
	} {
		if !strings.Contains(se, want) {
			t.Errorf("the list lacks %q:\n%s", want, se)
		}
	}
	if n := strings.Count(se, "smith-role-reviewer-fact-checker"); n != 1 {
		t.Errorf("smith-role-reviewer-fact-checker listed %d times:\n%s", n, se)
	}
	if strings.Contains(se, "smith-role-reviewer-fact-checker  built-in") {
		t.Errorf("a shadowed built-in must not be listed:\n%s", se)
	}
	_, _, se3 := e.run("themes", "new", "--name", "x", "--workspace", ws, "--config", e.config)
	if !strings.Contains(se3, "smith-default  manuscript  guide/v1") || !strings.Contains(se3, "smith-card  built-in  built-in") {
		t.Errorf("theme donors:\n%s", se3)
	}
	if after := tree(t, ws); after != before {
		t.Errorf("the stop wrote files:\nbefore %s\nafter  %s", before, after)
	}
}

func TestNewWithoutFromAsJSONIsOneDocument(t *testing.T) {
	e := newEnv(t)
	ws := donorWorkspace(t, e)
	code, out, se := e.run("roles", "new", "--name", "x", "--json", "--workspace", ws, "--config", e.config)
	if code != 2 || se != "" {
		t.Fatalf("exit %d, stderr %q", code, se)
	}
	var got struct {
		Error  string
		Donors []struct{ Name, Type, Source string }
	}
	decodeInto(t, out, &got)
	if got.Error == "" || len(got.Donors) == 0 {
		t.Fatalf("%s", out)
	}
	found := false
	for _, d := range got.Donors {
		found = found || (d.Name == "ws-reader" && d.Type == "workspace" && d.Source == "donors")
	}
	if !found {
		t.Errorf("ws-reader not listed as a workspace donor: %s", out)
	}
	var raw map[string]any
	_ = json.Unmarshal([]byte(out), &raw)
	if len(raw) != 2 {
		t.Errorf("keys: %v", raw)
	}
}

func TestNewFromTheNearestTierWins(t *testing.T) {
	e := newEnv(t)
	ws := donorWorkspace(t, e)
	// a workspace file with a built-in's name shadows it: the copy is the workspace file
	put(t, filepath.Join(ws, "roles", "smith-role-reviewer-fact-checker.json"), strings.Replace(reviewerJSON, "DESC", "MINE", 1))
	code, _, se := e.run("roles", "new", "--name", "copy", "--from", "smith-role-reviewer-fact-checker", "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatal(se)
	}
	if got := readFile(t, ws, "roles", "copy.json"); !strings.Contains(got, "MINE") {
		t.Errorf("the built-in was copied over the workspace file: %s", got)
	}
	_, _, se = e.run("roles", "new", "--name", "x", "--workspace", ws, "--config", e.config)
	if strings.Count(se, "smith-role-reviewer-fact-checker") != 1 {
		t.Errorf("a name in two tiers is listed once:\n%s", se)
	}
}

func TestNewFromWorkspaceStillWorks(t *testing.T) {
	e := newEnv(t)
	src, dst := twoWorkspaces(t, e)
	put(t, filepath.Join(src, "roles", "parent.json"), reviewerJSON)
	code, out, se := e.run("roles", "new", "--name", "kid", "--from", "parent", "--from-workspace", "src", "--workspace", dst, "--config", e.config)
	if code != 0 || !strings.Contains(out, filepath.Join(dst, "roles", "kid.json")) {
		t.Fatalf("%d %q %s", code, out, se)
	}
}

// tree is every path under dir, for comparing before and after a command that must write nothing.
func tree(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil {
			b.WriteString(p + "\n")
		}
		return nil
	})
	return b.String()
}
