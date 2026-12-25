package smitten

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	gendocs "smitten/cmd/smitten/gendocs"
	"smitten/internal/testutil"
)

// Every --json output is one JSON document with a fixed shape, written in
// docs/commands.md. This file pins the top-level keys of each command that has --json (an object:
// its own keys; an array: the keys of its first row) and checks that the JSON: line each command
// carries in commands.md says the same.
//
// Commands that print data and have no --json, each for a reason:
//   - compare: prints JSON already, with no flag (it is its only output).
//   - preview: prints a file URL and a path for a person to open, not data to parse.
//   - open: prints the command for each file.
//   - docs new, assets new, image add, image update, image remove, themes headers new, themes
//     footers new, themes colors new, workspaces new, qr encode: each prints one path (or nothing)
//     after it writes a file.
//   - roles new, themes new: a copy prints its path as text;
//     --json shapes only the stop with no --from, which lists the donors (exit 2).
//   - install agent: it asks a question and prints the path it wrote.
//   - export: prints the paths it wrote, one per line, while it works.
//   - extract: prints the folder it wrote; the data is the extract.json file there.
//   - man, <topic> man, man show, skills show, syntax show, syntax templates show, config show,
//     vet rules show: they print source or prose text, which is the content, not data about it.
//   - gendocs without --check: prints the files it wrote.
//
// A row's keys are those of the fixture. A key a command leaves out when it does not apply (a
// picture with no caption, a doc with no date) is in the table only if the first row has it.
type schemaCase struct {
	name  string   // the command, as commands.md names it
	args  []string // the arguments after the command words, --json included
	array bool     // the JSON is an array (the keys are those of the first row)
	keys  []string // the sorted top-level keys
	code  int      // the exit code on the fixture
}

// schemaFixture is one workspace with what each command needs a row for: a doc with a date, an
// export, a picture with an entry, a QR code, a reviewer and a proofreader the version
// uses, a leftover tidy would remove, and the book's own review runs and iteration round.
type schemaFixture struct {
	e      *env
	ws     string
	qrPNG  string
	docs   string // an empty folder for gendocs --out
	inWS   func(a ...string) []string
	config []string
	// the book's own review run and iteration round, copied into guide v1: the run folder's name,
	// the round file's name, a findings file of that run and the reviewer it names
	run      string
	round    string
	saveFile string
	reviewer string
}

func newSchemaFixture(t *testing.T) *schemaFixture {
	t.Helper()
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	g := filepath.Join(ws, "documents", "guide")
	writePNG(t, filepath.Join(g, "v1", "assets", "cat.png"), 3, 2)
	put(t, filepath.Join(g, "v1", "manuscript.smit.json"), `{"title":"G","date":"2026-01-01","reviewers":["parent","crew"],"proofreaders":{"update":"gu"},"assets":[{"alias":"local","path":"assets"}],"links":{"site":"https://example.org/a"}}`)
	put(t, filepath.Join(ws, "roles", "parent.json"), reviewerJSON)
	put(t, filepath.Join(ws, "roles", "crew.json"), `{"type": "reviewer", "description": "d", "members": [{"reviewer": "parent", "weight": 1}]}`)
	put(t, filepath.Join(ws, "roles", "gu.json"), strings.Replace(proofreaderJSON, "KIND", "update", 1))
	put(t, filepath.Join(ws, "exports", "guide", "v1", "guide.pdf"), "x")
	put(t, filepath.Join(g, ".smit-tmp-left"), "x")
	png := filepath.Join(e.work, "qr.png")
	if code, _, se := e.run("qr", "encode", "https://example.org/decode", "--out", png, "--config", e.config); code != 0 {
		t.Fatal(se)
	}
	f := &schemaFixture{e: e, ws: ws, qrPNG: png, docs: t.TempDir(), config: []string{"--config", e.config}}
	f.inWS = func(a ...string) []string { return append(a, "--workspace", ws, "--config", e.config, "--json") }
	// The Clawd book's sample review runs and round, copied in whole so the review cases name a
	// run and a file the fixture really holds instead of one invented here.
	book := filepath.Join(testutil.Root(), "testdata", "journal")
	testutil.CopyDir(t, filepath.Join(book, "reviews"), filepath.Join(g, "v1", "reviews"))
	testutil.CopyDir(t, filepath.Join(book, "iterations"), filepath.Join(g, "v1", "iterations"))
	f.run = firstName(filepath.Join(g, "v1", "reviews"), true)
	f.round = firstName(filepath.Join(g, "v1", "iterations"), false)
	f.saveFile, f.reviewer = findingsOf(filepath.Join(g, "v1", "reviews", f.run))
	return f
}

