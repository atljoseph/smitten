package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"smitten/internal/pagetext"
	"smitten/internal/rules"
)

func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func ruleSet(fs []rules.Finding) map[string]bool {
	m := map[string]bool{}
	for _, f := range fs {
		m[f.Rule] = true
	}
	return m
}

func TestCascadeKeysReplaceOneByOne(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "ws.json"), `{"page":{"footer":"F"},"formats":{"pdf":{"papersize":"us-letter"}}}`)
	write(t, filepath.Join(dir, "ms.json"), `{"title":"T","page":{"header":"H"},"formats":{"html":{}},"theme":"x"}`)
	b, _ := ReadBytes([]byte(`{"theme":"smit-default","formats":{"pdf":{}}}`), BuiltIn, "b", "")
	ws, f1 := Read(filepath.Join(dir, "ws.json"), Workspace, "ws")
	ms, f2 := Read(filepath.Join(dir, "ms.json"), Manuscript, "ms")
	if len(f1)+len(f2) != 0 {
		t.Fatal(f1, f2)
	}
	s := Merge(b, nil, ws, nil, ms)
	if s.Theme != "x" {
		t.Fatalf("%+v", s)
	}
	if s.Page.Header.Value != "H" || s.Page.Footer.Value != "F" {
		t.Fatal("a manuscript that sets page.header keeps the workspace's page.footer")
	}
	if got := s.FormatNames(); len(got) != 2 || got[0] != "pdf" || got[1] != "html" {
		t.Fatalf("levels add format keys: %v", got)
	}
	if s.Formats["pdf"]["papersize"] != "us-letter" {
		t.Fatal("pdf values from the workspace")
	}
}

func TestFindingsFromBadFiles(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		body  string
		level Level
		rule  string
	}{
		{`{"theme":`, Workspace, rules.BadJSON},
		{`{"nope":1}`, Workspace, rules.UnknownField},
		{`{"title":"x"}`, Workspace, rules.UnknownField}, // title is a manuscript field
		{`{"page":{"heder":"x"}}`, Workspace, rules.UnknownField},
		{`{"rounds":5}`, Workspace, rules.UnknownField}, // rounds is not a setting: the person says it in chat
		{`{"theme":5}`, Workspace, rules.BadOption},
		{`{"formats":{"gif":{}}}`, Workspace, rules.BadOption},
		{`{"page":{"skip":["last"]}}`, Workspace, rules.BadOption},
		{`{"page":{"footer":5}}`, Workspace, rules.BadOption},
		{`{"title":"T","colors":{"accent":"red"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"tableHeader":"#12345"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"shade":"#123456"}}`, Manuscript, rules.UnknownField},
		{`{"colors":{"accent":"red"}}`, Workspace, rules.BadOption},
		{`{"colors":{"named":{"Planning":"#123456"}}}`, Workspace, rules.BadOption},
		{`{"colors":{"shade":"#123456"}}`, Workspace, rules.UnknownField},
		{`{"title":"T","colors":{"tableRule":"grey"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"note":"#12345"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"codeFill":"#12345g"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"named":{"planning":"blue"}}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"named":{"Planning":"#123456"}}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"named":{"1st":"#123456"}}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"named":{"a b":"#123456"}}}`, Manuscript, rules.BadOption},
		{`{"title":"T","colors":{"named":["x"]}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"size":"4 cm"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"size":"big"}}`, Manuscript, rules.BadOption},
		{`{"text":{"size":"11"}}`, Workspace, rules.BadOption},
		{`{"text":{"size":"1.2em"}}`, Doc, rules.BadOption},
		{`{"title":"T","text":{"h1":"big"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","text":{"font":"Inter\"; x"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","text":{"font":""}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"size":"3"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"size":3}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelSize":"9 pt"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelSize":"big"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelSize":9}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelWrap":"yes"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelWidth":"wide"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelWidth":"6 cm"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelWidth":6}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelAlign":"right"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"labelAlign":true}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"captionSize":"big"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"captionWrap":"yes"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"captionWidth":"6 cm"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","qr":{"captionAlign":"right"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","image":{"captionSize":"big"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","image":{"captionWrap":1}}`, Manuscript, rules.BadOption},
		{`{"title":"T","image":{"captionWidth":"wide"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","image":{"captionAlign":"right"}}`, Manuscript, rules.BadOption},
		{`{"image":{"captionWidth":"6cm"}}`, Workspace, rules.UnknownField},
		{`{"qr":{"labelWidth":"6cm"}}`, Workspace, rules.UnknownField},
		{`{"qr":{"labelSize":"9pt"}}`, Workspace, rules.UnknownField},
		{`{"title":"T","qr":{"width":"3cm"}}`, Manuscript, rules.UnknownField},
		{`{"qr":{"size":"3cm"}}`, Workspace, rules.UnknownField}, // qr and image are manuscript-only
		{`{"qr":{"size":"3cm"}}`, Doc, rules.UnknownField},
		{`{"image":{"width":"12cm"}}`, Workspace, rules.UnknownField},
		{`{"title":"T","image":{"width":"wide"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","image":{"width":"12 cm"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","image":{"width":"%"}}`, Manuscript, rules.BadOption},
		{`{"title":"T","image":{"height":"12cm"}}`, Manuscript, rules.UnknownField},
	}
	for i, c := range cases {
		p := filepath.Join(dir, "f.json")
		write(t, p, c.body)
		_, fs := Read(p, c.level, "f.json")
		if !ruleSet(fs)[c.rule] {
			t.Errorf("case %d %s: want %s, got %v", i, c.body, c.rule, fs)
		}
	}
	p := filepath.Join(dir, "ok.json")
	write(t, p, `{"page":{"footer":false,"skip":["first","toc"]}}`)
	l, fs := Read(p, Workspace, "ok.json")
	if len(fs) != 0 || !l.Page.Footer.Off {
		t.Fatalf("%v %+v", fs, l)
	}
}

