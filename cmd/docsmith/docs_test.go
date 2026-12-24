package docsmith

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"docsmith/internal/assemble"
	"docsmith/internal/assetmeta"
	"docsmith/internal/cli"
	"docsmith/internal/layout"
	"docsmith/internal/manual"
	"docsmith/internal/pool"
	"docsmith/internal/proofread"
	"docsmith/internal/settings"
	"docsmith/internal/testutil"
)

// runDocs calls docs in memory with the given themes home.
func runDocs(t *testing.T, home string, args ...string) (int, string, string) {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: testutil.Env(t, home), WorkDir: t.TempDir()}
	code := Run(append([]string{"gendocs"}, args...), c)
	return code, so.String(), se.String()
}

// TestDocsStop is step 3's stop: docs --out then docs --check --out exits 0, and a changed
// registry description makes --check exit 1 naming the file.
func TestDocsStop(t *testing.T) {
	home := testutil.Home(t)
	out := filepath.Join(t.TempDir(), "d")
	if code, _, e := runDocs(t, home, "--out", out); code != 0 {
		t.Fatalf("docs exit %d: %s", code, e)
	}
	for _, n := range []string{"commands.md", "rules.md", "themes.md", "starters.md", "settings.md", "authoring.md", "folders.md", "roles.md", "llm-budget.md", "llm-payload.md"} {
		if _, err := os.Stat(filepath.Join(out, n)); err != nil {
			t.Errorf("missing %s", n)
		}
	}
	if code, o, _ := runDocs(t, home, "--check", "--out", out); code != 0 {
		t.Fatalf("check exit %d: %s", code, o)
	}
	// a second run gives the same bytes
	before, _ := os.ReadFile(filepath.Join(out, "commands.md"))
	runDocs(t, home, "--out", out)
	after, _ := os.ReadFile(filepath.Join(out, "commands.md"))
	if !bytes.Equal(before, after) {
		t.Error("two runs differ")
	}

	old := commands["vet"]
	t.Cleanup(func() { commands["vet"] = old })
	changed := old
	changed.Summary = "a changed description"
	commands["vet"] = changed
	code, o, _ := runDocs(t, home, "--check", "--out", out)
	if code != 1 || !strings.Contains(o, "commands.md") {
		t.Errorf("changed registry: exit %d, output %q", code, o)
	}
	commands["vet"] = old

	os.Remove(filepath.Join(out, "rules.md"))
	code, o, _ = runDocs(t, home, "--check", "--out", out)
	if code != 1 || !strings.Contains(o, "rules.md") {
		t.Errorf("missing file: exit %d, output %q", code, o)
	}
}

func TestDocsUnwritableOut(t *testing.T) {
	home := testutil.Home(t)
	file := filepath.Join(t.TempDir(), "f")
	os.WriteFile(file, []byte("x"), 0o644)
	if code, _, _ := runDocs(t, home, "--out", filepath.Join(file, "sub")); code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
}

func TestDocsPageHasHeadingPerItem(t *testing.T) {
	home := testutil.Home(t)
	out := t.TempDir()
	runDocs(t, home, "--out", out)
	read := func(n string) string { b, _ := os.ReadFile(filepath.Join(out, n)); return string(b) }
	for name := range commands {
		if !strings.Contains(read("commands.md"), "\n### "+name+"\n") {
			t.Errorf("commands.md has no heading for %s", name)
		}
	}
	for _, h := range helpGroups {
		if strings.Count(read("commands.md"), "\n## "+h.Title+"\n") != 1 {
			t.Errorf("commands.md lacks the heading %q once", h.Title)
		}
	}
	for _, h := range []string{"## broken-link", "## smith-role-reviewer-fact-checker"} {
		if !strings.Contains(read("rules.md")+read("starters.md"), "\n"+h+"\n") {
			t.Errorf("no heading %s", h)
		}
	}
	if !strings.Contains(read("themes.md"), "\n## smith-default\n") {
		t.Error("themes.md has no smith-default theme")
	}
}