// firstName is the first entry of a folder by name: the oldest run folder or round file, which is
// the one the book's files give. It is "" when the folder is missing or holds nothing.
func firstName(dir string, wantDir bool) string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range ents {
		if e.IsDir() == wantDir {
			return e.Name()
		}
	}
	return ""
}

// findingsOf reads the reviewer a run's first findings file names, so reviews save can be given the
// name the file itself holds.
func findingsOf(runDir string) (string, string) {
	name := firstName(runDir, false)
	if name == "" {
		return "", ""
	}
	b, err := os.ReadFile(filepath.Join(runDir, name))
	if err != nil {
		return "", ""
	}
	var head struct {
		Reviewer string `json:"reviewer"`
	}
	if err := json.Unmarshal(b, &head); err != nil {
		return "", ""
	}
	return filepath.Join(runDir, name), head.Reviewer
}

func schemaCases(f *schemaFixture) []schemaCase {
	in := f.inWS
	return []schemaCase{
		{"search", in("search", "Hello"), false, []string{"hits", "total"}, 0},
		{"docs list", in("docs", "list"), true, []string{"current", "date", "doc", "exports", "formats", "title", "version"}, 0},
		{"assets list", in("assets", "list"), true, []string{"alias", "entries", "folder", "images", "tier"}, 0},
		{"roles list", in("roles", "list"), false, []string{"builtIn", "workspaces"}, 0},
		{"roles show", in("roles", "show", "crew"), false, []string{"name", "tiers", "tree", "usedBy"}, 0},
		{"roles weights", []string{"roles", "weights", "--json"}, true, []string{"means", "models", "weight"}, 0},
		{"themes list", in("themes", "list"), false, []string{"builtIn", "workspaces"}, 0},
		{"themes show", in("themes", "show", "smit-default"), false, []string{"name", "tiers", "usedBy"}, 0},
		{"themes fonts list", in("themes", "fonts", "list", "--computer"), false, []string{"basic", "builtIn", "computer", "extra", "workspaces"}, 0},
		{"themes colors list", in("themes", "colors", "list"), false, []string{"builtIn", "workspaces"}, 0},
		{"themes headers list", in("themes", "headers", "list"), false, []string{"builtIn", "workspaces"}, 0},
		{"themes footers list", in("themes", "footers", "list"), false, []string{"builtIn", "workspaces"}, 0},
		{"roles new", in("roles", "new", "--name", "x"), false, []string{"donors", "error"}, 2},
		{"themes new", in("themes", "new", "--name", "x"), false, []string{"donors", "error"}, 2},
		{"workspaces list", []string{"workspaces", "list", "--json", "--config", f.e.config}, false, []string{"default", "workspaces"}, 0},
		{"workspaces show", []string{"workspaces", "show", f.ws, "--json", "--config", f.e.config}, false, []string{"docs", "workspace"}, 0},
		{"open list", []string{"open", "list", "--json"}, true, []string{"command", "opens", "system"}, 0},
		{"export formats list", []string{"export", "formats", "list", "--json"}, true, []string{"format", "program", "themeFile", "themes"}, 0},
		{"vet rules list", []string{"vet", "rules", "list", "--json"}, true, []string{"name", "summary"}, 0},
		{"config", in("config"), false, []string{"docs", "feedback", "levels", "outDir", "rolesDir", "settings", "srcDir", "themesDir", "userConfig", "workspace"}, 0},
		{"config list", []string{"config", "list", "--json"}, true, []string{"name", "summary"}, 0},
		{"syntax list", []string{"syntax", "list", "--json"}, true, []string{"branch", "name", "summary", "type"}, 0},
		{"syntax find", []string{"syntax", "find", "table", "--json"}, true, []string{"branch", "name", "summary", "type"}, 0},
		{"syntax templates list", []string{"syntax", "templates", "list", "--json"}, true, []string{"bare", "kind", "license", "lines", "name", "source", "theme", "version"}, 0},
		{"skills list", []string{"skills", "list", "--json"}, true, []string{"description", "name"}, 0},
		{"install deps", []string{"install", "deps", "--json"}, false, []string{"pairs", "tools"}, 0},
		{"man list", []string{"man", "list", "--json"}, true, []string{"summary", "topic"}, 0},
		{"image list", in("image", "list"), true, []string{"alias", "alt", "caption", "doc", "entry", "file", "source", "version"}, 0},
		{"image show", in("image", "show", "local/cat.png", "--doc", "guide/v1"), false, []string{"alias", "bytes", "entry", "file", "format", "height", "path", "width"}, 0},
		{"qr list", in("qr", "list"), true, []string{"doc", "file", "line", "name", "url", "version"}, 0},
		{"reviews list", in("reviews", "list"), true, []string{"closed", "doc", "findings", "run", "version"}, 0},
		{"reviews show", in("reviews", "show", "guide", "v1", f.run), false, []string{"checkoff", "closed", "closedOn", "doc", "errors", "reviewers", "run", "version"}, 0},
		{"iterations list", in("iterations", "list"), true, []string{"clean", "doc", "file", "round", "version"}, 0},
		{"iterations show", in("iterations", "show", "guide", "v1", f.round), false, []string{"doc", "errors", "file", "round", "version"}, 0},
		{"version", []string{"version", "--json"}, false, []string{"arch", "buildTime", "os", "pandoc", "smitten", "typst"}, 0},
		{"tidy", []string{"tidy", "--dry-run", "--json", "--workspace", f.ws, "--config", f.e.config}, false, []string{"dryRun", "paths"}, 0},
		{"gendocs", []string{"gendocs", "--check", "--json", "--out", f.docs}, false, []string{"differ", "missing", "ok"}, 0},
		{"qr decode", []string{"qr", "decode", f.qrPNG, "--json"}, false, []string{"link"}, 0},
		// the four that write, last so no case above reads a file they changed
		{"reviews close", in("reviews", "close", "guide", "v1", f.run), false, []string{"closed", "closedOn", "doc", "path", "run", "version"}, 0},
		{"reviews reopen", in("reviews", "reopen", "guide", "v1", f.run), false, []string{"closed", "closedOn", "doc", "path", "run", "version"}, 0},
		{"reviews save", in("reviews", "save", "guide", "v1", "--reviewer", f.reviewer, "--file", f.saveFile, "--run", f.run), false, []string{"file", "path", "reviewer", "run"}, 0},
		{"iterations save", in("iterations", "save", "guide", "v1", "--file", filepath.Join(f.ws, "documents", "guide", "v1", "iterations", f.round), "--run", "another-round"), false, []string{"file", "path"}, 0},
	}
}