func TestColorsReadAndCascade(t *testing.T) {
	p := filepath.Join(t.TempDir(), "manuscript.smit.json")
	write(t, p, `{"title":"T","colors":{"accent":"#C0392B","tableHeader":"#d6eaf8"}}`)
	l, fs := Read(p, Manuscript, "manuscript.smit.json")
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	c := Merge(&Layer{}, l).Colors
	if c.Accent == nil || *c.Accent != "#C0392B" || c.TableHeader == nil || *c.TableHeader != "#d6eaf8" || c.TableHeaderText != nil {
		t.Errorf("%+v", c)
	}
	if m := Merge(&Layer{}).Colors; m.Accent != nil || m.TableRule != nil || m.Note != nil || m.CodeFill != nil || len(m.Named) != 0 {
		t.Error("no colors in the files must leave Colors empty")
	}
}

func TestThemeAndNamedColorsReadAndCascade(t *testing.T) {
	p := filepath.Join(t.TempDir(), "manuscript.smit.json")
	write(t, p, `{"title":"T","colors":{"tableRule":"#e2e2e2","note":"#CCCCCC","codeFill":"#f5f5f2","named":{"planning":"#1757ac","to-do-2":"#2e7d32"}}}`)
	l, fs := Read(p, Manuscript, "manuscript.smit.json")
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	c := Merge(&Layer{}, l).Colors
	if c.TableRule == nil || *c.TableRule != "#e2e2e2" || c.Note == nil || *c.Note != "#CCCCCC" || c.CodeFill == nil || *c.CodeFill != "#f5f5f2" {
		t.Errorf("%+v", c)
	}
	if len(c.Named) != 2 || c.Named["planning"] != "#1757ac" || c.Named["to-do-2"] != "#2e7d32" {
		t.Errorf("named: %+v", c.Named)
	}
}

func TestWorkspaceLookupOrder(t *testing.T) {
	root := t.TempDir()
	a, b, c := filepath.Join(root, "a"), filepath.Join(root, "b"), filepath.Join(root, "c")
	for _, d := range []string{a, b, c} {
		write(t, filepath.Join(d, "work.smit.json"), "{}")
	}
	inner := filepath.Join(a, "doc", "v1")
	os.MkdirAll(inner, 0o755)
	user := &Layer{Workspaces: map[string]string{"bee": b, "cee": c}, Default: "cee"}

	got, err := FindWorkspace("bee", user, inner, "")
	if err != nil || got != b {
		t.Fatalf("registered name wins: %s %v", got, err)
	}
	got, err = FindWorkspace(c, user, inner, "")
	if err != nil || got != c {
		t.Fatalf("folder path: %s %v", got, err)
	}
	got, err = FindWorkspace("", user, inner, "")
	if err != nil || got != a {
		t.Fatalf("walking up: %s %v", got, err)
	}
	got, err = FindWorkspace("", user, t.TempDir(), "")
	if err != nil || got != c {
		t.Fatalf("default: %s %v", got, err)
	}
	if _, err = FindWorkspace("", &Layer{Workspaces: map[string]string{}}, t.TempDir(), ""); err == nil {
		t.Fatal("no workspace is an error")
	}
	if _, ok := err.(*CouldNotRun); !ok {
		t.Fatalf("exit 2 type: %T", err)
	}
	if _, err = FindWorkspace("nowhere", user, inner, ""); err == nil {
		t.Fatal("missing --workspace is an error")
	}
}