// The checked-in docs/ is what the registry gives now.
func TestCheckedInDocsAreCurrent(t *testing.T) {
	home := testutil.Home(t)
	code, o, e := runDocs(t, home, "--check", "--out", filepath.Join(testutil.Root(), "docs"))
	if code != 0 {
		t.Errorf("docs is out of date (run docsmith gendocs): exit %d\n%s%s", code, o, e)
	}
}

var (
	linkRe  = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	codeRe  = regexp.MustCompile("`([^`\n]+)`")
	descRe  = regexp.MustCompile(`(?m)^description: *(\S.*)$`)
	frontRe = regexp.MustCompile(`(?s)^---\n(.*?)\n---\n`)
)

// manPointer is the topic a skill points at in prose, when the span is a pointer to a man:
// `docsmith man show <topic>` or `docsmith <topic> man`. It returns "", false for a span that is
// some other docsmith command line (`docsmith vet <doc> --json`), which names no topic.
func manPointer(span string) (string, bool) {
	rest, ok := strings.CutPrefix(span, "docsmith ")
	if !ok {
		return "", false
	}
	if topic, ok := strings.CutPrefix(rest, "man show "); ok {
		return strings.TrimSpace(topic), true
	}
	if topic, ok := strings.CutSuffix(rest, " man"); ok && strings.TrimSpace(topic) != "" {
		return strings.TrimSpace(topic), true
	}
	return "", false
}

// TestSkillLinks checks a skill against what ships. The binary embeds the skills and nothing else:
// docs/ is written only by gendocs into this repo and never reaches a user, and no file sits beside
// a skill in a workspace. So a skill may point only at a man topic, and the only way to do it is a
// `docsmith man show <topic>` or `docsmith <topic> man` in code spans. The test checks that each
// pointer names a topic that exists, that no markdown link is left (a relative one, such as a link
// to a sibling skill, resolves to nothing a user has), and the count of both, so the check is never
// silently vacuous.
func TestSkillLinks(t *testing.T) {
	topics := topics()
	skills := filepath.Join(testutil.Root(), "skills")
	ents, err := os.ReadDir(skills)
	if err != nil {
		t.Fatal(err)
	}
	found, links, pointers := false, 0, 0
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Name() == "README.md" {
			continue
		}
		found = true
		p := filepath.Join(skills, e.Name())
		b, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("skill %s has no file", e.Name())
			continue
		}
		text := string(b)
		fm := frontRe.FindStringSubmatch(text)
		if fm == nil || !descRe.MatchString(fm[1]) {
			t.Errorf("skill %s has no description", e.Name())
		}
		for _, m := range linkRe.FindAllStringSubmatch(text, -1) {
			links++
			target := m[1]
			if strings.HasPrefix(target, "http") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			t.Errorf("skill %s: link %s is a path; a skill ships inside the binary and nothing sits beside it, so point at a man topic instead", e.Name(), target)
		}
		for _, m := range codeRe.FindAllStringSubmatch(text, -1) {
			topic, ok := manPointer(m[1])
			if !ok {
				continue
			}
			pointers++
			if !slices.Contains(topics, topic) {
				t.Errorf("skill %s: %s names no man topic; the topics are %s", e.Name(), m[1], strings.Join(topics, ", "))
			}
		}
	}
	if !found {
		t.Error("no skills")
	}
	if links != 0 {
		t.Errorf("skills hold %d markdown link(s), want 0: only a man topic ships inside the binary", links)
	}
	if pointers == 0 {
		t.Error("no skill points at a man topic, so the pointer check proved nothing")
	}
}

// skillSchemaSteps are the steps of a skill that write a structured file, and the man topic that
// holds the schema of that file. TestSkillLinks only checks that a pointer names a topic that
// exists; this checks the ones a cold agent needs are there, on the step that says "write this
// file", since a step that describes the file in prose and never names its schema is how an agent
// writes a file vet refuses. The step is matched by a span of its own line, so the pointer has to
// sit on the write step and not somewhere else in the skill.
var skillSchemaSteps = []struct{ skill, step, pointer string }{
	{"intake.md", "**Write `intake.smith.json`:**", "`docsmith man show intake`"},
	{"intake-pdf.md", "**Links, QR codes and personal details.**", "`docsmith man show intake`"},
	{"iterate.md", "**Save the round**", "`docsmith man show iterations`"},
	{"review.md", "**Save each reader's findings:**", "`docsmith man show reviews`"},
}

