package smitten

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"smitten/internal/assemble"
	"smitten/internal/assetmeta"
	"smitten/internal/folders"
	"smitten/internal/manual"
	"smitten/internal/pool"
	"smitten/internal/proofread"
	"smitten/internal/reference"
	"smitten/internal/settings"
	"smitten/internal/testutil"
)

// referencePages returns the pages of guides/reference/ as the code gives them now.
func referencePages(t *testing.T) map[string]string {
	t.Helper()
	pages, err := reference.Pages(filepath.Join(testutil.Root(), "internal", "themes"))
	if err != nil {
		t.Fatal(err)
	}
	return pages
}

// The pages are the same each time, and a changed command changes its page.
func TestReferencePagesFollowTheCommands(t *testing.T) {
	before := referencePages(t)
	if !reflect.DeepEqual(before, referencePages(t)) {
		t.Error("two runs differ")
	}
	old := commands["vet"]
	t.Cleanup(func() { commands["vet"] = old })
	changed := old
	changed.Summary = "a changed description"
	commands["vet"] = changed
	if referencePages(t)["commands.md"] == before["commands.md"] {
		t.Error("commands.md did not change with the command")
	}
}

func TestReferencePageHasHeadingPerItem(t *testing.T) {
	pages := referencePages(t)
	read := func(n string) string { return pages[n] }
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
	for _, h := range []string{"## broken-link", "## smit-reviewer-fact-checker"} {
		if !strings.Contains(read("rules.md")+read("starters.md"), "\n"+h+"\n") {
			t.Errorf("no heading %s", h)
		}
	}
	if !strings.Contains(read("themes.md"), "\n## smit-default\n") {
		t.Error("themes.md has no smit-default theme")
	}
}

var (
	linkRe  = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	codeRe  = regexp.MustCompile("`([^`\n]+)`")
	descRe  = regexp.MustCompile(`(?m)^description: *(\S.*)$`)
	frontRe = regexp.MustCompile(`(?s)^---\n(.*?)\n---\n`)
)