func TestAliasesAndLookup(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "ws", "shared", "logos", "club.png"), "x")
	write(t, filepath.Join(root, "ws", "doc", "v1", "assets", "robot.png"), "x")
	ver := filepath.Join(root, "ws", "doc", "v1")
	ms := &Layer{Dir: ver, Label: "manuscript.smit.json", Assets: []Alias{{"local", "assets"}, {"logos", "../../shared/logos"}}}
	wsl := &Layer{Dir: filepath.Join(root, "ws"), Label: "../../work.smit.json", Assets: []Alias{{"logos", "shared/logos"}}}
	al, fs := Aliases("", "", ms, nil, wsl, nil)
	if len(fs) != 0 {
		t.Fatalf("same folder made absolute does not clash: %v", fs)
	}
	if p, st := FindImage("logos/club.png", al); st != rules.ImageOK || filepath.Base(p) != "club.png" {
		t.Fatalf("%s %v", p, st)
	}
	if _, st := FindImage("robot.png", al); st != rules.ImageOK {
		t.Fatal("bare name searched alias by alias")
	}
	if _, st := FindImage("Robot.png", al); st != rules.ImageNotFound {
		t.Fatal("letter case must match")
	}
	for src, want := range map[string]rules.ImageStatus{
		"https://x.org/a.png": rules.ImageWeb,
		"/etc/a.png":          rules.ImageAbsolute,
		"../a.png":            rules.ImageDotPath,
		"other/a.png":         rules.ImageNotAlias,
		"nothere.png":         rules.ImageNotFound,
		"logos/nothere.png":   rules.ImageNotFound,
	} {
		if _, st := FindImage(src, al); st != want {
			t.Errorf("%s: got %v want %v", src, st, want)
		}
	}
	// A path with an empty, . or .. part never matches a picture the lib knows, so no such path resolves,
	// even when it comes back to a file of the folder or leads to one outside it.
	write(t, filepath.Join(root, "ws", "shared", "secret.png"), "x")
	write(t, filepath.Join(root, "ws", "shared", "logos", "sub", "in.png"), "x")
	if _, st := FindImage("logos/sub/in.png", al); st != rules.ImageOK {
		t.Error("a file in a folder inside the alias resolves")
	}
	for _, src := range []string{"logos/../secret.png", "logos/sub/../club.png", "logos/./club.png", "logos//club.png"} {
		if p, st := FindImage(src, al); st != rules.ImageDotPath {
			t.Errorf("%s: got %q %v, want ImageDotPath", src, p, st)
		}
	}
	wsl2 := &Layer{Dir: filepath.Join(root, "ws"), Label: "ws.json", Assets: []Alias{{"logos", "elsewhere"}}}
	_, fs = Aliases("", "", ms, nil, wsl2, nil)
	if !ruleSet(fs)[rules.AliasClash] {
		t.Fatal("a different folder under the same name is alias-clash")
	}
}

func TestListDocsByMarker(t *testing.T) {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "documents", "b", "doc.smit.json"), "{}")
	write(t, filepath.Join(ws, "documents", "a", "doc.smit.json"), "{}")
	write(t, filepath.Join(ws, ".hidden", "doc.smit.json"), "{}")
	write(t, filepath.Join(ws, "shared", "x.txt"), "")
	got := ListDocs(ws)
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatal(got)
	}
}

func TestManuscriptWithoutTitleAndTocKeyAreFindings(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		body  string
		level Level
		rule  string
	}{
		{`{"theme":"smit-default"}`, Manuscript, rules.BadOption},           // no title
		{`{"title":"x","toc":{"depth":3}}`, Manuscript, rules.UnknownField}, // toc is a section file now
		{`{"title":"x","toc":true}`, Manuscript, rules.UnknownField},
		{`{"toc":{"depth":3}}`, Workspace, rules.UnknownField},
		{`{"toc":true}`, User, rules.UnknownField},
		{`{"toc":true}`, Doc, rules.UnknownField},
	}
	for i, c := range cases {
		p := filepath.Join(dir, "f.json")
		write(t, p, c.body)
		_, fs := Read(p, c.level, "f.json")
		if !ruleSet(fs)[c.rule] {
			t.Errorf("case %d %s: want %s, got %v", i, c.body, c.rule, fs)
		}
	}
}

func TestResolveCurrentMissingOrWrong(t *testing.T) {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "work.smit.json"), `{}`)
	write(t, filepath.Join(ws, "documents", "noc", "doc.smit.json"), `{}`)
	write(t, filepath.Join(ws, "documents", "bad", "doc.smit.json"), `{"current":"v9"}`)
	write(t, filepath.Join(ws, "documents", "ok", "doc.smit.json"), `{"current":"v1"}`)
	write(t, filepath.Join(ws, "documents", "ok", "v1", "manuscript.smit.json"), `{"title":"T"}`)
	b, _ := LoadBuiltIn()
	user := &Layer{Workspaces: map[string]string{}}

	// no current and no version on the command line: a bad-option finding, exit 1 (no error)
	for _, doc := range []string{"noc", "bad"} {
		r, err := Resolve(ws, doc, "", b, user, nil, "", "")
		if err != nil || r == nil || r.Version != "" || !ruleSet(r.Findings)[rules.BadOption] {
			t.Fatalf("%s: err %v, resolved %+v", doc, err, r)
		}
		// the message tells the two cases apart: a missing current, and one that names no version
		want := "current is required and is missing"
		if doc == "bad" {
			want = `current names the version "v9"`
		}
		found := false
		for _, f := range r.Findings {
			if strings.Contains(f.Message, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no finding says %q: %v", doc, want, r.Findings)
		}
		for _, f := range r.Findings {
			if f.File != "../doc.smit.json" {
				t.Errorf("%s: finding against %q, want ../doc.smit.json", doc, f.File)
			}
		}
	}
	// a version named on the command line that does not exist: could not run (exit 2)
	_, err := Resolve(ws, "bad", "v9", b, user, nil, "", "")
	var cnr *CouldNotRun
	if !errors.As(err, &cnr) {
		t.Fatalf("want CouldNotRun, got %v", err)
	}
	if r, err := Resolve(ws, "ok", "", b, user, nil, "", ""); err != nil || r.Version != "v1" {
		t.Fatalf("ok: %v %+v", err, r)
	}
}