func TestSkillWriteStepsNameTheirSchema(t *testing.T) {
	for _, w := range skillSchemaSteps {
		b, err := os.ReadFile(filepath.Join(testutil.Root(), "skills", w.skill))
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, w.step) {
				lines = append(lines, line)
			}
		}
		if len(lines) != 1 {
			t.Errorf("skills/%s: %q marks %d lines, want 1 (the step that writes the file)", w.skill, w.step, len(lines))
			continue
		}
		if !strings.Contains(lines[0], w.pointer) {
			t.Errorf("skills/%s: the step that writes the file never names its schema, %s: an agent reading only the skill writes a file vet refuses", w.skill, w.pointer)
		}
	}
}

// TestRepoClaudeMdIsTheExample: the repo's own CLAUDE.md carries the docsmith block
// install agent writes, word for word, and points to the development file CLAUDE-DEV.md.
func TestRepoClaudeMdIsTheExample(t *testing.T) {
	root := testutil.Root()
	b, err := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	if !strings.Contains(text, manual.AgentBlock()) {
		t.Error("CLAUDE.md does not carry the docsmith block (manual.AgentBlock) word for word")
	}
	if !strings.Contains(text, "CLAUDE-DEV.md") {
		t.Error("CLAUDE.md has no line pointing to CLAUDE-DEV.md")
	}
	if _, err := os.Stat(filepath.Join(root, "CLAUDE-DEV.md")); err != nil {
		t.Errorf("CLAUDE-DEV.md missing: %v", err)
	}
}

