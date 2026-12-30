package export

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

type result struct {
	code        int
	out, errOut string
}

// call runs export in memory with a home folder, a temp config and the sample workspace.
func call(t *testing.T, env []string, cfg string, args ...string) result {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: env, WorkDir: wd(t), TempDir: os.TempDir()}
	full := append([]string{"--config", cfg}, args...)
	code := Run(full, c)
	return result{code, so.String(), se.String()}
}

func setup(t *testing.T) ([]string, string) {
	return testutil.Env(t, testutil.Home(t)), testutil.Config(t)
}

func TestBadArgumentsExit2(t *testing.T) {
	env, cfg := setup(t)
	ws := testutil.Workspace()
	out := t.TempDir()
	cases := map[string][]string{
		"bad format":          {"chili-book", "--workspace", ws, "--out", out, "--format", "gif"},
		"preview with no doc": {"--workspace", ws, "--preview"},
		"unknown flag":        {"--bogus"},
		"too many arguments":  {"a", "b", "c", "--out", out},
		"no workspace found":  {"chili-book", "--workspace", filepath.Join(out, "nowhere"), "--out", out},
		"unknown doc":         {"nope", "--workspace", ws, "--out", out},
		"unknown version":     {"chili-book", "v99", "--workspace", ws, "--out", out},
	}
	for name, args := range cases {
		r := call(t, env, cfg, args...)
		if r.code != 2 {
			t.Errorf("%s: exit %d, stderr %q", name, r.code, r.errOut)
		}
		if r.errOut == "" {
			t.Errorf("%s: a message is expected on stderr", name)
		}
	}
}

func TestFormatTheDocDoesNotExportIsBadOption(t *testing.T) {
	env, cfg := setup(t)
	r := call(t, env, cfg, "chili-book", "--workspace", testutil.Workspace(), "--out", t.TempDir(), "--format", "svg")
	if r.code != 1 || !strings.Contains(r.errOut, "error bad-option") || !strings.Contains(r.errOut, "pdf") {
		t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
	}
}

// A doc that exports pdf can be asked for png pages: Typst makes them from the same source.
func TestPngIsAllowedWhenTheDocExportsPdf(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--workspace", testutil.Workspace(), "--out", out, "--format", "png")
	if r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
	}
	if pngs, _ := filepath.Glob(filepath.Join(out, "chili-book", "chili-book-v1-png", "*.png")); len(pngs) == 0 {
		t.Errorf("no png written under %s", out)
	}
}

// The file made from a doc with only a title looks finished, so export says the doc is empty, and where the
// text of an old file waits.
func TestExportSaysADocIsEmpty(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	v1 := filepath.Join(ws, "documents", "small", "v1")
	writeFile(t, filepath.Join(ws, "documents", "small", "doc.smit.json"), `{"current":"v1"}`)
	writeFile(t, filepath.Join(v1, "manuscript.smit.json"), `{"title":"Small"}`)
	says := func(text, want string) {
		t.Helper()
		writeFile(t, filepath.Join(v1, "manuscript.typ"), text)
		r := call(t, env, cfg, "small", "--workspace", ws, "--out", t.TempDir(), "--format", "pdf")
		if r.code != 0 || (want == "") != (r.errOut == "") || !strings.Contains(r.errOut, want) {
			t.Errorf("%q: exit %d, stderr %q, want %q", text, r.code, r.errOut, want)
		}
	}
	says("= Small\n", "holds only headings")
	writeFile(t, filepath.Join(v1, "extracted", "sections", "010-small.typ"), "= Small\n\nHello.\n")
	says("= Small\n", "extracted/sections/")
	says("= Small\n\n#line(length: 1in)\n", "")
	says("= Small\n\nHello.\n", "")
}

// The png pages of a doc that lists only pdf are the pdf's pages, so they take its paper size.
func TestPngTakesThePaperSizeOfThePdf(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	writeFile(t, filepath.Join(ws, "documents", "small", "doc.smit.json"), `{"current":"v1"}`)
	writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.smit.json"), `{"title":"Small","formats":{"pdf":{"papersize":"us-digest"}}}`)
	writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"), "= Small\n\nHello.\n")
	if r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", "png"); r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
	}
	b, err := os.ReadFile(filepath.Join(out, "small", "small-v1-png", "small-v1-1.png"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if c.Width != 792 || c.Height != 1224 { // 5.5in by 8.5in at 144 to the inch
		t.Errorf("the page is %d by %d, not us-digest", c.Width, c.Height)
	}
}

func copySample(t *testing.T) string {
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, testutil.Workspace(), ws)
	return ws
}

