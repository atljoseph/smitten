package smitten

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gomono"

	"smitten/internal/manual"
	"smitten/internal/settings"
	"smitten/internal/testutil"
	"smitten/internal/tools"
	"smitten/skills"
)

// themeWorkspace is a registered workspace with one doc, guide v1, whose manuscript names theme.
func themeWorkspace(t *testing.T, e *env, name, theme string) string {
	t.Helper()
	ws := filepath.Join(e.work, name)
	if code, _, errOut := e.run("workspaces", "new", ws, "--name", name, "--config", e.config); code != 0 {
		t.Fatal(errOut)
	}
	put(t, filepath.Join(ws, "documents", "guide", "doc.smit.json"), `{"current": "v1"}`)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json"), `{"title": "G", "theme": "`+theme+`"}`)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.typ"), "= G\n\nHello.\n")
	return ws
}

func TestNewThemeCopiesAThemeFolder(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "one", "smit-default")
	args := func(a ...string) []string { return append(a, "--workspace", ws, "--config", e.config) }
	code, out, errOut := e.run(args("themes", "new", "--name", "mine", "--from", "smit-default")...)
	target := filepath.Join(ws, "themes", "mine")
	if code != 0 || strings.TrimSpace(out) != target {
		t.Fatalf("%d %q %s", code, out, errOut)
	}
	for _, f := range []string{"template.typ", "style.css", "reference.docx", "reference.pptx"} {
		if _, err := os.Stat(filepath.Join(target, f)); err != nil {
			t.Errorf("the copy of default lacks %s", f)
		}
	}
	if code, _, _ := e.run(args("themes", "new", "--name", "mine", "--from", "smit-default")...); code != 1 {
		t.Errorf("overwrite: exit %d", code)
	}
	put(t, filepath.Join(target, "style.css"), "/* mine */")
	if code, _, _ := e.run(args("themes", "new", "--name", "second", "--from", "mine")...); code != 0 {
		t.Fatal("copy from the workspace failed")
	}
	if b, _ := os.ReadFile(filepath.Join(ws, "themes", "second", "style.css")); string(b) != "/* mine */" {
		t.Errorf("second: %s", b)
	}
	if code, _, _ := e.run(args("themes", "new", "--name", "prog", "--from", "smit-program")...); code != 0 {
		t.Error("copy of a built-in other than default failed")
	}
	for _, bad := range [][]string{{"--name", "x", "--from", "nope"}, {"--name", "Bad", "--from", "smit-default"}, {"--name", "x", "--from", "../mine"}} {
		if code, _, _ := e.run(args(append([]string{"themes", "new"}, bad...)...)...); code != 2 {
			t.Errorf("%v: exit %d", bad, code)
		}
	}
}

func TestWorkspaceThemeExports(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "one", "mine")
	if code, _, _ := e.run("vet", "guide", "--workspace", ws, "--config", e.config); code != 1 {
		t.Fatalf("before the theme exists the name is unknown-theme: exit %d", code)
	}
	e.run("themes", "new", "--name", "mine", "--from", "smit-default", "--workspace", ws, "--config", e.config)
	out := filepath.Join(e.work, "out")
	if code, so, se := e.run("export", "guide", "--format", "pdf", "--out", out, "--workspace", ws, "--config", e.config); code != 0 {
		t.Fatalf("export with a workspace theme: %d\n%s%s", code, so, se)
	}
	if code, so, _ := e.run("vet", "guide", "--workspace", ws, "--config", e.config); code != 0 {
		t.Errorf("vet: %d %s", code, so)
	}
}

func TestWorkspaceThemeReplacesTheBuiltInAndIsVetted(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "one", "smit-default")
	put(t, filepath.Join(ws, "themes", "smit-default", "template.typ"), "#let conf(s, body) = { let x = read(\"/etc/passwd\")\n body }\n")
	code, out, _ := e.run("vet", "guide", "--workspace", ws, "--config", e.config)
	if code != 1 || !strings.Contains(out, "unsafe-code") || !strings.Contains(out, "themes/smit-default/template.typ") || !strings.Contains(out, "read()") {
		t.Errorf("vet: %d %s", code, out)
	}
	o := filepath.Join(e.work, "out")
	if code, _, se := e.run("export", "guide", "--format", "pdf", "--out", o, "--workspace", ws, "--config", e.config); code != 1 || !strings.Contains(se, "unsafe-code") {
		t.Errorf("export: %d %s", code, se)
	}
	if _, err := os.Stat(filepath.Join(o, "guide")); err == nil {
		t.Error("export wrote files for an unsafe theme")
	}
}

