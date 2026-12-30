package smitten

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/manual"
	"smitten/internal/testutil"
	"smitten/internal/tools"
)

// Smitten installs no skills folder anywhere. The command that wrote one is gone
// and refuses every shape it used to take; the skills stay in the binary, read on demand.
func TestInstallSkillsIsGone(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	code, out, se := runAt(t, home, work, "install", "skills", "claude", "proj")
	if code != 2 || out != "" || !strings.Contains(se, "agent") || !strings.Contains(se, "deps") {
		t.Errorf("install skills: %d %q %q", code, out, se)
	}
	if _, err := os.Stat(filepath.Join(work, "proj")); !os.IsNotExist(err) {
		t.Errorf("a removed install still wrote: %v", err)
	}
	if code, _, se := runAt(t, home, work, "install", "skills", "claude", "~"); code != 2 || strings.Contains(se, "Overwrite") {
		t.Errorf("tilde: %d %s", code, se)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude")); !os.IsNotExist(err) {
		t.Errorf("a removed install still wrote: %v", err)
	}
}

// install writes the agent file and nothing else: no skills folder, no reference pages.
func TestInstallWritesOnlyTheAgentFile(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	dir := filepath.Join(work, "proj")
	if code, _, se := runAt(t, home, work, "install", "agent", "claude", "proj"); code != 0 {
		t.Fatal(se)
	}
	ents, err := os.ReadDir(dir)
	if err != nil || len(ents) != 1 || ents[0].Name() != "CLAUDE.md" {
		t.Errorf("install agent wrote more than CLAUDE.md: %v", ents)
	}
}

func TestInstallErrorsListWhatIsMissing(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	code, out, se := runAt(t, home, work, "install")
	if code != 2 || out != "" || !strings.Contains(se, "agent") || !strings.Contains(se, "deps") {
		t.Errorf("install: %d %q %q", code, out, se)
	}
	for _, kind := range []string{"agent"} {
		code, out, se := runAt(t, home, work, "install", kind)
		if code != 2 || out != "" || !strings.Contains(se, "smitten install "+kind+" claude ~") || !strings.Contains(se, "  claude   Claude Code. Its rules file is <folder>/CLAUDE.md") || !strings.Contains(se, "Pick one:") {
			t.Errorf("install %s: %d %q %q", kind, code, out, se)
		}
		if code, _, se := runAt(t, home, work, "install", kind, "claude"); code != 2 || !strings.Contains(se, "folder is required") {
			t.Errorf("install %s claude with no dir: %d %s", kind, code, se)
		}
		if code, _, se := runAt(t, home, work, "install", kind, "nope", "x"); code != 2 || !strings.Contains(se, "unknown system") || !strings.Contains(se, "claude") {
			t.Errorf("install %s nope: %d %s", kind, code, se)
		}
	}
	if _, err := os.Stat(filepath.Join(work, ".claude")); err == nil {
		t.Error("a refused install wrote files")
	}
}

const userLines = "# My project\r\n\nkeep this line\n  indented, trailing space \n\n- a list\n"

func TestInstallAgentWritesTheBlockOnceAndKeepsEverythingElse(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	dir := filepath.Join(work, "proj")
	file := filepath.Join(dir, "CLAUDE.md")
	// missing file: created with the block alone
	if code, out, se := runAt(t, home, work, "install", "agent", "claude", "proj"); code != 0 || strings.TrimSpace(out) != file {
		t.Fatalf("create: %d %q %s", code, out, se)
	}
	if b, _ := os.ReadFile(file); string(b) != manual.AgentBlock() {
		t.Fatalf("created file:\n%s", b)
	}
	// a file with user text and no block: the block is appended, the text stays byte for byte
	os.WriteFile(file, []byte(userLines), 0o644)
	for i := 0; i < 2; i++ {
		if code, _, se := runAt(t, home, work, "install", "agent", "claude", "proj", "--yes"); code != 0 {
			t.Fatal(se)
		}
		b, _ := os.ReadFile(file)
		if string(b) != userLines+"\n"+manual.AgentBlock() || strings.Count(string(b), manual.AgentBegin) != 1 || strings.Count(string(b), manual.AgentEnd) != 1 {
			t.Fatalf("run %d:\n%q", i+1, b)
		}
	}
	// a block in the middle, edited by hand: only the block is replaced
	after := "## Something after\ntext\n"
	os.WriteFile(file, []byte(userLines+"\n"+manual.AgentBegin+"\nold block\n"+manual.AgentEnd+"\n"+after), 0o644)
	if code, _, se := runAt(t, home, work, "install", "agent", "claude", "proj", "--yes"); code != 0 {
		t.Fatal(se)
	}
	b, _ := os.ReadFile(file)
	if want := userLines + "\n" + manual.AgentBlock() + after; string(b) != want || strings.Contains(string(b), "old block") {
		t.Errorf("replace:\n%q\nwant\n%q", b, want)
	}
	// a begin marker with no end is refused and the file is left alone
	broken := userLines + manual.AgentBegin + "\nno end\n"
	os.WriteFile(file, []byte(broken), 0o644)
	if code, _, se := runAt(t, home, work, "install", "agent", "claude", "proj", "--yes"); code != 2 || !strings.Contains(se, "no matching") {
		t.Errorf("broken markers: %d %s", code, se)
	}
	if b, _ := os.ReadFile(file); string(b) != broken {
		t.Error("a refused install changed the file")
	}
}

