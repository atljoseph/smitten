package smitten

import (
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"smitten/internal/cli"
)

// The completion command and its shell verbs come from cobra; they must speak in the house voice
// ("Prints ...") like the commands smitten defines itself. Other commands open with other verbs
// (Lists, Writes, ...), so the rule is only tested for the completion family.
func TestCompletionSummariesUseTheHouseVoice(t *testing.T) {
	root := newRoot(cli.IO{Stdout: io.Discard, Stderr: io.Discard})
	var comp *cobra.Command
	for _, c := range root.Commands() {
		if c.Name() == completion {
			comp = c
		}
	}
	if comp == nil {
		t.Fatal("no completion command")
	}
	family := append([]*cobra.Command{comp}, comp.Commands()...)
	if len(family) != 5 {
		t.Errorf("completion family has %d commands, want 5", len(family))
	}
	for _, c := range family {
		if !strings.HasPrefix(c.Short, "Prints ") {
			t.Errorf("%s: Short %q does not start with \"Prints \"", c.CommandPath(), c.Short)
		}
	}
	walk(root, func(c *cobra.Command) {
		if strings.Contains(strings.ToLower(c.Short), "autocompletion") {
			t.Errorf("%s: Short %q mentions autocompletion", c.CommandPath(), c.Short)
		}
	})
}

// Every "<name> man" summary is one grammatical line: no "are, " and no comparison with other kinds.
func TestManSummariesAreGrammatical(t *testing.T) {
	n := 0
	for name, c := range commands {
		if !strings.HasSuffix(name, " man") {
			continue
		}
		n++
		s := c.Summary
		if strings.Contains(s, " are, ") || strings.Contains(s, "differ from the other kinds") {
			t.Errorf("%s: summary reads badly: %q", name, s)
		}
		if w := len(strings.Fields(s)); w >= 25 {
			t.Errorf("%s: summary has %d words, want under 25", name, w)
		}
	}
	if n < 5 {
		t.Errorf("found only %d man commands", n)
	}
}

// maxSummaryWords is the longest a summary may be: one short line. The rest goes in Detail.
const maxSummaryWords = 25

// Every command and group in the cobra tree has a one-line summary; what else there is to say
// lives in its Detail (Long).
func TestSummariesAreOneShortLine(t *testing.T) {
	root := newRoot(cli.IO{Stdout: io.Discard, Stderr: io.Discard})
	var offenders []string
	walk(root, func(c *cobra.Command) {
		if w := len(strings.Fields(c.Short)); w > maxSummaryWords {
			offenders = append(offenders, fmt.Sprintf("%d words: %s", w, c.CommandPath()))
		}
	})
	if len(offenders) > 0 {
		t.Errorf("%d summaries are over %d words:\n%s", len(offenders), maxSummaryWords, strings.Join(offenders, "\n"))
	}
}

// What the long summaries said before they were cut to one line is still there: in the --help of
// the command and in guides/reference/commands.md. The phrases are from the old text.
func TestLongSummariesMovedToDetail(t *testing.T) {
	cases := map[string][]string{
		"preview": {
			"the person presses reload after a save (the page does not refresh itself)",
			"The folder stays in place.",
			"cannot make html and exits 2",
		},
		"docs list": {
			"its date as written (or -)",
			"its export folder (or (not exported))",
			"no match prints a note on stderr",
		},
		"themes headers list": {
			"named once and used by many docs",
			"a template with a built-in's name marked (replaces the built-in)",
			"none of these the built-ins only (the current folder is not read)",
		},
	}
	page, err := os.ReadFile("../../guides/reference/commands.md")
	if err != nil {
		t.Fatal(err)
	}
	e := newEnv(t)
	for name, phrases := range cases {
		code, out, _ := e.run(append(strings.Fields(name), "--help")...)
		if code != 0 {
			t.Fatalf("%s --help: exit %d", name, code)
		}
		section := string(page)
		if _, after, ok := strings.Cut(section, "\n### "+name+"\n"); ok {
			section, _, _ = strings.Cut(after, "\n### ")
		} else {
			t.Fatalf("guides/reference/commands.md has no section for %s", name)
		}
		for _, p := range phrases {
			if !strings.Contains(out, p) {
				t.Errorf("%s --help lost %q", name, p)
			}
			if !strings.Contains(section, p) {
				t.Errorf("guides/reference/commands.md section %s lost %q", name, p)
			}
		}
		if want := commands[name].Detail; want == "" {
			t.Errorf("%s has no Detail", name)
		} else if !strings.Contains(out, want) {
			t.Errorf("%s --help lacks its Detail", name)
		}
	}
}