func TestRuleErrorsStopExportAndWriteNothing(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	cases := []struct {
		name, file, body, rule string
	}{
		{"unknown field", "work.smit.json", `{"bogus": 1}`, "unknown-field"},
		{"bad json", "work.smit.json", `{"page":`, "bad-json"},
		{"bad option", "documents/chili-book/v1/manuscript.smit.json", `{"title":"x","formats":{"gif":{}}}`, "bad-option"},
		{"qr size with a space", "documents/chili-book/v1/manuscript.smit.json", `{"title":"x","qr":{"size":"4 cm"}}`, "bad-option"},
		{"qr label size not a length", "documents/chili-book/v1/manuscript.smit.json", `{"title":"x","qr":{"labelSize":"big"}}`, "bad-option"},
		{"qr label wrap not a bool", "documents/chili-book/v1/manuscript.smit.json", `{"title":"x","qr":{"labelWrap":"yes"}}`, "bad-option"},
		{"qr in the workspace", "work.smit.json", `{"qr":{"size":"3cm"}}`, "unknown-field"},
		{"image in the workspace", "work.smit.json", `{"image":{"width":"12cm"}}`, "unknown-field"},
		{"image width not a length", "documents/chili-book/v1/manuscript.smit.json", `{"title":"x","image":{"width":"wide"}}`, "bad-option"},
		{"unknown theme", "documents/chili-book/v1/manuscript.smit.json", `{"title":"x","theme":"nope"}`, "unknown-theme"},
		{"missing include", "documents/chili-book/v1/manuscript.typ", "= T\n\n#include \"sections/gone.typ\"\n", "missing-include"},
		{"bad include", "documents/chili-book/v1/manuscript.typ", "= T\n\n#include \"../../../work.smit.json\"\n", "bad-option"},
		{"unsafe code", "documents/chili-book/v1/manuscript.typ", "= T\n\n#read(\"../../work.smit.json\")\n", "unsafe-code"},
		{"undeclared asset", "documents/chili-book/v1/manuscript.typ", "= T\n\n#pic(\"https://example.org/a.png\")\n", "undeclared-asset"},
		{"reserved alias", "documents/chili-book/v1/manuscript.smit.json", `{"title":"x","assets":[{"alias":"_theme","path":"assets"}]}`, "bad-option"},
		{"alias clash", "documents/chili-book/v1/manuscript.smit.json", `{"title":"x","assets":[{"alias":"logos","path":"assets"}]}`, "alias-clash"},
	}
	for _, c := range cases {
		ws := copySample(t)
		if err := os.WriteFile(filepath.Join(ws, filepath.FromSlash(c.file)), []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		if c.name == "alias clash" {
			// the workspace declares logos too, so a manuscript logos that is another folder clashes
			os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte(`{"assets":[{"alias":"logos","path":"shared/logos"}]}`), 0o644)
		}
		out := t.TempDir()
		r := call(t, env, cfg, "chili-book", "--workspace", ws, "--out", out)
		if r.code != 1 || !strings.Contains(r.errOut, "error "+c.rule+" ") {
			t.Errorf("%s: exit %d, stderr %q", c.name, r.code, r.errOut)
		}
		if ents, _ := os.ReadDir(out); len(ents) != 0 {
			t.Errorf("%s: export must write nothing on an error", c.name)
		}
	}
}