// The block says only what the repo's own rules say.
func TestAgentBlockHoldsTheRules(t *testing.T) {
	b := manual.AgentBlock()
	for _, want := range []string{"Run `smitten start-here` first", "`smitten <thing> man` for detail", "in double quotes", `smitten extract "path/to/old file.docx"`, "smitten vet <doc>", "To see pages, export `--format png`", "Long doc: `--per-image 4`, a quarter as many pictures", "Run `smitten open` alone, once, only when asked", "never adds a fact", "With no `--out`, export writes to the workspace's `exports/` folder", "never the workspace folder or one of its source folders", "never colored", "color literal", "#pic", "`smitten image convert ", "image(", "plugin(", "#import", `\;`, manual.AgentBegin, manual.AgentEnd, "every command takes --help · --config", "├── Library", "j --json · w --workspace · a --all-workspaces · d --doc <doc>[/<version>]"} {
		if !strings.Contains(b, want) {
			t.Errorf("the agent block lacks %q", want)
		}
	}
	for _, not := range []string{"No git", "Table of Contents", "Top of section"} {
		if strings.Contains(b, not) {
			t.Errorf("the agent block holds %q, a rule only this repo or a theme has", not)
		}
	}
}

func TestInstallCustomSystems(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	cfg := filepath.Join(home, "user.smit.json")
	os.WriteFile(cfg, []byte(`{"systems": {"mytool": {"agent": "MYTOOL.md"}, "claude": {"agent": "C.md"}}}`), 0o644)
	if code, _, se := runAt(t, home, work, "install", "agent", "mytool", "p", "--config", cfg); code != 0 {
		t.Fatal(se)
	}
	if _, err := os.Stat(filepath.Join(work, "p", "MYTOOL.md")); err != nil {
		t.Error(err)
	}
	if code, _, se := runAt(t, home, work, "install", "agent", "claude", "q", "--config", cfg); code != 0 {
		t.Fatal(se)
	}
	if _, err := os.Stat(filepath.Join(work, "q", "C.md")); err != nil {
		t.Errorf("a custom system replaces the built-in one: %v", err)
	}
	_, man, _ := runAt(t, home, work, "skills", "man", "--config", cfg)
	_, via, _ := runAt(t, home, work, "man", "show", "skills", "--config", cfg)
	for _, want := range []string{"Pick one:", "mytool", "Its rules file is <folder>/MYTOOL.md", "claude (replaces the built-in)", "Its rules file is <folder>/C.md", "smitten install agent <system> <folder>"} {
		if !strings.Contains(man, want) {
			t.Errorf("skills man lacks %q:\n%s", want, man)
		}
	}
	if man != via {
		t.Error("man skills differs from skills man")
	}
}