// false turns off a format a less local level names, and a more local level can turn it on again.
func TestCascadeFormatFalseTurnsItOff(t *testing.T) {
	read := func(level Level, js string) *Layer {
		l, fs := ReadBytes([]byte(js), level, "x", "")
		if len(fs) != 0 {
			t.Fatal(js, fs)
		}
		return l
	}
	base := read(BuiltIn, `{"formats":{"pdf":{},"html":{}}}`)
	off := read(Doc, `{"formats":{"html":false,"epub":{},"md":{}}}`)
	if got := strings.Join(Merge(base, off).FormatNames(), " "); got != "pdf epub md" {
		t.Errorf("formats %q, want pdf epub md", got)
	}
	on := read(Manuscript, `{"title":"T","formats":{"html":{}}}`)
	if got := strings.Join(Merge(base, off, on).FormatNames(), " "); got != "pdf html epub md" {
		t.Errorf("formats %q, want html back", got)
	}
	if b, err := json.Marshal(off.Formats); err != nil || string(b) != `{"epub":{},"html":false,"md":{}}` {
		t.Errorf("written as %s, %v", b, err)
	}
	for _, js := range []string{`{"formats":{"html":true}}`, `{"formats":{"html":"off"}}`, `{"formats":{"gif":false}}`} {
		if _, fs := ReadBytes([]byte(js), Workspace, "x", ""); len(fs) != 1 || fs[0].Rule != rules.BadOption {
			t.Errorf("%s: want bad-option, got %v", js, fs)
		}
	}
}

// A more local "pdf": {} replaces the whole pdf entry; it does not add to the workspace's.
func TestCascadeFormatKeyIsReplacedWhole(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "ws.json"), `{"formats":{"pdf":{"papersize":"a4"}}}`)
	write(t, filepath.Join(dir, "ms.json"), `{"title":"T","formats":{"pdf":{}}}`)
	ws, f1 := Read(filepath.Join(dir, "ws.json"), Workspace, "ws")
	ms, f2 := Read(filepath.Join(dir, "ms.json"), Manuscript, "ms")
	if len(f1)+len(f2) != 0 {
		t.Fatal(f1, f2)
	}
	s := Merge(ws, ms)
	if _, ok := s.Formats["pdf"]; !ok {
		t.Fatal("the manuscript still names pdf")
	}
	if len(s.Formats["pdf"]) != 0 {
		t.Fatalf("pdf was replaced whole, got %v", s.Formats["pdf"])
	}
}

// A relative built-in assets folder gives an absolute smitten alias.
func TestSmittenAliasIsAbsolute(t *testing.T) {
	al, _ := Aliases("", filepath.Join(".", "dist", "assets"))
	for _, a := range al {
		if a.Name == SmittenAlias && !filepath.IsAbs(a.Dir) {
			t.Fatalf("smitten alias is relative: %s", a.Dir)
		}
	}
}

func TestAssetEntryNeedsAliasAndPath(t *testing.T) {
	dir := t.TempDir()
	for _, body := range []string{
		`{"title":"x","assets":[{"path":"pics"}]}`,
		`{"title":"x","assets":[{"alias":"pics"}]}`,
	} {
		p := filepath.Join(dir, "f.json")
		write(t, p, body)
		_, fs := Read(p, Manuscript, "f.json")
		if !ruleSet(fs)[rules.BadOption] {
			t.Errorf("%s: want bad-option, got %v", body, fs)
		}
	}
}

func TestOutDirProblem(t *testing.T) {
	ws := t.TempDir()
	os.MkdirAll(filepath.Join(ws, "documents", "d"), 0o755)
	os.WriteFile(filepath.Join(ws, "documents", "d", "doc.smit.json"), []byte(`{"current":"v1"}`), 0o644)
	for p, bad := range map[string]bool{
		ws: true, filepath.Join(ws, "documents", "D"): true, filepath.Join(ws, "documents", "d", "v1"): true,
		filepath.Join(ws, "feedback", "x"): true, filepath.Join(ws, "fonts"): true,
		filepath.Join(ws, "exports"): false, filepath.Join(ws, "..", "elsewhere"): false,
	} {
		if got := OutDirProblem(ws, filepath.Clean(p)) != ""; got != bad {
			t.Errorf("%s: problem %v, want %v", p, got, bad)
		}
	}
	// the folders are the ones the workspace names
	write(t, filepath.Join(ws, "work.smit.json"), `{"srcDir": "docs-here", "rolesDir": "readers"}`)
	for p, bad := range map[string]bool{
		filepath.Join(ws, "docs-here", "x"): true, filepath.Join(ws, "readers"): true,
		filepath.Join(ws, "documents"): false, filepath.Join(ws, "reviewers"): false,
	} {
		if got := OutDirProblem(ws, filepath.Clean(p)) != ""; got != bad {
			t.Errorf("%s: problem %v, want %v", p, got, bad)
		}
	}
}

