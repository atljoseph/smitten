package smitten

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/manual"
)

func TestHelpPointsToStartHere(t *testing.T) {
	e := newEnv(t)
	_, help, _ := e.run("--help")
	lines := strings.Split(help, "\n")
	if len(lines) < 3 || lines[0] != "usage: smitten <command> [arguments]" || lines[2] != "Not sure where to start? Run smitten start-here." {
		t.Errorf("the help does not point to start-here near the top:\n%s", strings.Join(lines[:min(5, len(lines))], "\n"))
	}
}

// start-here branches on the workspace. With one it is the session starting point: the
// common tasks, then the tree. With none there is nothing to map yet, so it prints the first-run guide —
// the same text install deps closes with — instead, and a person who never runs install deps
// still meets the steps.
func TestStartHereWithAWorkspacePrintsTheTree(t *testing.T) {
	e := newEnv(t)
	ws := filepath.Join(e.work, "ws")
	if code, _, errOut := e.run("workspaces", "new", ws, "--config", e.config); code != 0 {
		t.Fatalf("workspaces new: %d %s", code, errOut)
	}
	// --workspace names it, and with no --workspace the user config's default names it; from
	// inside the workspace the walk up finds it with neither flag.
	cases := []struct {
		name string
		dir  string
		args []string
	}{
		{"--workspace", e.work, []string{"start-here", "--workspace", ws, "--config", e.config}},
		{"the user config's default", e.work, []string{"start-here", "--config", e.config}},
		{"walked up from inside", filepath.Join(ws, "documents"), []string{"start-here"}},
	}
	for _, tc := range cases {
		code, out, errOut := e.runIn(tc.dir, tc.args...)
		if code != 0 {
			t.Errorf("%s: start-here: %d\n%s%s", tc.name, code, out, errOut)
			continue
		}
		if !strings.Contains(out, "smitten               every command takes --help") {
			t.Errorf("%s: start-here does not print the tree:\n%s", tc.name, out)
		}
		if !strings.Contains(out, "j --json · w --workspace · a --all-workspaces · d --doc") {
			t.Errorf("%s: start-here does not print the legend:\n%s", tc.name, out)
		}
		if !strings.Contains(out, `smitten open --file "path/to/my file.pdf"`) {
			t.Errorf("%s: start-here does not say to quote paths:\n%s", tc.name, out)
		}
		if strings.Contains(out, "First run and set-up") {
			t.Errorf("%s: start-here carries the setup guide with a workspace", tc.name)
		}
	}
}

// With no workspace at all — nothing up the tree, no --workspace and no --config that resolves
// — start-here is the first run, so the guide replaces the tree.
func TestStartHereWithNoWorkspacePrintsTheGuide(t *testing.T) {
	e := newEnv(t)
	code, out, errOut := e.run("start-here")
	if code != 0 {
		t.Fatalf("start-here: %d\n%s%s", code, out, errOut)
	}
	if !strings.Contains(out, "for an AI agent") || !strings.Contains(out, "smitten workspaces new \"my documents\"\n") {
		t.Errorf("a person without an agent gets no command to start with:\n%.400s", out)
	}
	if !strings.Contains(out, manual.FirstRun()) {
		t.Errorf("start-here with no workspace does not print the setup guide:\n%s", out)
	}
	if strings.Contains(out, "├── Library") {
		t.Error("start-here with no workspace prints the tree instead of the guide")
	}
}

// Every command of the task table is one smitten takes, and every skill it names exists.
func TestStartHereTasksNameRealCommands(t *testing.T) {
	e := newEnv(t)
	ws := filepath.Join(e.work, "ws")
	if code, _, errOut := e.run("workspaces", "new", ws, "--config", e.config); code != 0 {
		t.Fatalf("workspaces new: %d %s", code, errOut)
	}
	_, out, _ := e.run("start-here", "--workspace", ws, "--config", e.config)
	for _, task := range manual.TaskList {
		if !strings.Contains(out, task.Command) {
			t.Errorf("start-here does not print %q", task.Command)
		}
		words := strings.Fields(task.Command)[1:]
		if words[0] == "skills" || words[len(words)-1] == "man" {
			if code, _, errOut := e.run(words...); code != 0 {
				t.Errorf("%s: %d %s", task.Command, code, errOut)
			}
			continue
		}
		var name, flags []string
		for _, w := range words {
			switch {
			case strings.HasPrefix(w, "--"):
				flags = append(flags, w)
			case len(flags) == 0 && !strings.HasPrefix(w, "<"):
				name = append(name, w)
			}
		}
		code, help, errOut := e.run(append(name, "--help")...)
		if code != 0 || !strings.Contains(help, "usage: smitten "+strings.Join(name, " ")) {
			t.Errorf("%s: %d %s\n%s", task.Command, code, errOut, help)
		}
		for _, f := range flags {
			if !strings.Contains(help, f) {
				t.Errorf("%s: the help has no %s", task.Command, f)
			}
		}
	}
}

func TestSkillsListHasEightSkills(t *testing.T) {
	e := newEnv(t)
	code, out, _ := e.run("skills", "list")
	if code != 0 || len(strings.Split(strings.TrimRight(out, "\n"), "\n")) != 8+3 || strings.Count(out, "\nsmitten-") != 8 { // the headings, the hint and the line before it
		t.Errorf("skills list: %d\n%s", code, out)
	}
}