// install deps reports each program, its install data and the version pairs, and never fails.
func TestInstallDepsReportsAndNeverFails(t *testing.T) {
	home := t.TempDir()
	testutil.BuildProgram(t, testutil.StandIn("pandoc 999.0.0"), filepath.Join(home, tools.Exe("pandoc")))
	env := []string{"PATH=" + t.TempDir(), "SMITTEN_HOME=" + home}
	code, out, se := runBin(t, env, "install", "deps")
	if code != 0 {
		t.Fatalf("install deps: exit %d, %q", code, se)
	}
	for _, want := range []string{
		"pandoc\n  found:     999.0.0 " + filepath.Join(home, tools.Exe("pandoc")),
		"  needs:     3.14 or newer: OK",
		"\ntypst\n  found:     not found", "  needs:     0.15.1 or newer: missing",
		"  official:  https://github.com/typst/typst#installation",
		"  releases:  https://github.com/jgm/pandoc/releases/latest",
		"https://www.google.com/search?q=typst+install",
		"  mac:       brew install typst", "  windows:   winget install --id Typst.Typst",
		"             nix-shell -p typst",
		"  mac:       brew install pandoc", "             port install pandoc",
		"Pandoc writes Typst, so the two must suit each other.",
		"3.8.3 (2025-12-01)", "Copied from the official pages on 2026-12-17.",
		// The run closes with the first-run guide: setup lives with the installer.
		"First run and set-up", manual.FirstRun(),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	code, out, _ = runBin(t, env, "install", "deps", "--json")
	if strings.Contains(out, "First run and set-up") {
		t.Error("--json carries the first-run guide; JSON is for machines and carries no guide")
	}
	var got struct {
		Tools []struct {
			Name, Status string
			Version      string
			Mac          []string
		}
		Pairs []struct{ Pandoc, Typst, Basis string }
	}
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil || len(got.Tools) != 2 || len(got.Pairs) != 5 {
		t.Fatalf("--json: exit %d, %v, %q", code, err, out)
	}
	if got.Tools[0].Name != "pandoc" || got.Tools[0].Status != "ok" || got.Tools[1].Status != "missing" || got.Tools[1].Mac[0] != "brew install typst" {
		t.Errorf("--json tools: %+v", got.Tools)
	}
	if code, _, se := runBin(t, env, "install", "deps", "extra"); code != 2 || !strings.Contains(se, "install deps") {
		t.Fatalf("install deps extra: exit %d, %q", code, se)
	}
}

// runIn is runAt with a standard input; a nil stdin is a closed one.
func runIn(t *testing.T, home, work string, stdin *string, args ...string) (int, string, string) {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)),
		WorkDir: work, TempDir: t.TempDir(), HomeDir: home, ConfigDir: filepath.Join(home, "cfg")}
	if stdin != nil {
		c.Stdin = strings.NewReader(*stdin)
	}
	code := Run(args, c)
	return code, so.String(), se.String()
}

func answer(s string) *string { return &s }

func TestInstallAgentAsksOnlyWhenTheBlockExists(t *testing.T) {
	home, work := t.TempDir(), t.TempDir()
	file := filepath.Join(work, "proj", "CLAUDE.md")
	// a new file, and a file without the block, ask nothing
	if code, _, se := runIn(t, home, work, nil, "install", "agent", "claude", "proj"); code != 0 || strings.Contains(se, "Overwrite") {
		t.Fatalf("new file: %d %s", code, se)
	}
	os.WriteFile(file, []byte(userLines), 0o644)
	if code, _, se := runIn(t, home, work, nil, "install", "agent", "claude", "proj"); code != 0 || strings.Contains(se, "Overwrite") {
		t.Fatalf("append: %d %s", code, se)
	}
	// the block is there now: a "no" leaves the file alone
	done, _ := os.ReadFile(file)
	edited := strings.Replace(string(done), "keep this line", "keep this line, edited", 1) + "tail\n"
	os.WriteFile(file, []byte(edited), 0o644)
	code, out, se := runIn(t, home, work, answer("n\n"), "install", "agent", "claude", "proj")
	if code != 1 || out != "" || !strings.Contains(se, "install agent: "+file+" already has the smitten block\n") || !strings.Contains(se, "Overwrite? [y/N] ") {
		t.Errorf("declined: %d %q %q", code, out, se)
	}
	if b, _ := os.ReadFile(file); string(b) != edited {
		t.Error("a declined install changed the file")
	}
	if code, _, _ := runIn(t, home, work, nil, "install", "agent", "claude", "proj"); code != 1 {
		t.Errorf("no input: %d", code)
	}
	if code, _, se := runIn(t, home, work, answer("yes\n"), "install", "agent", "claude", "proj"); code != 0 {
		t.Fatalf("yes: %d %s", code, se)
	}
	if b, _ := os.ReadFile(file); string(b) != edited {
		t.Errorf("the block was rewritten with the same text, the file changed:\n%q", b)
	}
}
