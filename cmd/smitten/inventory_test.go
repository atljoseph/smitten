package smitten

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

// Every skill file under skills has a section of skills.md with its description verbatim.
func TestSkillsPageListsEverySkill(t *testing.T) {
	page := referencePage(t, "skills.md")
	dir := filepath.Join(testutil.Root(), "skills")
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range ents {
		// README.md is the folder's note to developers, not a skill (skills.All skips it).
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Name() == "README.md" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		fm := frontRe.FindStringSubmatch(string(b))
		name := nameRe.FindStringSubmatch(fm[1])
		desc := descRe.FindStringSubmatch(fm[1])
		if name == nil || desc == nil {
			t.Fatalf("skill %s: no name or description", e.Name())
		}
		n++
		if want := "\n## " + name[1] + "\n\n" + strings.TrimSpace(desc[1]) + "\n"; !strings.Contains(page, want) {
			t.Errorf("skills.md lacks the section of %s: %q", e.Name(), want)
		}
	}
	if n == 0 {
		t.Fatal("no skills found")
	}
}

var nameRe = regexp.MustCompile(`(?m)^name: *(\S.*)$`)

// Every template of sources.json has a section of templates.md with its kind, version and source,
// and the page holds the more-templates URL.
func TestTemplatesPageListsEveryTemplate(t *testing.T) {
	page := referencePage(t, "templates.md")
	b, err := os.ReadFile(filepath.Join(testutil.Root(), "internal", "typsttemplates", "sources.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct{ Name, Kind, Version, Source, Theme string }
	if err := json.Unmarshal(b, &rows); err != nil || len(rows) == 0 {
		t.Fatalf("sources.json: %v, %d rows", err, len(rows))
	}
	for _, r := range rows {
		wants := []string{"\n## " + r.Name + "\n", "- Kind: " + r.Kind + "\n", "- Source: " + r.Source + "\n"}
		if r.Version != "" {
			wants = append(wants, "- Version: "+r.Version+"\n")
		}
		if r.Theme != "" {
			wants = append(wants, "- Theme: "+r.Theme+" ")
		}
		for _, want := range wants {
			if !strings.Contains(page, want) {
				t.Errorf("templates.md lacks %q for %s", want, r.Name)
			}
		}
	}
	if !strings.Contains(page, "https://typst.app/universe/search/?kind=templates") {
		t.Error("templates.md lacks the more-templates URL")
	}
}

// commands.md has a section for every visible command that is not a bare group (the tree
// shows those), cobra's own completion included, and names every flag of the root command.
func TestCommandsPageCoversEveryCommandAndRootFlag(t *testing.T) {
	page := referencePage(t, "commands.md")
	root := newRoot(cli.IO{})
	n := 0
	var walk func(cmd *cobra.Command)
	walk = func(cmd *cobra.Command) {
		for _, ch := range cmd.Commands() {
			if !ch.IsAvailableCommand() || ch.IsAdditionalHelpTopicCommand() {
				continue
			}
			if ch.Annotations[annGroup] != "1" {
				n++
				if h := "\n### " + strings.TrimPrefix(ch.CommandPath(), "smitten ") + "\n"; !strings.Contains(page, h) {
					t.Errorf("commands.md has no section %q", strings.TrimSpace(h))
				}
			}
			walk(ch)
		}
	}
	walk(root)
	if n < 20 {
		t.Fatalf("only %d commands checked", n)
	}
	root.Flags().VisitAll(func(f *pflag.Flag) {
		if f.Name != "help" && !strings.Contains(page, "`--"+f.Name+"`") {
			t.Errorf("commands.md does not list the root flag --%s", f.Name)
		}
	})
}
