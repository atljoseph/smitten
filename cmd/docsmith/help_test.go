package docsmith

import (
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"docsmith/internal/cli"
)

// walk calls f for every command of the tree that a person can see.
func walk(cmd *cobra.Command, f func(*cobra.Command)) {
	f(cmd)
	for _, ch := range cmd.Commands() {
		if !ch.Hidden && ch.Name() != "help" {
			walk(ch, f)
		}
	}
}

// Every command, group and verb takes --help and -h: exit 0, its summary and its usage line.
func TestEveryCommandTakesHelp(t *testing.T) {
	e := newEnv(t)
	root := newRoot(cli.IO{Stdout: io.Discard, Stderr: io.Discard})
	n := 0
	walk(root, func(cmd *cobra.Command) {
		if cmd == root {
			return
		}
		n++
		path := strings.Fields(strings.TrimPrefix(cmd.CommandPath(), "docsmith "))
		for _, flag := range []string{"--help", "-h"} {
			code, out, se := e.run(append(append([]string{}, path...), flag)...)
			want := "usage: docsmith " + usageOf(cmd)
			if code != 0 || !strings.Contains(out, want) || se != "" {
				t.Errorf("docsmith %s %s: exit %d, want 0 and %q:\n%s%s", strings.Join(path, " "), flag, code, want, out, se)
			}
			if cmd.Short != "" && !strings.Contains(out, cmd.Short) {
				t.Errorf("docsmith %s %s does not print the summary", strings.Join(path, " "), flag)
			}
		}
	})
	if n < 60 {
		t.Errorf("walked only %d commands; the tree is not what it should be", n)
	}
	for _, a := range []string{"--help", "-h", "help"} {
		if code, out, _ := e.run(a); code != 0 || !strings.Contains(out, "Every command takes --help.") || !strings.Contains(out, "completion") {
			t.Errorf("docsmith %s: exit %d\n%s", a, code, out)
		}
	}
	if code, out, _ := e.run("help", "vet"); code != 0 || !strings.Contains(out, "usage: docsmith vet ") {
		t.Errorf("docsmith help vet: %d %s", code, out)
	}
	_, out, _ := e.run("--help")
	if strings.Contains(out, "\n  help ") {
		t.Error("the help command is listed")
	}
}

// Cobra takes only the double-dash form of a long flag, and a flag no command has is exit 2.
func TestFlagsAreDoubleDashAndUnknownOnesExitTwo(t *testing.T) {
	e := newEnv(t)
	for _, args := range [][]string{{"docs", "list", "-json"}, {"docs", "list", "--nope"}, {"vet", "--nope"}} {
		if code, out, se := e.run(args...); code != 2 || out != "" || se == "" {
			t.Errorf("%v: exit %d %q %q", args, code, out, se)
		}
	}
	if code, out, se := e.run(); code != 2 || out != "" || !strings.Contains(se, "usage: docsmith <command>") {
		t.Errorf("bare docsmith: %d %q %q", code, out, se)
	}
	if code, out, _ := e.run("--version"); code != 0 || !strings.HasPrefix(out, "docsmith ") {
		t.Errorf("--version: %d %q", code, out)
	}
	if code, _, se := e.run("nope"); code != 2 || !strings.Contains(se, `unknown command "nope"`) {
		t.Errorf("nope: %d %q", code, se)
	}
}