// oneDocument decodes out as exactly one JSON value with nothing after it.
func oneDocument(t *testing.T, name, out string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(out))
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("%s: stdout is not JSON: %v\n%s", name, err, out)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		t.Fatalf("%s: stdout holds more than one JSON document:\n%s", name, out)
	}
	return v
}

func sortedKeys(m map[string]any) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// shapeKeys reads the top-level keys out of a JSONShape: "{a, b}", "array of {a, b}" or a shape
// with a nested object, "{a, p: {x, y}}" (the keys are a and p).
func shapeKeys(shape string) []string {
	s := strings.TrimPrefix(shape, "array of ")
	s = strings.TrimSuffix(strings.TrimPrefix(s, "{"), "}")
	var keys []string
	depth, start := 0, 0
	add := func(item string) {
		item = strings.TrimSpace(item)
		if i := strings.IndexAny(item, " {:"); i >= 0 {
			item = item[:i]
		}
		keys = append(keys, item)
	}
	for i, r := range s {
		switch r {
		case '{':
			depth++
		case '}':
			depth--
		case ',':
			if depth == 0 {
				add(s[start:i])
				start = i + 1
			}
		}
	}
	add(s[start:])
	sort.Strings(keys)
	return keys
}

func TestJSONOutputKeepsOneShape(t *testing.T) {
	testutil.RequireTools(t)
	f := newSchemaFixture(t)
	// gendocs --check needs the pages written first, so the fixture is the clean case
	if code, _, se := f.e.run("gendocs", "--out", f.docs, "--config", f.e.config); code != 0 {
		t.Fatal(se)
	}
	for _, c := range schemaCases(f) {
		t.Run(c.name, func(t *testing.T) {
			code, out, se := f.e.run(c.args...)
			if code != c.code || se != "" {
				t.Fatalf("exit %d, want %d\nstderr: %q\nstdout: %.300s", code, c.code, se, out)
			}
			v := oneDocument(t, c.name, out)
			var obj map[string]any
			if c.array {
				rows, ok := v.([]any)
				if !ok || len(rows) == 0 {
					t.Fatalf("want a JSON array with a row, got %.200s", out)
				}
				obj, _ = rows[0].(map[string]any)
			} else {
				obj, _ = v.(map[string]any)
			}
			if obj == nil {
				t.Fatalf("no object to read keys from: %.200s", out)
			}
			if got := sortedKeys(obj); !reflect.DeepEqual(got, c.keys) {
				t.Errorf("keys of %s changed:\n got %v\nwant %v", c.name, got, c.keys)
			}
		})
	}
}