func TestWorkspaceThemeMissingFileIsUnknownTheme(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "one", "pdfonly")
	put(t, filepath.Join(ws, "themes", "pdfonly", "template.typ"), "#let conf(s, body) = body\n")
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json"), `{"title": "G", "theme": "pdfonly", "formats": {"html": {}}}`)
	code, out, _ := e.run("vet", "guide", "--workspace", ws, "--config", e.config)
	if code != 1 || !strings.Contains(out, "unknown-theme") || !strings.Contains(out, "style.css") {
		t.Errorf("%d %s", code, out)
	}
}

func TestListThemes(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "one", "mine")
	e.run("themes", "new", "--name", "mine", "--from", "smit-default", "--workspace", ws, "--config", e.config)
	put(t, filepath.Join(ws, "themes", "smit-default", "template.typ"), "#let conf(s, body) = body\n")
	put(t, filepath.Join(ws, "themes", "smit-default", "style.css"), "")
	code, out, errOut := e.run("themes", "list", "--config", e.config)
	if code != 0 || strings.Contains(out, "---") || strings.Contains(out, "mine") ||
		!strings.Contains(out, "smit-default  built-in  pdf, png, svg, html, docx, pptx, epub, md, adoc, txt  (template.typ, style.css, reference.docx, reference.pptx)") ||
		!strings.Contains(out, "smit-card  built-in  pdf, png, svg, html, epub, md, adoc, txt  (template.typ, style.css)") {
		t.Fatalf("built-ins: %d\n%s%s", code, out, errOut)
	}
	_, out, _ = e.run("themes", "list", "--workspace", "one", "--config", e.config)
	i := strings.Index(out, "\n\n---\n\n== workspace one\n")
	if i < 0 {
		t.Fatalf("no split:\n%s", out)
	}
	rest := out[i:]
	for _, w := range []string{"smit-default (replaces the built-in)  themes/smit-default/  pdf, png, svg, html, epub, md, adoc, txt  (template.typ, style.css)\n    used by: no doc", "mine  themes/mine/  pdf, png, svg, html, docx, pptx, epub, md, adoc, txt  (template.typ, style.css, reference.docx, reference.pptx)\n    used by: guide/v1"} {
		if !strings.Contains(rest, w) {
			t.Errorf("workspace block lacks %q:\n%s", w, rest)
		}
	}
	_, js, _ := e.run("themes", "list", "--workspace", "one", "--json", "--config", e.config)
	var got struct {
		BuiltIn    []map[string]any
		Workspaces []struct {
			Name  string
			Items []struct {
				Name            string
				Formats, Files  []string
				ReplacesBuiltIn bool
				UsedBy          []string
			}
		}
	}
	if err := json.Unmarshal([]byte(js), &got); err != nil || len(got.BuiltIn) != 6 || len(got.Workspaces) != 1 || len(got.Workspaces[0].Items) != 2 {
		t.Fatalf("json: %v %s", err, js)
	}
	if d := got.Workspaces[0].Items[1]; d.Name != "smit-default" || !d.ReplacesBuiltIn || strings.Join(d.Formats, ",") != "pdf,png,svg,html,epub,md,adoc,txt" {
		t.Errorf("default: %+v", d)
	}
	ws2 := themeWorkspace(t, e, "zeta", "smit-default")
	_ = ws2
	_, all, _ := e.run("themes", "list", "--all-workspaces", "--config", e.config)
	if strings.Index(all, "== workspace one") < 0 || strings.Index(all, "== workspace zeta") < strings.Index(all, "== workspace one") || strings.Count(all, "\n---\n") != 2 {
		t.Errorf("all-workspaces:\n%s", all)
	}
	if code, _, se := e.run("themes", "list", "--all-workspaces", "--workspace", "one", "--config", e.config); code != 2 || !strings.Contains(se, "cannot be used together") {
		t.Errorf("conflict: %d %s", code, se)
	}
}

func TestThemesDirIsASettingAndExportRefusesIt(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "one", "smit-default")
	put(t, filepath.Join(ws, "work.smit.json"), `{"themesDir": "looks"}`)
	e.run("themes", "new", "--name", "mine", "--from", "smit-default", "--workspace", ws, "--config", e.config)
	if _, err := os.Stat(filepath.Join(ws, "looks", "mine", "template.typ")); err != nil {
		t.Errorf("themes new ignores themesDir: %v", err)
	}
	if code, _, se := e.run("export", "guide", "--out", filepath.Join(ws, "looks"), "--workspace", ws, "--config", e.config); code == 0 || !strings.Contains(se, "export folder") {
		t.Errorf("export into themesDir: %d %s", code, se)
	}
}