// docsPage generates the pages and returns one by name.
func docsPage(t *testing.T, name string) string {
	t.Helper()
	out := t.TempDir()
	if code, _, e := runDocs(t, testutil.Home(t), "--out", out); code != 0 {
		t.Fatal(e)
	}
	b, err := os.ReadFile(filepath.Join(out, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func jsonTags(v any) []string {
	t := reflect.TypeOf(v)
	var out []string
	for i := 0; i < t.NumField(); i++ {
		if tag, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); tag != "" && tag != "-" {
			out = append(out, tag)
		}
	}
	return out
}

// settings.md has a heading for every key a level takes and every json tag of Layer, and a
// `parent.key` row for every tag of Page, Colors and Alias.
func TestSettingsPageNamesEveryKey(t *testing.T) {
	page := docsPage(t, "settings.md")
	has := func(key string) {
		if !strings.Contains(page, "\n## "+key+"\n") {
			t.Errorf("settings.md has no heading for the key %s", key)
		}
	}
	for _, l := range settings.Levels() {
		for _, k := range settings.AllowedKeys(l) {
			has(k)
		}
	}
	for _, k := range jsonTags(settings.Layer{}) {
		has(k)
	}
	for parent, v := range map[string]any{"page": settings.Page{}, "colors": settings.Colors{}, "assets": settings.Alias{}} {
		for _, k := range jsonTags(v) {
			if !strings.Contains(page, "`"+parent+"."+k+"`") {
				t.Errorf("settings.md has no row for %s.%s", parent, k)
			}
		}
	}
	if !strings.Contains(page, "\n### Placeholders\n") {
		t.Error("settings.md has no Placeholders section")
	}
	for _, p := range settings.Placeholders {
		if !strings.Contains(page, "| `{"+p.Name+"}` |") {
			t.Errorf("settings.md has no row for the placeholder {%s}", p.Name)
		}
	}
	for _, f := range settings.FormatList() {
		if !strings.Contains(page, "`"+f+"`") {
			t.Errorf("settings.md does not name the format %s", f)
		}
	}
}

// roles.md has a heading and an example for every field of every kind of role, and says how
// a reviewer and a proofreader are chosen.
func TestRolesPageNamesEveryField(t *testing.T) {
	page := docsPage(t, "roles.md")
	for _, d := range pool.FieldDocs {
		if !strings.Contains(page, "\n### "+d.Name+"\n") || !strings.Contains(page, d.Example) {
			t.Errorf("roles.md lacks the heading or example of %s", d.Name)
		}
	}
	for _, d := range proofread.FieldDocs {
		if !strings.Contains(page, "\n### "+d.Name+"\n") || !strings.Contains(page, d.Example) {
			t.Errorf("roles.md lacks the heading or example of %s", d.Name)
		}
	}
	for _, d := range pool.IteratorFieldDocs {
		if !strings.Contains(page, "\n### "+d.Name+"\n") || !strings.Contains(page, d.Example) {
			t.Errorf("roles.md lacks the heading or example of %s", d.Name)
		}
	}
	for _, s := range []string{manual.Distinction, "`baseline`", "roles new", "roles list", "rolesDir", "`proofreaders` key", "{{oldFile}}"} {
		if !strings.Contains(page, s) {
			t.Errorf("roles.md does not say %q", s)
		}
	}
}

// themes.md says how to make a theme: every file, the conf contract, every key of s, and the commands.
func TestThemesPageExplainsMakingATheme(t *testing.T) {
	page := docsPage(t, "themes.md")
	// The opening line about roles points at a man topic, not at a file: docs/ never ships, so a
	// link to roles.md would name a path the reader cannot open.
	if !strings.Contains(page, "\n## Making your own theme\n") || !strings.Contains(page, "docsmith man show roles") {
		t.Error("themes.md lacks the making section or its opening line pointing at the roles man topic")
	}
	for _, f := range []string{"pdf", "png", "svg", "html", "docx", "pptx"} {
		if file := settings.ThemeFile(f); !strings.Contains(page, "| `"+file+"` |") || !strings.Contains(page, f) {
			t.Errorf("themes.md does not name %s for %s", file, f)
		}
	}
	for _, k := range manual.ThemeSettings {
		if !strings.Contains(page, "| `"+k.Key+"` |") {
			t.Errorf("themes.md has no row for the key %s of s", k.Key)
		}
	}
	for _, s := range []string{"conf(s, body)", "/_theme/template.typ", "#show: conf.with", "themes new", "themes list", "themesDir", "unsafe-code", "\n## smith-default\n"} {
		if !strings.Contains(page, s) {
			t.Errorf("themes.md does not say %q", s)
		}
	}
}

// authoring.md has a heading for every function the author lib defines, strict or lenient, and a
// row for every key of a assets.smith.json entry.
func TestAuthoringPageNamesEveryLibFunction(t *testing.T) {
	page := docsPage(t, "authoring.md")
	let := regexp.MustCompile(`(?m)^#let ([A-Za-z][A-Za-z0-9-]*)`)
	n := 0
	for _, strict := range []bool{true, false} {
		for _, m := range let.FindAllStringSubmatch(assemble.Lib(nil, nil, nil, "", "", assemble.Captions{}, strict), -1) {
			if strings.HasPrefix(m[1], "docsmith-") {
				continue
			}
			n++
			if !strings.Contains(page, "\n## "+m[1]+"\n") {
				t.Errorf("authoring.md has no heading for the lib function %s", m[1])
			}
		}
	}
	if n == 0 {
		t.Error("found no #let in the lib")
	}
	for _, k := range jsonTags(assetmeta.Entry{}) {
		if !strings.Contains(page, "| `"+k+"` |") {
			t.Errorf("authoring.md has no row for the assets.smith.json key %s", k)
		}
	}
}

// folders.md names every folder and file the layout table holds.
func TestLayoutPageNamesEveryItem(t *testing.T) {
	page := docsPage(t, "folders.md")
	n := 0
	for _, g := range layout.Groups() {
		if !strings.Contains(page, "\n## "+g.Title+"\n") {
			t.Errorf("folders.md has no heading %s", g.Title)
		}
		for _, it := range g.Items {
			n++
			if !strings.Contains(page, "- `"+it.Name+"`") {
				t.Errorf("folders.md does not name %s", it.Name)
			}
		}
	}
	if n == 0 {
		t.Error("the layout table is empty")
	}
	if !strings.Contains(page, "\n## The smith files\n") {
		t.Error("folders.md has no The smith files section")
	}
	for i, f := range layout.SmithFiles() {
		if !strings.Contains(page, fmt.Sprintf("| %d | `%s` |", i+1, f.Name)) {
			t.Errorf("folders.md has no table row %d for %s", i+1, f.Name)
		}
	}
}