func TestReservedAliasNamesAreBadOption(t *testing.T) {
	for _, name := range []string{"_smitten", "_theme", "sections", "_anything"} {
		body := `{"title":"x","assets":[{"alias":"` + name + `","path":"pics"}]}`
		_, fs := ReadBytes([]byte(body), Manuscript, "f.json", "")
		if !ruleSet(fs)[rules.BadOption] {
			t.Errorf("alias %q: want bad-option, got %v", name, fs)
		}
	}
	_, fs := ReadBytes([]byte(`{"title":"x","assets":[{"alias":"logos","path":"pics"}]}`), Manuscript, "f.json", "")
	if len(fs) != 0 {
		t.Errorf("logos is a fine alias, got %v", fs)
	}
}

// header and footer take a string, or a list of 2 (left, right) or 3 (left, center, right) strings.
func TestHeaderFooterLists(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		body string
		ok   bool
	}{
		{`{"page":{"header":["a","b"]}}`, true},
		{`{"page":{"footer":["a","b","c"]}}`, true},
		{`{"page":{"footer":["a"]}}`, false},
		{`{"page":{"footer":["a","b","c","d"]}}`, false},
		{`{"page":{"header":["a",5]}}`, false},
		{`{"page":{"header":[]}}`, false},
	}
	for _, c := range cases {
		p := filepath.Join(dir, "f.json")
		write(t, p, c.body)
		l, fs := Read(p, Workspace, "f.json")
		if c.ok && (len(fs) != 0 || (l.Page.Header == nil && l.Page.Footer == nil)) {
			t.Errorf("%s: want accepted, got %v", c.body, fs)
		}
		if !c.ok && !ruleSet(fs)[rules.BadOption] {
			t.Errorf("%s: want bad-option, got %v", c.body, fs)
		}
	}
}

// The manuscript's "date" is YYYY-MM-DD, and only the manuscript takes it.
func TestManuscriptDate(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		body  string
		level Level
		rule  string // "" means accepted
	}{
		{`{"title":"T","date":"2026-12-16"}`, Manuscript, ""},
		{`{"title":"T","date":"2026-13-01"}`, Manuscript, rules.BadOption},
		{`{"title":"T","date":"16/12/2026"}`, Manuscript, rules.BadOption},
		{`{"title":"T","date":""}`, Manuscript, rules.BadOption},
		{`{"title":"T","date":20261216}`, Manuscript, rules.BadOption},
		{`{"date":"2026-12-16"}`, Workspace, rules.UnknownField},
		{`{"date":"2026-12-16"}`, Doc, rules.UnknownField},
	}
	for _, c := range cases {
		p := filepath.Join(dir, "f.json")
		write(t, p, c.body)
		l, fs := Read(p, c.level, "f.json")
		if c.rule == "" && (len(fs) != 0 || l.Date == nil || *l.Date != "2026-12-16") {
			t.Errorf("%s: want accepted, got %v", c.body, fs)
		}
		if c.rule != "" && !ruleSet(fs)[c.rule] {
			t.Errorf("%s: want %s, got %v", c.body, c.rule, fs)
		}
	}
}

// A format's own page object replaces the top-level page for that format only; pptx
// refuses one, and a key the page object does not have is bad-option.
func TestFormatPageReplacesTheTopLevelPageForThatFormat(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "ms.json"), `{"title":"T","page":{"header":"H","footer":"F","skip":["first"]},"formats":{"pdf":{},"html":{"page":{"footer":"HF"}}}}`)
	ms, fs := Read(filepath.Join(dir, "ms.json"), Manuscript, "ms")
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	s := Merge(ms)
	if p := s.PageFor("html"); p.Footer == nil || p.Footer.Value != "HF" || p.Header != nil || p.Skip != nil {
		t.Errorf("html page = %+v, want only its own footer (the top-level page is replaced whole)", p)
	}
	if p := s.PageFor("pdf"); p.Header == nil || p.Header.Value != "H" || p.Footer.Value != "F" || p.Skip == nil {
		t.Errorf("pdf page = %+v, want the top-level page", p)
	}
}

func TestFormatPageErrors(t *testing.T) {
	for name, c := range map[string]struct{ body, want string }{
		"docx":        {`{"title":"T","formats":{"docx":{}}}`, `"docx" is not pdf`},
		"docx, why":   {`{"title":"T","formats":{"docx":{}}}`, "brings Word files in but does not make them"},
		"docx off":    {`{"title":"T","formats":{"docx":false}}`, `"docx" is not pdf`},
		"pptx":        {`{"title":"T","formats":{"pptx":{"page":{"footer":"x"}}}}`, "formats.pptx.page"},
		"epub":        {`{"title":"T","formats":{"epub":{"page":{"footer":"x"}}}}`, "formats.epub.page"},
		"md":          {`{"title":"T","formats":{"md":{"page":{"footer":"x"}}}}`, "formats.md.page"},
		"unknown key": {`{"title":"T","formats":{"html":{"page":{"bogus":"x"}}}}`, "formats.html.page"},
		"bad skip":    {`{"title":"T","formats":{"pdf":{"page":{"skip":["last"]}}}}`, "formats.pdf.page.skip"},
		"bad text":    {`{"title":"T","formats":{"html":{"page":{"footer":7}}}}`, "formats.html.page"},
		"bad folder":  {`{"title":"T","formats":{"html":{"folder":"yes"}}}`, "formats.html.folder"},
		"pptx folder": {`{"title":"T","formats":{"pptx":{"folder":true}}}`, "formats.pptx.folder"},
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "ms.json"), c.body)
		_, fs := Read(filepath.Join(dir, "ms.json"), Manuscript, "ms")
		if len(fs) != 1 || fs[0].Rule != rules.BadOption || !strings.Contains(fs[0].Message, c.want) {
			t.Errorf("%s: findings %+v, want one bad-option naming %s", name, fs, c.want)
		}
	}
}