// The formats a theme makes come from one function: themes list, the themes page, preview's refusal
// and the export skill all say what settings.ThemeFormats says for the built-in themes.
func TestThemeFormatsAreOneRule(t *testing.T) {
	e := newEnv(t)
	themes, _ := (tools.Home{Env: testutil.Env(t, e.home)}).FindItem("themes")
	dirs, _ := os.ReadDir(themes)
	skill, _ := skills.Find("export")
	out := t.TempDir()
	e.run("gendocs", "--out", out)
	page, _ := os.ReadFile(filepath.Join(out, "themes.md"))
	_, list, _ := e.run("themes", "list")
	n := 0
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		n++
		f := settings.ThemeFormats(filepath.Join(themes, d.Name()))
		if len(f) == 0 {
			t.Fatalf("%s makes no format", d.Name())
		}
		if want := d.Name() + "  built-in  " + strings.Join(f, ", ") + "  ("; !strings.Contains(list, want) {
			t.Errorf("themes list lacks %q:\n%s", want, list)
		}
		if want := "\n## " + d.Name() + "\n\nMakes: " + manual.FormatList(f) + ".\n"; !strings.Contains(string(page), want) {
			t.Errorf("themes.md lacks %q", want)
		}
		if want := "`" + d.Name() + "` makes " + manual.FormatList(f); !strings.Contains(skill.Text, want) {
			t.Errorf("the export skill lacks %q", want)
		}
	}
	if n < 6 {
		t.Fatalf("%d themes", n)
	}
	if strings.Contains(skill.Text, "PDF only") {
		t.Error("the export skill still says PDF only")
	}
}

