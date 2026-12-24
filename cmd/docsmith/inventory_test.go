package docsmith

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"docsmith/internal/cli"
	"docsmith/internal/testutil"
)

// Every skill file under skills has a section of skills.md with its description verbatim.
func TestSkillsPageListsEverySkill(t *testing.T) {
	page := docsPage(t, "skills.md")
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
	page := docsPage(t, "templates.md")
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

// gendocs writes no cmd/ folder of per-command pages, and --check passes without one
// and ignores a cmd/ folder an older run left.
func TestGendocsWritesNoCmdFolder(t *testing.T) {
	home := testutil.Home(t)
	out := t.TempDir()
	if code, _, se := runDocs(t, home, "--out", out); code != 0 {
		t.Fatal(se)
	}
	if _, err := os.Stat(filepath.Join(out, "cmd")); !os.IsNotExist(err) {
		t.Errorf("gendocs wrote a cmd folder: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "commands.md")); err != nil {
		t.Errorf("commands.md is gone: %v", err)
	}
	if code, o, _ := runDocs(t, home, "--check", "--out", out); code != 0 || o != "" {
		t.Fatalf("--check with no cmd folder: %d %q", code, o)
	}
	if err := os.MkdirAll(filepath.Join(out, "cmd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "cmd", "docsmith_old.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, o, _ := runDocs(t, home, "--check", "--out", out); code != 0 || o != "" {
		t.Errorf("--check reports an old cmd folder: %d %q", code, o)
	}
}

// commands.md has a section for every visible command that is not a bare group (the tree
// shows those), cobra's own completion included, and names every flag of the root command.
func TestCommandsPageCoversEveryCommandAndRootFlag(t *testing.T) {
	home := testutil.Home(t)
	out := t.TempDir()
	if code, _, se := runDocs(t, home, "--out", out); code != 0 {
		t.Fatal(se)
	}
	b, err := os.ReadFile(filepath.Join(out, "commands.md"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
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
				if h := "\n### " + strings.TrimPrefix(ch.CommandPath(), "docsmith ") + "\n"; !strings.Contains(page, h) {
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