// The default theme's template swaps exactly the placeholders of the list.
func TestTemplateSwapsTheListedPlaceholders(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "themes", "smit-default", "template.typ"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`piece\.matches\(regex\("\\\{\(([a-z|]+)\)\\\}"\)\)`).FindStringSubmatch(string(b))
	if m == nil {
		t.Fatal("the template's placeholder pattern was not found")
	}
	got := map[string]bool{}
	for _, n := range strings.Split(m[1], "|") {
		got[n] = true
	}
	for _, p := range Placeholders {
		if p.Name == "date" {
			continue // filled by the export before the template sees the text
		}
		if !got[p.Name] {
			t.Errorf("the template does not swap {%s}", p.Name)
		}
		delete(got, p.Name)
	}
	for n := range got {
		t.Errorf("the template swaps {%s}, which the list lacks", n)
	}
}

// qr.size and image.width come from the manuscript only; the built-in default is an unset value
// (the lib fills in 2.5cm for a QR code and no width for a picture); a bad one names the key.
func TestQRSizeAndImageWidthRead(t *testing.T) {
	dir := t.TempDir()
	ms := filepath.Join(dir, "manuscript.smit.json")
	write(t, ms, `{"title":"T","qr":{"size":"4cm","labelSize":"9pt","labelWrap":false,"labelWidth":"6cm","labelAlign":"left"},"image":{"width":"80%"}}`)
	ml, fs := Read(ms, Manuscript, "manuscript.smit.json")
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	s := Merge(&Layer{}, ml)
	if s.QR.Size == nil || *s.QR.Size != "4cm" || s.Image.Width == nil || *s.Image.Width != "80%" {
		t.Errorf("%+v", s)
	}
	if s.QR.LabelSize == nil || *s.QR.LabelSize != "9pt" || s.QR.LabelWrap == nil || *s.QR.LabelWrap {
		t.Errorf("qr.labelSize and qr.labelWrap: %+v", s.QR)
	}
	if s.QR.LabelWidth == nil || *s.QR.LabelWidth != "6cm" || s.QR.LabelAlign == nil || *s.QR.LabelAlign != "left" {
		t.Errorf("qr.labelWidth and qr.labelAlign: %+v", s.QR)
	}
	write(t, ms, `{"title":"T","qr":{"captionSize":"10pt","captionWrap":false,"captionWidth":"7cm","captionAlign":"left"},"image":{"captionSize":"11pt","captionWrap":false,"captionWidth":"8cm","captionAlign":"left"}}`)
	cl, fs := Read(ms, Manuscript, "manuscript.smit.json")
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	c := Merge(&Layer{}, cl)
	if c.QR.CaptionSize == nil || *c.QR.CaptionSize != "10pt" || c.QR.CaptionWrap == nil || *c.QR.CaptionWrap || *c.QR.CaptionWidth != "7cm" || *c.QR.CaptionAlign != "left" {
		t.Errorf("qr.caption*: %+v", c.QR)
	}
	if c.Image.CaptionSize == nil || *c.Image.CaptionSize != "11pt" || c.Image.CaptionWrap == nil || *c.Image.CaptionWrap || *c.Image.CaptionWidth != "8cm" || *c.Image.CaptionAlign != "left" {
		t.Errorf("image.caption*: %+v", c.Image)
	}
	write(t, ms, `{"title":"T","qr":{"size":"4cm","labelSize":"9pt","labelWrap":false,"labelWidth":"6cm","labelAlign":"left"},"image":{"width":"80%"}}`)
	if e := Merge(&Layer{}); e.QR.LabelWidth != nil || e.QR.LabelAlign != nil || e.QR.LabelSize != nil || e.QR.LabelWrap != nil || e.QR.Size != nil || e.Image.Width != nil {
		t.Errorf("nothing set: %+v", e)
	}
	for key, body := range map[string]string{"qr.size": `{"title":"T","qr":{"size":"4 cm"}}`, "qr.labelSize": `{"title":"T","qr":{"labelSize":"big"}}`, "qr.labelWidth": `{"title":"T","qr":{"labelWidth":"big"}}`, "qr.labelAlign": `{"title":"T","qr":{"labelAlign":"right"}}`, "image.width": `{"title":"T","image":{"width":"wide"}}`} {
		write(t, ms, body)
		_, fs = Read(ms, Manuscript, "manuscript.smit.json")
		if len(fs) != 1 || !strings.Contains(fs[0].Message, key) || fs[0].File != "manuscript.smit.json" {
			t.Errorf("want one bad-option naming the file and %s: %+v", key, fs)
		}
	}
}

