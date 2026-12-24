package docsmith

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// two workspaces, "src" the donor and "dst" the target, each with the doc guide v1.
func twoWorkspaces(t *testing.T, e *env) (src, dst string) {
	t.Helper()
	return themeWorkspace(t, e, "src", "default"), themeWorkspace(t, e, "dst", "default")
}

func readFile(t *testing.T, p ...string) string {
	t.Helper()
	b, _ := os.ReadFile(filepath.Join(p...))
	return string(b)
}

// --from-workspace W looks in W then the built-ins; the copy goes into the target.
func TestFromWorkspaceCopiesAcrossWorkspaces(t *testing.T) {
	e := newEnv(t)
	src, dst := twoWorkspaces(t, e)
	to := []string{"--workspace", dst, "--config", e.config}
	put(t, filepath.Join(src, "roles", "parent.json"), reviewerJSON)
	put(t, filepath.Join(src, "roles", "p.json"), "p")
	put(t, filepath.Join(src, "themes", "mine", "template.typ"), "t")
	put(t, filepath.Join(src, "work.smith.json"), `{"headers":{"mine":"H"}}`)
	put(t, filepath.Join(src, "documents", "guide", "v1", "manuscript.smith.json"), `{"title":"G","colors":{"named":{"x":"#1757ac"}}}`)
	run := func(a ...string) (int, string, string) {
		return e.run(append(append(a, "--from-workspace", "src"), to...)...)
	}
	for _, c := range []struct {
		args       []string
		file, want string
	}{
		{[]string{"roles", "new", "--name", "kid", "--from", "parent"}, "roles/kid.json", reviewerJSON},
		{[]string{"roles", "new", "--name", "pp", "--from", "p"}, "roles/pp.json", "p"},
		{[]string{"themes", "new", "--name", "tt", "--from", "mine"}, "themes/tt/template.typ", "t"},
	} {
		if code, out, errOut := run(c.args...); code != 0 || !strings.Contains(out, dst) {
			t.Fatalf("%v: %d %q %s", c.args, code, out, errOut)
		}
		if got := readFile(t, dst, c.file); got != c.want {
			t.Errorf("%v: %s is %q, want %q", c.args, c.file, got, c.want)
		}
	}
	if code, out, errOut := run("themes", "headers", "new", "ll", "--from", "mine"); code != 0 || !strings.Contains(out, "headers.ll") {
		t.Fatalf("headers new: %d %q %s", code, out, errOut)
	}
	if got := readFile(t, dst, "work.smith.json"); !strings.Contains(got, `"ll": "H"`) {
		t.Errorf("header not written to the target: %s", got)
	}
	// a built-in is still found when W does not have the name
	if code, _, errOut := run("roles", "new", "--name", "blank2", "--from", "smith-role-reviewer-fact-checker"); code != 0 {
		t.Errorf("built-in through --from-workspace: %d %s", code, errOut)
	}
	// a doc version, from the doc of the same name in W and as <doc>/<version>
	put(t, filepath.Join(src, "documents", "other", "doc.smith.json"), `{"current":"v2"}`)
	put(t, filepath.Join(src, "documents", "other", "v2", "manuscript.smith.json"), `{"title":"Other"}`)
	put(t, filepath.Join(src, "documents", "other", "v2", "manuscript.typ"), "= Other\n")
	if code, _, errOut := run("docs", "new", "copied", "--as", "v1", "--from", "other/v2"); code != 0 {
		t.Fatalf("docs new: %d %s", code, errOut)
	}
	if got := readFile(t, dst, "documents", "copied", "v1", "manuscript.typ"); got != "= Other\n" {
		t.Errorf("the copied version: %q", got)
	}
	if code, _, errOut := run("docs", "new", "other", "--as", "v9", "--from", "v2"); code != 0 {
		t.Fatalf("docs new, same name: %d %s", code, errOut)
	}
	if got := readFile(t, dst, "documents", "other", "v9", "manuscript.typ"); got != "= Other\n" {
		t.Errorf("a version of the same-named doc: %q", got)
	}
	// colors, from the doc's colors.named in W
	if code, out, errOut := run("themes", "colors", "new", "--from", "guide"); code != 0 || !strings.Contains(out, "colors.named.x #1757ac") {
		t.Fatalf("colors: %d %q %s", code, out, errOut)
	}
	if got := readFile(t, dst, "work.smith.json"); !strings.Contains(got, `"x": "#1757ac"`) {
		t.Errorf("work.smith.json of the target: %s", got)
	}
	if strings.Contains(readFile(t, src, "work.smith.json"), "#1757ac") {
		t.Error("the donor workspace was written")
	}
}