// vet's JSON varies with the doc; a clean doc pins its keys.
func TestVetJSONKeysOnACleanDoc(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	if code, _, se := e.run("workspaces", "new", ws, "--name", "mine", "--config", e.config); code != 0 {
		t.Fatal(se)
	}
	if code, _, se := e.run("docs", "new", "first", "--as", "v1", "--workspace", ws, "--config", e.config); code != 0 {
		t.Fatal(se)
	}
	code, out, se := e.run("vet", "first", "--json", "--workspace", ws, "--config", e.config)
	if code != 0 || se != "" {
		t.Fatalf("exit %d: %q", code, se)
	}
	obj, _ := oneDocument(t, "vet", out).(map[string]any)
	want := []string{"context", "contextHash", "doc", "errors", "feedback", "ok", "reviewers", "version", "warnings"}
	if got := sortedKeys(obj); !reflect.DeepEqual(got, want) {
		t.Errorf("keys of vet changed:\n got %v\nwant %v", got, want)
	}
}

// Every command with a --json flag carries a JSONShape that names the keys the table above pins,
// and commands.md prints it as a "JSON:" line under that command.
func TestEveryJSONCommandCarriesItsShape(t *testing.T) {
	f := newSchemaFixture(t)
	pinned := map[string][]string{"vet": {"context", "contextHash", "doc", "errors", "feedback", "ok", "reviewers", "version", "warnings"}}
	arrays := map[string]bool{}
	for _, c := range schemaCases(f) {
		pinned[c.name] = c.keys
		arrays[c.name] = c.array
	}
	page, err := os.ReadFile(filepath.Join(testutil.Root(), "docs", "commands.md"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, e := range gendocs.Commands() {
		hasJSON := false
		for _, fl := range e.Flags {
			hasJSON = hasJSON || fl.Name == "json"
		}
		if !hasJSON {
			if e.JSONShape != "" {
				t.Errorf("%s has a JSONShape but no --json flag", e.Name)
			}
			continue
		}
		seen[e.Name] = true
		want, ok := pinned[e.Name]
		if !ok {
			t.Errorf("%s has --json but no row in the schema table", e.Name)
			continue
		}
		if e.JSONShape == "" {
			t.Errorf("%s has --json but no JSONShape", e.Name)
			continue
		}
		if got := shapeKeys(e.JSONShape); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: JSONShape %q names %v, the table pins %v", e.Name, e.JSONShape, got, want)
		}
		if isArray := strings.HasPrefix(e.JSONShape, "array of "); e.Name != "vet" && isArray != arrays[e.Name] {
			t.Errorf("%s: JSONShape %q disagrees with the table about an array", e.Name, e.JSONShape)
		}
		if !strings.Contains(string(page), "\n### "+e.Name+"\n") || !strings.Contains(string(page), "\nJSON: "+e.JSONShape+"\n") {
			t.Errorf("docs/commands.md has no \"JSON: %s\" line for %s", e.JSONShape, e.Name)
		}
	}
	for n := range pinned {
		if !seen[n] {
			t.Errorf("the table pins %s, which has no --json flag", n)
		}
	}
}

func TestShapeKeysReadsNestedShapes(t *testing.T) {
	for shape, want := range map[string][]string{
		"{b, a}":          {"a", "b"},
		"array of {x, y}": {"x", "y"},
		"{smitten, pandoc: {version, path}, typst: {version, path}}": {"pandoc", "smitten", "typst"},
		"{w, docs: array of {a, b}}":                                 {"docs", "w"},
	} {
		if got := shapeKeys(shape); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", shape, got, want)
		}
	}
}