// links come from the manuscript only; a name is lower-case kebab-case and a URL holds "://";
// a bad one is a bad-option that names the file and the key, and any other level refuses the key.
func TestLinksRead(t *testing.T) {
	dir := t.TempDir()
	ms := filepath.Join(dir, "manuscript.smit.json")
	write(t, ms, `{"title":"T","links":{"health-risk-factors":"https://example.org/risk","guide-2":"http://example.org/g"}}`)
	ml, fs := Read(ms, Manuscript, "manuscript.smit.json")
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	s := Merge(&Layer{}, ml)
	if len(s.Links) != 2 || s.Links["health-risk-factors"] != "https://example.org/risk" || s.Links["guide-2"] != "http://example.org/g" {
		t.Errorf("%+v", s.Links)
	}
	if e := Merge(&Layer{}); len(e.Links) != 0 {
		t.Errorf("nothing set: %+v", e.Links)
	}
	for key, body := range map[string]string{
		"links.Risk":     `{"title":"T","links":{"Risk":"https://example.org"}}`,
		"links.a_b":      `{"title":"T","links":{"a_b":"https://example.org"}}`,
		"links.a b":      `{"title":"T","links":{"a b":"https://example.org"}}`,
		"links.":         `{"title":"T","links":{"":"https://example.org"}}`,
		"links.no-url":   `{"title":"T","links":{"no-url":"example.org/page"}}`,
		"links.mail-url": `{"title":"T","links":{"mail-url":"mailto:a@example.org"}}`,
	} {
		write(t, ms, body)
		_, fs = Read(ms, Manuscript, "manuscript.smit.json")
		if len(fs) != 1 || fs[0].Rule != rules.BadOption || !strings.Contains(fs[0].Message, key) || fs[0].File != "manuscript.smit.json" {
			t.Errorf("want one bad-option naming the file and %s: %+v", key, fs)
		}
	}
	for _, level := range []Level{BuiltIn, User, Workspace, Doc} {
		write(t, ms, `{"links":{"a":"https://example.org"}}`)
		if _, fs = Read(ms, level, "f.json"); !ruleSet(fs)[rules.UnknownField] {
			t.Errorf("%s level: links must be unknown-field, got %v", level, fs)
		}
	}
}

// The workspace layer feeds colors into the cascade: its named colors merge name by name with the
// manuscript's, and a manuscript's own value wins.
func TestWorkspaceColorsFeedTheCascade(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "work.smit.json"), `{"colors":{"accent":"#111111","named":{"blue":"#0000ff","red":"#ff0000"}}}`)
	write(t, filepath.Join(dir, "manuscript.smit.json"), `{"title":"T","colors":{"named":{"red":"#aa0000"}}}`)
	ws, fs := Read(filepath.Join(dir, "work.smit.json"), Workspace, "work.smit.json")
	ms, fs2 := Read(filepath.Join(dir, "manuscript.smit.json"), Manuscript, "manuscript.smit.json")
	if len(fs)+len(fs2) != 0 {
		t.Fatal(fs, fs2)
	}
	c := Merge(&Layer{}, ws, ms).Colors
	if c.Named["blue"] != "#0000ff" || c.Named["red"] != "#aa0000" || c.Accent == nil || *c.Accent != "#111111" {
		t.Errorf("%+v", c)
	}
}

// A header or footer name in page is replaced by the template's text at its level; a string that
// is not a name, a list and a level that names none are unchanged; an unknown name is
// unknown-template.
func TestTemplateNameActsAsItsText(t *testing.T) {
	ws, _ := ReadBytes([]byte(`{"headers":{"mine":"H"},"footers":{"mine":["a","b"]}}`), Workspace, "work.smit.json", "")
	if len(ws.Headers) != 1 || len(ws.Footers) != 1 {
		t.Fatalf("templates: %+v %+v", ws.Headers, ws.Footers)
	}
	ms, _ := ReadBytes([]byte(`{"title":"T","page":{"header":"mine","footer":"mine","skip":["toc"]}}`), Manuscript, "manuscript.smit.json", "")
	if fs := applyTemplates(ws, ms); len(fs) != 0 {
		t.Fatal(fs)
	}
	p := Merge(&Layer{}, ms).Page
	if p.Header == nil || p.Header.Value != "H" || p.Footer == nil || len(p.Footer.Parts) != 2 || p.Skip == nil || (*p.Skip)[0] != "toc" {
		t.Errorf("%+v", p)
	}
	for _, text := range []string{`"page":{"header":"Page {page}","footer":["x","y"]}`, `"page":{"header":false}`, `"title":"T"`} {
		l, _ := ReadBytes([]byte(`{`+text+`}`), Workspace, "w.json", "")
		before, _ := json.Marshal(l.Page)
		if fs := applyTemplates(ws, l); len(fs) != 0 {
			t.Errorf("%s: %v", text, fs)
		}
		if after, _ := json.Marshal(l.Page); string(after) != string(before) {
			t.Errorf("%s changed: %s", text, after)
		}
	}
	nav, _ := ReadBytes([]byte(`{"page":{"header":"smit-header-nav","footer":"smit-footer-nav"}}`), Workspace, "w.json", "")
	if fs := applyTemplates(&Layer{}, nav); len(fs) != 0 || len(nav.Page.Header.Parts) != 2 || len(nav.Page.Footer.Parts) != 2 {
		t.Errorf("built-in navigation: %v %+v", fs, nav.Page)
	}
	bad, _ := ReadBytes([]byte(`{"page":{"header":"nope","footer":"nope"}}`), Workspace, "x.json", "")
	fs := applyTemplates(ws, bad)
	if len(fs) != 2 || fs[0].Rule != rules.UnknownTemplate || fs[0].File != "x.json" ||
		fs[0].Message != `header "nope" is neither in headers of work.smit.json nor built in` ||
		fs[1].Message != `footer "nope" is neither in footers of work.smit.json nor built in` {
		t.Errorf("unknown: %v", fs)
	}
	over, _ := ReadBytes([]byte(`{"headers":{"smit-header-nav":"mine"}}`), Workspace, "work.smit.json", "")
	r, _ := ReadBytes([]byte(`{"page":{"header":"smit-header-nav"}}`), Workspace, "w.json", "")
	applyTemplates(over, r)
	if r.Page.Header.Value != "mine" || r.Page.Header.Template != "smit-header-nav" {
		t.Errorf("replace: %+v", r.Page.Header)
	}
	if tpl, _ := FindTemplate(over, "headers", "smit-header-nav"); !tpl.Replaces || tpl.From != "workspace" {
		t.Errorf("%+v", tpl)
	}
}