// manPointer is the topic a skill points at in prose, when the span is a pointer to a man:
// `smitten man show <topic>` or `smitten <topic> man`. It returns "", false for a span that is
// some other smitten command line (`smitten vet <doc> --json`), which names no topic.
func manPointer(span string) (string, bool) {
	rest, ok := strings.CutPrefix(span, "smitten ")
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
// guides/reference/ is written only by go generate into this repo and never reaches a user, and no file sits beside
// a skill in a workspace. So a skill may point only at a man topic, and the only way to do it is a
// `smitten man show <topic>` or `smitten <topic> man` in code spans. The test checks that each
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
	{"intake.md", "**Write `intake.smit.json`:**", "`smitten man show intake`"},
	{"intake-pdf.md", "**Links, QR codes and personal details.**", "`smitten man show intake`"},
	{"iterate.md", "**Save the round**", "`smitten man show iterations`"},
	{"review.md", "**Save each reader's findings:**", "`smitten man show reviews`"},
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

// TestRepoClaudeMd: guides/CLAUDE.md shows what a workspace has, so it carries the smitten block
// install agent writes, word for word (examples/CLAUDE.md has it too, but no test reads examples/).
// The CLAUDE.md of the repo is for work on smitten: it has no block, and it names DEVELOPING.md
// without the @ that would load it in every session.
func TestRepoClaudeMd(t *testing.T) {
	root := testutil.Root()
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if !strings.Contains(read(filepath.Join("guides", "CLAUDE.md")), manual.AgentBlock()) {
		t.Error("guides/CLAUDE.md does not carry the smitten block (manual.AgentBlock) word for word; run go generate")
	}
	text := read("CLAUDE.md")
	if strings.Contains(text, "smitten:begin") || strings.Contains(text, "@DEVELOPING.md") {
		t.Error("CLAUDE.md loads the smitten block or DEVELOPING.md in every session")
	}
	if !strings.Contains(text, "`DEVELOPING.md`") {
		t.Error("CLAUDE.md has no line pointing to DEVELOPING.md")
	}
	if _, err := os.Stat(filepath.Join(root, "DEVELOPING.md")); err != nil {
		t.Errorf("DEVELOPING.md missing: %v", err)
	}
}

// referencePage generates the pages and returns one by name.
func referencePage(t *testing.T, name string) string {
	t.Helper()
	page, ok := referencePages(t)[name]
	if !ok {
		t.Fatalf("there is no page %s", name)
	}
	return page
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
	page := referencePage(t, "settings.md")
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
	page := referencePage(t, "roles.md")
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
	page := referencePage(t, "themes.md")
	// The opening line about roles points at a man topic, not at a file: guides/reference/ never ships, so a
	// link to roles.md would name a path the reader cannot open.
	if !strings.Contains(page, "\n## Making your own theme\n") || !strings.Contains(page, "smitten man show roles") {
		t.Error("themes.md lacks the making section or its opening line pointing at the roles man topic")
	}
	for _, f := range []string{"pdf", "png", "svg", "html", "pptx", "epub"} {
		if file := settings.ThemeFile(f); !strings.Contains(page, "| `"+file+"` |") || !strings.Contains(page, f) {
			t.Errorf("themes.md does not name %s for %s", file, f)
		}
	}
	for _, k := range manual.ThemeSettings {
		if !strings.Contains(page, "| `"+k.Key+"` |") {
			t.Errorf("themes.md has no row for the key %s of s", k.Key)
		}
	}
	for _, s := range []string{"conf(s, body)", "/_theme/template.typ", "#show: conf.with", "themes new", "themes list", "themesDir", "unsafe-code", "\n## smit-default\n"} {
		if !strings.Contains(page, s) {
			t.Errorf("themes.md does not say %q", s)
		}
	}
}

// authoring.md has a heading for every function the author lib defines, strict or lenient, and a
// row for every key of a assets.smit.json entry.
func TestAuthoringPageNamesEveryLibFunction(t *testing.T) {
	page := referencePage(t, "authoring.md")
	let := regexp.MustCompile(`(?m)^#let ([A-Za-z][A-Za-z0-9-]*)`)
	n := 0
	for _, strict := range []bool{true, false} {
		for _, m := range let.FindAllStringSubmatch(assemble.Lib(nil, nil, nil, "", "", assemble.Captions{}, strict), -1) {
			if strings.HasPrefix(m[1], "smitten-") {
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
			t.Errorf("authoring.md has no row for the assets.smit.json key %s", k)
		}
	}
}

// folders.md names every folder and file the folders table holds.
func TestFoldersPageNamesEveryItem(t *testing.T) {
	page := referencePage(t, "folders.md")
	n := 0
	for _, g := range folders.Groups() {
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
		t.Error("the folders table is empty")
	}
	if !strings.Contains(page, "\n## The smit files\n") {
		t.Error("folders.md has no The smit files section")
	}
	for i, f := range folders.SmitFiles() {
		if !strings.Contains(page, fmt.Sprintf("| %d | `%s` |", i+1, f.Name)) {
			t.Errorf("folders.md has no table row %d for %s", i+1, f.Name)
		}
	}
}

// The intake skill says that the look of a Word or PowerPoint file does not come in, and how to keep it.
func TestIntakeSaysHowToKeepTheLook(t *testing.T) {
	code, out, se := newEnv(t).run("skills", "show", "intake")
	for _, want := range []string{"without its look", "Save As, PDF", "soffice --headless --convert-to pdf"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("skills show intake: exit %d, lacks %q: %s", code, want, se)
		}
	}
}

// The step that gives a reader the page pictures says to add the pictures of four for a long doc, and keeps
// the single pages, because small text blurs on the fours. The reader whose job is every page still opens each.
func TestReviewGivesAReaderTheFoursToo(t *testing.T) {
	code, out, se := newEnv(t).run("skills", "show", "review")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	found := false
	for _, line := range strings.Split(out, "\n") {
		if !strings.Contains(line, "`{{export:png}}`") {
			continue
		}
		found = true
		for _, want := range []string{"the path of every page picture", "`--per-image 4`", "a quarter as many pictures", "open the single page before you call anything wrong", "`smit-reviewer-layout-checker` opens every single page all the same"} {
			if !strings.Contains(line, want) {
				t.Errorf("the step lacks %q: %s", want, line)
			}
		}
	}
	if !found {
		t.Error("skills show review has no step for `{{export:png}}`")
	}
}