// 1a: export works.
func TestExportPDF(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--workspace", testutil.Workspace(), "--format", "pdf", "--out", out)
	if r.code != 0 {
		t.Fatalf("exit %d\nstdout %s\nstderr %s", r.code, r.out, r.errOut)
	}
	want := filepath.Join(out, "chili-book", "chili-book-v1.pdf")
	if strings.TrimSpace(r.out) != want {
		t.Fatalf("stdout %q, want %q", r.out, want)
	}
	b, err := os.ReadFile(want)
	if err != nil || len(b) == 0 || !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatalf("file: %v, size %d, head %q", err, len(b), b[:min(8, len(b))])
	}
	ents, _ := os.ReadDir(filepath.Dir(want))
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".smit-tmp-") {
			t.Errorf("a temporary file was left: %s", e.Name())
		}
	}
	// no <doc> exports every doc; --format omitted exports every format the doc names
	out2 := t.TempDir()
	if r := call(t, env, cfg, "--workspace", testutil.Workspace(), "--out", out2); r.code != 0 {
		t.Fatalf("export of every doc: exit %d\n%s", r.code, r.errOut)
	}
	if _, err := os.Stat(filepath.Join(out2, "chili-book", "chili-book-v1.pdf")); err != nil {
		t.Fatal(err)
	}
}

// A table longer than a page (150 rows, about four pages) must keep every row: the theme lets
// a figure break, and the PDF runs over more than one page (a table that cannot break is cut at the page end, with
// the rows past it gone).
func TestLongTableKeepsEveryRow(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := t.TempDir()
	testutil.CopyDir(t, testutil.Workspace(), ws)
	var md strings.Builder
	md.WriteString("= Long table\n\n#figure(table(columns: 2,\n")
	for i := 1; i <= 150; i++ {
		md.WriteString("[" + strconv.Itoa(i) + "], [item-" + strconv.Itoa(i) + "],\n")
	}
	md.WriteString("))\n")
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.typ"), []byte(md.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	b, err := os.ReadFile(filepath.Join(out, "chili-book", "chili-book-v1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if pages := len(regexp.MustCompile(`/Type\s*/Page\b`).FindAll(b, -1)); pages < 3 {
		t.Fatalf("150 rows must run over at least three pages, the PDF has %d", pages)
	}
}