// headers and footers are workspace-level keys: a name that is not a name, a template that is
// false or is itself a name is bad-option, and no other level takes them.
func TestTemplateKeysAreChecked(t *testing.T) {
	_, fs := ReadBytes([]byte(`{"headers":{"Bad":"x","off":false,"chain":"smit-header-nav"},"footers":{"ok":["a","b"]}}`), Workspace, "work.smit.json", "")
	if len(fs) != 3 || fs[0].Rule != rules.BadOption {
		t.Errorf("bad templates: %v", fs)
	}
	_, fs = ReadBytes([]byte(`{"title":"T","headers":{}}`), Manuscript, "manuscript.smit.json", "")
	if len(fs) != 1 || fs[0].Rule != rules.UnknownField {
		t.Errorf("manuscript level: %v", fs)
	}
}

// The old names navigation and smit-navigation still find the built-ins, and a workspace
// template called navigation wins over the alias.
func TestOldTemplateNameIsAnAliasUnlessTheWorkspaceHasIt(t *testing.T) {
	for _, kind := range []string{"headers", "footers"} {
		for _, old := range []string{"navigation", "smit-navigation"} {
			tpl, ok := FindTemplate(&Layer{}, kind, old)
			if !ok || tpl.From != "built-in" || tpl.Name != pagetext.Default(kind) {
				t.Errorf("%s %s: %+v %v", kind, old, tpl, ok)
			}
		}
	}
	own, _ := ReadBytes([]byte(`{"headers":{"navigation":"mine"}}`), Workspace, "work.smit.json", "")
	tpl, ok := FindTemplate(own, "headers", "navigation")
	if !ok || tpl.From != "workspace" || tpl.Replaces || tpl.Text.Value != "mine" {
		t.Errorf("a workspace template of an old name must win: %+v", tpl)
	}
}

// A workspace that still sets preview works; the setting is left out and a warning says where it goes.
func TestWorkspacePreviewIsMoved(t *testing.T) {
	l, fs := ReadBytes([]byte(`{"preview": {"pdf": "evil"}, "outDir": "out"}`), Workspace, "work.smit.json", "")
	if rules.HasErrors(fs) || len(fs) != 1 || fs[0].Rule != rules.MovedSetting || l.Preview != nil || l.OutDir == nil {
		t.Errorf("%v, preview %v, outDir %v", fs, l.Preview, l.OutDir)
	}
}

// A user file that still says open keeps its command, with a warning that names the new setting.
// The new name wins when both are there.
func TestOpenIsNowOpenCmdDefault(t *testing.T) {
	for body, want := range map[string]string{
		`{"open": "zed {file}", "default": "a"}`:                  "zed {file}",
		`{"open": "old {file}", "openCmdDefault": "code {file}"}`: "code {file}",
	} {
		l, fs := ReadBytes([]byte(body), User, "user.smit.json", "")
		if rules.HasErrors(fs) || len(fs) != 1 || fs[0].Rule != rules.MovedSetting || !strings.Contains(fs[0].Message, "openCmdDefault") || l.OpenCmdDefault != want {
			t.Errorf("%s: %v, the command is %q, want %q", body, fs, l.OpenCmdDefault, want)
		}
	}
	if _, fs := ReadBytes([]byte(`{"open": 1}`), User, "user.smit.json", ""); !rules.HasErrors(fs) {
		t.Error("open with a number passed")
	}
	if _, fs := ReadBytes([]byte(`{"open": "x"}`), Workspace, "work.smit.json", ""); !rules.HasErrors(fs) {
		t.Error("a workspace may not pick the program that opens files")
	}
}