// decodeInto reads the one JSON document of out into v.
func decodeInto(t *testing.T, out string, v any) {
	t.Helper()
	oneDocument(t, "output", out)
	if err := json.Unmarshal([]byte(out), v); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspacesShowJSONHoldsTheTreeAsFields(t *testing.T) {
	e := newEnv(t)
	ws := showFixture(t, e)
	type doc struct {
		Doc, Current string
		Versions     []string
	}
	var got struct {
		Workspace string
		Docs      []doc
	}
	code, out, se := e.run("workspaces", "show", ws, "--json", "--config", e.config)
	if code != 0 || se != "" {
		t.Fatalf("%d %s", code, se)
	}
	decodeInto(t, out, &got)
	want := []doc{{"card", "v2", []string{"v2"}}, {"guide", "v1", []string{"v1", "v1.1", "v2", "v10"}}}
	if got.Workspace != "ws" || !reflect.DeepEqual(got.Docs, want) {
		t.Errorf("%+v, want ws and %+v", got, want)
	}
	_, out, _ = e.run("workspaces", "show", ws, "--current", "--json", "--config", e.config)
	decodeInto(t, out, &got)
	if !reflect.DeepEqual(got.Docs[1].Versions, []string{"v1"}) {
		t.Errorf("--current: %+v", got.Docs)
	}
}

func TestVersionJSON(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	var got struct {
		Smitten  string
		OS, Arch string
		Pandoc   struct{ Version, Path, Lowest, Status string }
		Typst    struct{ Version, Path, Lowest, Status string }
	}
	code, out, se := e.run("version", "--json")
	if code != 0 || se != "" {
		t.Fatalf("%d %s", code, se)
	}
	decodeInto(t, out, &got)
	if got.Smitten == "" || got.OS == "" || got.Arch == "" || got.Pandoc.Status != "ok" || got.Typst.Status != "ok" || got.Pandoc.Version == "" || !filepath.IsAbs(got.Typst.Path) {
		t.Errorf("%+v", got)
	}
	if code, _, se := e.run("version", "extra"); code != 2 || se == "" {
		t.Errorf("an argument: %d %q", code, se)
	}
}

func TestTidyJSONListsPathsAndDryRunRemovesNothing(t *testing.T) {
	f := newSchemaFixture(t)
	left := filepath.Join(f.ws, "documents", "guide", ".smit-tmp-left")
	var got struct {
		DryRun bool
		Paths  []string
	}
	args := []string{"tidy", "--json", "--workspace", f.ws, "--config", f.e.config}
	code, out, _ := f.e.run(append(args, "--dry-run")...)
	decodeInto(t, out, &got)
	if _, err := os.Stat(left); code != 0 || !got.DryRun || !reflect.DeepEqual(got.Paths, []string{left}) || err != nil {
		t.Errorf("dry run: %d %+v %v", code, got, err)
	}
	code, out, _ = f.e.run(args...)
	decodeInto(t, out, &got)
	if _, err := os.Stat(left); code != 0 || got.DryRun || !reflect.DeepEqual(got.Paths, []string{left}) || !os.IsNotExist(err) {
		t.Errorf("tidy: %d %+v %v", code, got, err)
	}
	code, out, _ = f.e.run(args...)
	if code != 0 || out != "{\"dryRun\":false,\"paths\":[]}\n" {
		t.Errorf("nothing left: %d %q", code, out)
	}
}

func TestGendocsCheckJSONNamesWhatDiffersAndKeepsTheExitCode(t *testing.T) {
	testutil.RequireTools(t)
	f := newSchemaFixture(t)
	run := func(a ...string) (int, string) {
		code, out, _ := f.e.run(append([]string{"gendocs"}, a...)...)
		return code, out
	}
	if code, _ := run("--out", f.docs); code != 0 {
		t.Fatal(code)
	}
	var got struct {
		OK              bool
		Differ, Missing []string
	}
	code, out := run("--check", "--json", "--out", f.docs)
	decodeInto(t, out, &got)
	if code != 0 || !got.OK || len(got.Differ)+len(got.Missing) != 0 || !strings.Contains(out, `"differ":[]`) {
		t.Errorf("clean: %d %s", code, out)
	}
	put(t, filepath.Join(f.docs, "rules.md"), "changed")
	if err := os.Remove(filepath.Join(f.docs, "themes.md")); err != nil {
		t.Fatal(err)
	}
	code, out = run("--check", "--json", "--out", f.docs)
	text := func() string { _, o := run("--check", "--out", f.docs); return o }()
	decodeInto(t, out, &got)
	if code != 1 || got.OK || !reflect.DeepEqual(got.Differ, []string{"rules.md"}) || !reflect.DeepEqual(got.Missing, []string{"themes.md"}) {
		t.Errorf("dirty: %d %s", code, out)
	}
	if text != "differs rules.md\nmissing themes.md\n" {
		t.Errorf("the text form changed: %q", text)
	}
	if code, out := run("--json", "--out", f.docs); code != 2 || out != "" {
		t.Errorf("--json without --check: %d %q", code, out)
	}
}

func TestQRDecodeJSONHoldsTheLink(t *testing.T) {
	f := newSchemaFixture(t)
	var got struct{ Link string }
	code, out, _ := f.e.run("qr", "decode", f.qrPNG, "--json")
	decodeInto(t, out, &got)
	if code != 0 || got.Link != "https://example.org/decode" {
		t.Errorf("%d %q", code, out)
	}
	if code, out, se := f.e.run("qr", "decode", filepath.Join(f.e.work, "none.png"), "--json"); code != 2 || out != "" || se == "" {
		t.Errorf("a missing file: %d %q %q", code, out, se)
	}
}