func TestPreviewOpensWithTheSettingApp(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	rec := filepath.Join(t.TempDir(), "rec"+exeSuffix())
	testutil.BuildProgram(t, testutil.Recorder, rec)
	log := filepath.Join(t.TempDir(), "log.txt")
	env = append(env, "RECORD_TO="+log)
	// the preview file goes under TMPDIR; a folder with a space in its name puts a space in
	// the path the app is given, which must still reach it as one argument
	spaced := filepath.Join(t.TempDir(), "tmp dir")
	if err := os.MkdirAll(spaced, 0o755); err != nil {
		t.Fatal(err)
	}
	env = append(env, "TMPDIR="+spaced, "TMP="+spaced, "TEMP="+spaced)
	// the preview setting lives in the user's user.smit.json; a path with spaces stays one argument
	if err := os.WriteFile(cfg, []byte(`{"preview":{"pdf":"`+filepath.ToSlash(rec)+` --open {file}"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r := call(t, env, cfg, "chili-book", "--workspace", testutil.Workspace(), "--preview")
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	path := strings.TrimSpace(r.out)
	if !strings.Contains(path, "tmp dir") {
		t.Fatalf("the preview path %q should hold a space", path)
	}
	if !strings.Contains(path, "smitten-preview") || !strings.HasSuffix(path, "chili-book-v1.pdf") {
		t.Fatalf("preview path %q", path)
	}
	var got string
	for i := 0; i < 100 && got == ""; i++ {
		b, _ := os.ReadFile(log)
		got = strings.TrimSpace(string(b))
		if got == "" {
			sleep()
		}
	}
	if got != "--open|"+path {
		t.Fatalf("the app got %q", got)
	}
}

// The saved stage: the generated _main.typ and _smitten/settings.json of chili-book are compared
// with the golden files, and the lib must map the logos picture.
func TestSavedStage(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	var so, se bytes.Buffer
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: env, WorkDir: wd(t), TempDir: os.TempDir()}
	mainTyp, settingsJSON, lib, err := StageFiles(c, testutil.Workspace(), cfg, "chili-book", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(lib, `"logos/pot.png": (path: "/logos/pot.png", alt: "A checkered red and yellow tile", caption: "The recipe book's tile")`) {
		t.Errorf("the lib does not map logos/pot.png:\n%s", lib)
	}
	for name, got := range map[string]string{"chili-book-v1-main.typ": mainTyp, "chili-book-v1-settings.json": settingsJSON} {
		saved := filepath.Join(testutil.Root(), "testdata", "typst", name)
		got = strings.ReplaceAll(got, "\r\n", "\n")
		if *testutil.Update {
			os.MkdirAll(filepath.Dir(saved), 0o755)
			if err := os.WriteFile(saved, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(saved)
		if err != nil {
			t.Fatalf("no saved file at %s; run go test ./cmd/smitten/export -update once", saved)
		}
		if got != string(want) {
			t.Errorf("%s changed; if intended run go test ./cmd/smitten/export -update\n--- got\n%s\n--- saved\n%s", name, got, want)
		}
	}
}

// A title full of Typst and Markdown marks reaches the header as plain text: the export
// compiles, and settings.json holds the title as one JSON string for the template to print.
func TestHostileTitleReachesTheHeaderAsPlainText(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	cases := []string{"Members #1 & $5 fees *new*", `Say "hi" \ and {page} {section}`}
	for _, title := range cases {
		ws := copySample(t)
		// The links entry is the one chili-book v1's sections use: the QR in 050 names it, so a replaced
		// manuscript.smit.json has to carry it or the export stops with unknown-link.
		ms := `{"title":` + strconv.Quote(title) + `,"assets":[{"alias":"local","path":"assets"},{"alias":"logos","path":"../../../shared/logos"}],"links":{"more-about-chili":"https://en.wikipedia.org/wiki/Chili_con_carne"},"page":{"header":"{title} | {section}","footer":"{page} of {pages}"}}`
		// strconv.Quote and JSON agree on the characters used here
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		r := call(t, env, cfg, "chili-book", "--workspace", ws, "--out", out)
		if r.code != 0 {
			t.Fatalf("title %q: exit %d\n%s", title, r.code, r.errOut)
		}
		if b, err := os.ReadFile(filepath.Join(out, "chili-book", "chili-book-v1.pdf")); err != nil || !bytes.HasPrefix(b, []byte("%PDF")) {
			t.Fatalf("title %q: no PDF (%v)", title, err)
		}
		var so, se bytes.Buffer
		_, settingsJSON, _, err := StageFiles(cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: env, WorkDir: wd(t), TempDir: os.TempDir()}, ws, cfg, "chili-book", "")
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(settingsJSON), &got); err != nil {
			t.Fatal(err)
		}
		if got["title"] != title || got["header"] != "{title} | {section}" {
			t.Errorf("title %q: settings.json holds %v; the header string must keep {title} for the template", title, got)
		}
	}
}

// A theme folder that lacks the file a format needs is unknown-theme.
func TestThemeMissingAFileIsUnknownTheme(t *testing.T) {
	testutil.RequireTools(t)
	for _, c := range []struct{ gone, format string }{{"template.typ", "pdf"}, {"reference.pptx", "pptx"}, {"style.css", "html"}, {"style.css", "epub"}} {
		home := testutil.Home(t)
		if err := os.Remove(filepath.Join(home, "themes", "smit-default", c.gone)); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		ws := copySample(t)
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(`{"title":"T","formats":{"`+c.format+`":{}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		r := call(t, testutil.Env(t, home), testutil.Config(t), "chili-book", "--workspace", ws, "--format", c.format, "--out", out)
		if r.code != 1 || !strings.Contains(r.errOut, "error unknown-theme") || !strings.Contains(r.errOut, c.gone) {
			t.Errorf("without %s: exit %d, stderr %q", c.gone, r.code, r.errOut)
		}
		if ents, _ := os.ReadDir(out); len(ents) != 0 {
			t.Errorf("without %s: nothing may be written", c.gone)
		}
	}
}

// A `current` that names no version is a finding (exit 1), so export goes on to the next doc;
// a version named on the command line that is missing is exit 2.
func TestWrongCurrentGoesOnToTheNextDoc(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	if err := os.MkdirAll(filepath.Join(ws, "documents", "aaa-broken"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "documents", "aaa-broken", "doc.smit.json"), []byte(`{"current":"v9"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	r := call(t, env, cfg, "--workspace", ws, "--out", out)
	if r.code != 1 || !strings.Contains(r.errOut, "error bad-option") || !strings.Contains(r.errOut, "v9") {
		t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
	}
	if _, err := os.Stat(filepath.Join(out, "chili-book", "chili-book-v1.pdf")); err != nil {
		t.Fatalf("the doc after the broken one was not exported: %v", err)
	}
	if r := call(t, env, cfg, "aaa-broken", "v9", "--workspace", ws, "--out", t.TempDir()); r.code != 2 {
		t.Fatalf("a missing version named on the command line is exit 2, got %d", r.code)
	}
}

// A SOURCE_DATE_EPOCH that is not a whole number warns once on stderr and falls back to the
// local date.
func TestBadSourceDateEpochWarnsOnce(t *testing.T) {
	var se bytes.Buffer
	s := &session{c: cli.IO{Stderr: &se, Env: []string{"SOURCE_DATE_EPOCH=yesterday"}}}
	d1, d2 := s.exportDate(), s.exportDate()
	if d1 != time.Now().Format("2006-01-02") || d1 != d2 {
		t.Fatalf("local date expected, got %q and %q", d1, d2)
	}
	if got := strings.Count(se.String(), "warning: SOURCE_DATE_EPOCH"); got != 1 {
		t.Fatalf("want one warning, got %d: %q", got, se.String())
	}
	se.Reset()
	s = &session{c: cli.IO{Stderr: &se, Env: []string{"SOURCE_DATE_EPOCH=1767225600"}}}
	if s.exportDate() != "2026-01-01" || se.Len() != 0 {
		t.Fatalf("a good value gives 2026-01-01 and no warning: %q", se.String())
	}
}

// envWithPath puts Typst's folder first on PATH, writing the key back as it was spelled.
func TestEnvWithPath(t *testing.T) {
	sep := string(os.PathListSeparator)
	got := envWithPath([]string{"A=1", "PATH=/x", "B=2"}, "/t")
	if got[1] != "PATH=/t"+sep+"/x" || len(got) != 3 {
		t.Fatalf("%v", got)
	}
	if got := envWithPath([]string{"A=1"}, "/t"); got[1] != "PATH=/t" {
		t.Fatalf("no PATH: %v", got)
	}
	if runtime.GOOS == "windows" {
		got := envWithPath([]string{"Path=C:\\x"}, "C:\\t")
		if len(got) != 1 || got[0] != "Path=C:\\t"+sep+"C:\\x" {
			t.Fatalf("Windows Path: %v", got)
		}
	}
}

// A theme name that is no folder is reported as missing from the themes folder, not as a
// folder that lacks a file.
func TestUnknownThemeNamesTheThemesFolder(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(`{"title":"x","theme":"nope"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--out", t.TempDir())
	if r.code != 1 || !strings.Contains(r.errOut, `the theme "nope" is not in`) || strings.Contains(r.errOut, "has no") {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
}

// wd is the working folder a test hands to the command, since only main reads it.
func wd(t testing.TB) string {
	t.Helper()
	d, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// page.skip with "toc" must compile and reach the template: the contents are marked so the
// header and footer can leave those pages bare.
func TestTocSkipReachesTheTemplate(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := t.TempDir()
	testutil.CopyDir(t, testutil.Workspace(), ws)
	ms := filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json")
	orig, err := os.ReadFile(ms)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(orig), `"skip": ["first"]`, `"skip": ["toc"]`, 1)
	if err := os.WriteFile(ms, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var so, se bytes.Buffer
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: env, WorkDir: wd(t), TempDir: os.TempDir()}
	_, settingsJSON, _, err := StageFiles(c, ws, cfg, "chili-book", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"skip": [`, `"toc"`} {
		if !strings.Contains(settingsJSON, want) {
			t.Errorf("settings.json lacks %s:\n%s", want, settingsJSON)
		}
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
}

// With no --out, export writes to the workspace outDir as <doc>/<version>/.
func TestExportDefaultsToOutDir(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := t.TempDir()
	testutil.CopyDir(t, testutil.Workspace(), ws)
	os.RemoveAll(filepath.Join(ws, "exports"))
	os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte(`{"outDir": "pubs"}`), 0o644)
	if r := call(t, env, cfg, "chili-book", "v1", "--workspace", ws, "--format", "pdf"); r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
	}
	if _, err := os.Stat(filepath.Join(ws, "pubs", "chili-book", "chili-book-v1.pdf")); err != nil {
		t.Error(err)
	}
}

// srcDir moves where export looks for docs, by name and when it exports every doc.
func TestSrcDirIsHonouredByExport(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	if err := os.Rename(filepath.Join(ws, "documents"), filepath.Join(ws, "docs-here")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(ws, "work.smit.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfgJSON := strings.Replace(string(b), `"srcDir": "documents"`, `"srcDir": "docs-here"`, 1)
	if cfgJSON == string(b) {
		t.Fatal(`the sample workspace file has no "srcDir": "documents" to change`)
	}
	if err := os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte(cfgJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	// A role's references are relative to the workspace and start with the old srcDir; the
	// rename moved the files, so a real user moves the references with them. The test does.
	refs, err := filepath.Glob(filepath.Join(ws, "roles", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range refs {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var r map[string]any
		if json.Unmarshal(b, &r) != nil {
			continue
		}
		list, _ := r["references"].([]any)
		changed := false
		for i, v := range list {
			ref, _ := v.(string)
			if strings.HasPrefix(ref, "documents/") {
				list[i] = "docs-here/" + strings.TrimPrefix(ref, "documents/")
				changed = true
			}
		}
		if !changed {
			continue
		}
		nb, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, append(nb, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--out", out, "--format", "pdf"); r.code != 0 {
		t.Fatalf("by name: exit %d\n%s", r.code, r.errOut)
	}
	if _, err := os.Stat(filepath.Join(out, "chili-book", "chili-book-v1.pdf")); err != nil {
		t.Error(err)
	}
	if r := call(t, env, cfg, "nonesuch", "--workspace", ws, "--out", out); r.code != 2 {
		t.Errorf("an unknown doc: exit %d", r.code)
	}
	all := t.TempDir()
	if r := call(t, env, cfg, "--workspace", ws, "--out", all, "--format", "pdf"); r.code != 0 {
		t.Fatalf("every doc: exit %d\n%s", r.code, r.errOut)
	}
	for _, d := range []string{"chili-book", "chili-card"} {
		if _, err := os.Stat(filepath.Join(all, d, d+"-v1.pdf")); err != nil {
			t.Errorf("%s was not exported: %v", d, err)
		}
	}
}

// A doc that got shorter leaves no page of the longer one, and nothing else in the folder is touched. An
// export that fails leaves the old pages.
func TestShorterDocLeavesNoOldPages(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	folder := filepath.Join(out, "chili-book", "chili-book-v1-png")
	export := func(body string) (code int, names []string) {
		writeManuscript(t, ws, body)
		code = call(t, env, cfg, "chili-book", "--workspace", ws, "--out", out, "--format", "png").code
		ents, _ := os.ReadDir(folder)
		for _, e := range ents {
			names = append(names, strings.TrimPrefix(e.Name(), "chili-book-v1-"))
		}
		return code, names
	}
	if code, got := export("= T\n\none\n#pagebreak()\ntwo\n#pagebreak()\nthree\n"); code != 0 || strings.Join(got, " ") != "1.png 2.png 3.png" {
		t.Fatalf("exit %d: %v", code, got)
	}
	mine := []string{"9.svg", "03.png", "notes-9.png", "x9.png"}
	for _, n := range mine {
		writeFile(t, filepath.Join(folder, "chili-book-v1-"+n), "mine")
	}
	writeFile(t, filepath.Join(folder, "chili-book-v2-9.png"), "mine")
	if code, got := export("= T\n\n#nothing-of-this-name()\n"); code == 0 || !strings.Contains(strings.Join(got, " "), "3.png 9.svg") {
		t.Errorf("a failed export: exit %d: %v", code, got)
	}
	if code, got := export("= T\n\none\n"); code != 0 || strings.Join(got, " ") != "03.png 1.png 9.svg notes-9.png x9.png chili-book-v2-9.png" {
		t.Errorf("exit %d: %v", code, got)
	}
}