func TestFromWorkspaceNamesW(t *testing.T) {
	e := newEnv(t)
	_, dst := twoWorkspaces(t, e)
	to := []string{"--workspace", dst, "--config", e.config}
	for _, args := range [][]string{
		{"roles", "new", "--name", "x", "--from", "nope"},
		{"themes", "new", "--name", "x", "--from", "nope"},
		{"themes", "headers", "new", "x", "--from", "nope"}, {"docs", "new", "x", "--as", "v1", "--from", "nodoc/v1"},
		{"docs", "new", "x", "--as", "v1", "--from", "nover"}, {"themes", "colors", "new", "--from", "nodoc"},
	} {
		code, out, errOut := e.run(append(append(args, "--from-workspace", "src"), to...)...)
		if code != 2 || out != "" || !strings.Contains(errOut, `"src"`) {
			t.Errorf("%v: %d %q %q", args, code, out, errOut)
		}
	}
	if code, _, errOut := e.run(append([]string{"themes", "headers", "new", "x", "--from", "smith-navigation", "--from-workspace", "nowhere"}, to...)...); code != 2 || !strings.Contains(errOut, "--from-workspace") {
		t.Errorf("a workspace that is not one: %d %q", code, errOut)
	}
	for _, args := range [][]string{{"roles", "new", "--name", "x"}, {"themes", "headers", "new", "x"}, {"themes", "new", "--name", "x"}, {"docs", "new", "x", "--as", "v1"}} {
		if code, _, errOut := e.run(append(append(args, "--from-workspace", "src"), to...)...); code != 2 || !strings.Contains(errOut, "give --from") {
			t.Errorf("%v without --from: %d %q", args, code, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, "roles", "x.json")); err == nil {
		t.Error("a refused command wrote a file")
	}
}

// the folder of the target itself is accepted and changes nothing; with no flag --from reads the
// workspace first and the built-ins after it.
func TestFromWorkspaceSameFolderAndDefaultOrder(t *testing.T) {
	e := newEnv(t)
	_, dst := twoWorkspaces(t, e)
	to := []string{"--workspace", dst, "--config", e.config}
	put(t, filepath.Join(dst, "roles", "smith-role-reviewer-fact-checker.json"), reviewerJSON) // shadows the built-in
	put(t, filepath.Join(dst, "work.smith.json"), `{"headers":{"smith-navigation":"MINE"}}`)
	put(t, filepath.Join(dst, "themes", "default", "template.typ"), "mine")
	for _, c := range []struct {
		args       []string
		file, want string
	}{
		{[]string{"roles", "new", "--name", "r1", "--from", "smith-role-reviewer-fact-checker"}, "roles/r1.json", reviewerJSON},

		{[]string{"themes", "new", "--name", "t1", "--from", "default"}, "themes/t1/template.typ", "mine"},
	} {
		for _, same := range []bool{false, true} {
			args := append([]string{}, c.args...)
			args[3] += map[bool]string{false: "", true: "x"}[same]
			if same {
				args = append(args, "--from-workspace", dst)
			}
			if code, _, errOut := e.run(append(args, to...)...); code != 0 {
				t.Fatalf("%v: %d %s", args, code, errOut)
			}
			if got := readFile(t, dst, strings.Replace(c.file, "1", "1"+map[bool]string{false: "", true: "x"}[same], 1)); got != c.want {
				t.Errorf("%v: %q, want %q", args, got, c.want)
			}
		}
	}
	for _, same := range []bool{false, true} {
		args := []string{"themes", "headers", "new", "l1", "--from", "smith-navigation"}
		if same {
			args = []string{"themes", "headers", "new", "l2", "--from", "smith-navigation", "--from-workspace", dst}
		}
		if code, _, errOut := e.run(append(args, to...)...); code != 0 {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	if got := readFile(t, dst, "work.smith.json"); !strings.Contains(got, `"l1": "MINE"`) || !strings.Contains(got, `"l2": "MINE"`) || strings.Count(got, `: "MINE"`) != 3 {
		t.Errorf("a header of the workspace replaces the built-in of its name when copied: %s", got)
	}
	// docs: --from <version> of this doc is a new draft, with or without the same folder named
	if code, _, errOut := e.run(append([]string{"docs", "new", "guide", "--as", "v2", "--from", "v1", "--from-workspace", dst}, to...)...); code != 0 {
		t.Fatalf("docs new, same folder: %d %s", code, errOut)
	}
	if got := readFile(t, dst, "documents", "guide", "v2", "manuscript.typ"); got != "= G\n\nHello.\n" {
		t.Errorf("draft: %q", got)
	}
	// the same folder spelled another way (a link to it) is still the same folder
	link := filepath.Join(e.work, "link-to-dst")
	if err := os.Symlink(dst, link); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := e.run(append([]string{"docs", "new", "guide", "--as", "v3", "--from", "v1", "--from-workspace", link}, to...)...); code != 0 {
		t.Fatalf("docs new, linked same folder: %d %s", code, errOut)
	}
	// colors and docs with a slash read this workspace when no flag is given
	if code, out, errOut := e.run(append([]string{"docs", "new", "twin", "--as", "v1", "--from", "guide/v1"}, to...)...); code != 0 {
		t.Fatalf("docs new cross: %d %q %s", code, out, errOut)
	}
}