// Preview refuses a theme that has no style.css and says which formats it makes.
func TestPreviewRefusesAThemeWithoutHTML(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := filepath.Join(e.work, "ws")
	e.run("workspaces", "new", ws, "--name", "w", "--config", e.config)
	e.run("themes", "new", "--name", "nohtml", "--from", "smit-default", "--workspace", ws, "--config", e.config)
	if err := os.Remove(filepath.Join(ws, "themes", "nohtml", "style.css")); err != nil {
		t.Fatal(err)
	}
	e.run("docs", "new", "d", "--as", "v1", "--workspace", ws, "--config", e.config)
	put(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.smit.json"), `{"title": "D", "theme": "nohtml"}`)
	code, _, se := e.run("preview", "d", "--workspace", ws, "--config", e.config)
	if code != 2 || !strings.Contains(se, "no style.css") || !strings.Contains(se, "pdf, png, svg, docx, pptx, md, adoc, txt") {
		t.Errorf("preview: %d %s", code, se)
	}
}

func TestThemesFontsList(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := themeWorkspace(t, e, "w", "mine")
	if code, _, se := e.run("themes", "new", "--name", "mine", "--from", "smit-default", "--workspace", ws, "--config", e.config); code != 0 {
		t.Fatal(se)
	}
	tmpl := filepath.Join(ws, "themes", "mine", "template.typ")
	b, _ := os.ReadFile(tmpl)
	put(t, tmpl, strings.Replace(string(b), `font: ("Libertinus Serif", "DejaVu Sans Mono")`, `font: ("Libertinus Serif", "Nonexistent Fontface")`, 1))
	code, out, se := e.run("themes", "fonts", "list", "--config", e.config)
	if code != 0 || !strings.Contains(out, "Libertinus Serif  themes: smit-booklet, smit-brochure, smit-card, smit-default, smit-program, smit-slides  built into Typst\n") || !strings.Contains(out, "DejaVu Sans Mono  themes: smit-booklet, smit-brochure, smit-card, smit-default, smit-program, smit-slides  built into Typst\n") || strings.Contains(out, "---") {
		t.Errorf("built-ins: %d %q %s", code, out, se)
	}
	code, out, se = e.run("themes", "fonts", "list", "--workspace", ws, "--config", e.config)
	i := strings.Index(out, "\n---\n")
	if code != 0 || i < 0 || !strings.Contains(out[i:], "== workspace w\n") || !strings.Contains(out[i:], "Nonexistent Fontface  themes: mine  not found\n") || !strings.Contains(out[i:], "Libertinus Serif  themes: mine  built into Typst\n") {
		t.Errorf("workspace: %d %q %s", code, out, se)
	}
	code, out, _ = e.run("themes", "fonts", "list", "--workspace", ws, "--json", "--config", e.config)
	var got struct {
		BuiltIn    []map[string]any        `json:"builtIn"`
		Workspaces []struct{ Name string } `json:"workspaces"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || len(got.BuiltIn) < 2 || len(got.Workspaces) != 1 {
		t.Errorf("json: %v %s", err, out)
	}
}

// The list shows the user's fonts, the basic set and a workspace's own file, and with --computer the fonts
// of this computer after them, none of them twice.
func TestThemesFontsListShowsEveryPlace(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := themeWorkspace(t, e, "w", "smit-default")
	// a name as the font writes it, two bytes a letter
	name := func(s string) string { return "\x00" + strings.Join(strings.Split(s, ""), "\x00") }
	put(t, filepath.Join(ws, "fonts", "own.ttf"), strings.NewReplacer(name("Go Mono"), name("Go Mine"), "Go Mono", "Go Mine").Replace(string(gomono.TTF)))
	code, out, se := e.run("themes", "fonts", "list", "--workspace", ws, "--config", e.config)
	for _, want := range []string{"Go  your smitten fonts folder\n", "smit-modern  Inter  for most things  not downloaded: smitten install fonts smit-modern\n", "Go Mine  the workspace's fonts folder\n", "\nLato  for most things  not downloaded: smitten install fonts Lato\n"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("want %q: %d\n%s%s", want, code, out, se)
		}
	}
	if strings.Contains(out, "== this computer") {
		t.Errorf("the computer's fonts are listed unasked:\n%s", out)
	}
	_, out, _ = e.run("themes", "fonts", "list", "--computer", "--json", "--config", e.config)
	var got struct {
		BuiltIn  []struct{ Name string } `json:"builtIn"`
		Computer *[]string               `json:"computer"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Computer == nil {
		t.Fatalf("json: %v %s", err, out)
	}
	for _, d := range got.BuiltIn {
		if slices.Contains(*got.Computer, d.Name) {
			t.Errorf("%s is listed twice", d.Name)
		}
	}
	if _, out, _ = e.run("themes", "fonts", "list", "--computer", "--config", e.config); !strings.Contains(out, "\n== this computer\n"+strings.Join(*got.Computer, "\n")) {
		t.Errorf("text and json differ:\n%s", out)
	}
	if code, _, se := e.run("themes", "fonts", "list", "--computer", "--doc", "d", "--workspace", ws, "--config", e.config); code != 2 || !strings.Contains(se, "--computer") {
		t.Errorf("--doc with --computer: %d %s", code, se)
	}
}

func TestThemesColorsList(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "w", "mine")
	e.run("themes", "new", "--name", "mine", "--from", "smit-default", "--workspace", ws, "--config", e.config)
	tmpl := filepath.Join(ws, "themes", "mine", "template.typ")
	b, _ := os.ReadFile(tmpl)
	put(t, tmpl, string(b)+"\n#let brand = colors.at(\"brand\", default: none)\n")
	code, out, se := e.run("themes", "colors", "list", "--config", e.config)
	for _, want := range []string{
		"accent  default none  themes: smit-booklet, smit-brochure, smit-card, smit-default, smit-program, smit-slides  manuscript can change it: yes (colors.accent in manuscript.smit.json)\n",
		"note  default #cccccc  themes: smit-default  manuscript can change it: yes (colors.note in manuscript.smit.json)\n",
		"tableRule  default #e2e2e2  themes: smit-default  manuscript can change it: yes (colors.tableRule in manuscript.smit.json)\n",
	} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("want %q:\n%d %s%s", want, code, out, se)
		}
	}
	_, out, _ = e.run("themes", "colors", "list", "--workspace", ws, "--config", e.config)
	if !strings.Contains(out, "brand  default none  themes: mine  manuscript can change it: no (only the theme sets it)\n") {
		t.Errorf("workspace color:\n%s", out)
	}
}

func TestThemesFontsAndColorsNeedList(t *testing.T) {
	e := newEnv(t)
	for _, n := range []string{"fonts", "colors"} {
		code, out, se := e.run("themes", n)
		if code != 2 || out != "" || !strings.Contains(se, "smitten themes "+n+" list") {
			t.Errorf("themes %s: %d %q %q", n, code, out, se)
		}
		if code, _, se := e.run("themes", n, "nope"); code != 2 || !strings.Contains(se, "smitten themes "+n+" list") {
			t.Errorf("themes %s nope: %d %q", n, code, se)
		}
	}
}
