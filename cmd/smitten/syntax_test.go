package smitten

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"smitten/internal/assemble"
	"smitten/internal/pdf"
	"smitten/internal/snippets"
	"smitten/internal/testutil"
)

func TestSyntaxListGoesDownByBranchAndType(t *testing.T) {
	e := newEnv(t)
	for args, want := range map[string][]string{
		"":              {"smitten  11  ", "typst  29  "},
		"smitten":       {"pic  ", "assets.smit.json  "},
		"typst":         {"tables  5  table, ", "layout  11  ", "styling  6  "},
		"typst tables":  {"table  A two", "table-header  A table"},
		"all":           {"== smitten: works only in smitten\n", "\n== typst: ", "\ngrid  layout  "},
		"--all":         {"== smitten: works only in smitten\n", "\n== typst: "},
		"typst all":     {"== typst: ", "\nescapes  "},
		"typst --all":   {"typst: "},
		"smitten --all": {"smitten: "},
	} {
		code, out, se := e.run(append([]string{"syntax", "list"}, strings.Fields(args)...)...)
		if code != 0 {
			t.Errorf("list %s: %d %s", args, code, se)
		}
		out = testutil.Cells(out)
		for _, w := range want {
			if !strings.Contains(out, w) {
				t.Errorf("list %s lacks %q:\n%s", args, w, out)
			}
		}
		if strings.HasPrefix(args, "typst") && strings.Contains(out, "landscape  ") || strings.HasPrefix(args, "smitten") && strings.Contains(out, "table-header") {
			t.Errorf("list %s mixes the branches:\n%s", args, out)
		}
	}
	for _, args := range []string{"nope", "typst nope", "smitten tables", "typst tables more"} {
		if code, out, se := e.run(append([]string{"syntax", "list"}, strings.Fields(args)...)...); code != 2 || out != "" || !strings.Contains(se, "tables|layout") {
			t.Errorf("list %s: %d %q %q", args, code, out, se)
		}
	}
	var rows []struct{ Branch, Type, Name string }
	_, out, _ := e.run("syntax", "list", "typst", "forms", "--json")
	if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != 3 || rows[1].Name != "tick-list" || rows[1].Type != "forms" || rows[1].Branch != "typst" {
		t.Errorf("--json: %v %s", err, out)
	}
}

func TestSyntaxFind(t *testing.T) {
	e := newEnv(t)
	for words, want := range map[string]string{"merge": "table-spans", "CHECKBOX": "tick-list", "table sideways": "landscape", "color": "swatch", "descent": "big-text", "expression plus": "helper"} {
		if code, out, se := e.run(append([]string{"syntax", "find"}, strings.Fields(words)...)...); code != 0 || !strings.Contains(out, want) {
			t.Errorf("find %s: %d %q %q", words, code, out, se)
		}
	}
	if code, out, se := e.run("syntax", "find", "zebra"); code != 1 || out != "" || !strings.Contains(se, "zebra") {
		t.Errorf("no match: %d %q %q", code, out, se)
	}
	if code, out, _ := e.run("syntax", "find", "zebra", "--json"); code != 0 || out != "[]\n" {
		t.Errorf("no match --json: %d %q", code, out)
	}
	if code, _, _ := e.run("syntax", "find"); code != 2 {
		t.Errorf("no word: %d", code)
	}
}

func TestSyntaxTry(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	for _, name := range []string{"table-spans", "title-page", "go"} { // go is made by export, the others by Typst alone
		code, out, se := e.run("syntax", "try", name)
		file := strings.TrimSpace(out)
		if b, err := os.ReadFile(file); code != 0 || err != nil || !strings.HasPrefix(string(b), "\x89PNG") || filepath.Base(file) != name+".png" {
			t.Errorf("try %s: %d %q %q %v", name, code, out, se, err)
		}
	}
	if code, out, se := e.run("syntax", "try", "nope"); code != 2 || out != "" || !strings.Contains(se, "syntax find") {
		t.Errorf("unknown: %d %q %q", code, out, se)
	}
}

func TestSyntaxGallery(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	dest := filepath.Join(e.work, "g.pdf")
	code, out, se := e.run("syntax", "gallery", "--out", dest)
	if code != 0 || strings.TrimSpace(out) != dest {
		t.Fatalf("%d %q %q", code, out, se)
	}
	d, err := pdf.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	var text strings.Builder
	for n := 1; n <= d.Pages(); n++ {
		pg, err := d.ReadPage(n, pdf.Options{})
		if err != nil {
			t.Fatal(err)
		}
		text.WriteString(strings.Join(pg.Lines, "\n") + "\n")
	}
	a, b := strings.Index(text.String(), "What smitten adds"), strings.Index(text.String(), "Plain Typst")
	if a < 0 || b < a {
		t.Errorf("the two headings: %d, %d", a, b)
	}
	for _, s := range snippets.All {
		if !strings.Contains(text.String(), s.Name) {
			t.Errorf("no %s in the gallery", s.Name)
		}
	}
	for _, x := range snippets.Examples {
		_, man, _ := e.run("syntax", "show", x.Name)
		for _, o := range x.Options {
			for _, name := range strings.Split(o.Name, ", ") {
				if !strings.Contains(text.String(), name) || !strings.Contains(man, name) && name != "[text]" {
					t.Errorf("%s: the option %s is not in both the gallery and syntax show", x.Name, name)
				}
			}
		}
	}
	if code, _, se := e.run("syntax", "gallery", "smitten", "--out", dest); code != 1 || !strings.Contains(se, "already exists") {
		t.Errorf("a file that exists: %d %q", code, se)
	}
	for _, args := range [][]string{{"nope"}, {"typst", "smitten"}, {"--out", "g.txt"}} {
		if code, out, _ := e.run(append([]string{"syntax", "gallery"}, args...)...); code != 2 || out != "" {
			t.Errorf("gallery %v: %d %q", args, code, out)
		}
	}
}

// The typst branch is plain Typst: each snippet compiles with nothing of smitten, and calls none of it.
// What smitten adds is shown as it is added: every function has an example in the gallery, and every
// option its signature names has a line there.
func TestGalleryShowsEveryFunctionAndOption(t *testing.T) {
	option := regexp.MustCompile(`([a-z-]+):`)
	for _, f := range assemble.LibFuncs {
		i := slices.IndexFunc(snippets.Examples, func(x snippets.Example) bool { return x.Name == f.Name })
		if i < 0 {
			t.Errorf("%s has no example: add it to snippets.Examples", f.Name)
			continue
		}
		var names []string
		for _, o := range snippets.Examples[i].Options {
			names = append(names, strings.Split(o.Name, ", ")...)
		}
		for _, m := range option.FindAllStringSubmatch(f.Signature, -1) {
			if !slices.Contains(names, m[0]) {
				t.Errorf("%s: the gallery has no line for the option %s", f.Name, m[0])
			}
		}
	}
}

// The size of a QR code holds its white border, and each place that names the size says so.
func TestQRSizeSaysItHoldsTheBorder(t *testing.T) {
	e := newEnv(t)
	for _, a := range [][]string{{"qr", "man"}, {"syntax", "show", "qr"}, {"config", "show", "qr"}} {
		if code, out, se := e.run(a...); code != 0 || !strings.Contains(out, "white border") {
			t.Errorf("%v: %d %q %q", a, code, out, se)
		}
	}
}

func TestTypstSnippetsNeedNoSmitten(t *testing.T) {
	testutil.RequireTools(t)
	typst, err := exec.LookPath("typst")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range snippets.All {
		t.Run(s.Name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			in := filepath.Join(dir, "in.typ")
			if err := os.WriteFile(in, []byte(snippets.Text(s.Name)), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command(typst, "compile", in, filepath.Join(dir, "out.pdf")).CombinedOutput(); err != nil || strings.Contains(string(out), "warning") {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}

// The snippets vet clean in a doc, each in a section file of its own, and the html keeps their words.
func TestTypstSnippetsVetAndKeepTheirWords(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	for _, a := range [][]string{{"workspaces", "new", ws, "--name", "mine"}, {"docs", "new", "d", "--as", "v1", "--workspace", ws}} {
		if code, _, se := e.run(append(a, "--config", e.config)...); code != 0 {
			t.Fatal(se)
		}
	}
	ver := filepath.Join(ws, "documents", "d", "v1")
	var includes strings.Builder
	for _, s := range snippets.All {
		put(t, filepath.Join(ver, "sections", s.Name+".typ"), snippets.Text(s.Name))
		includes.WriteString("#include \"sections/" + s.Name + ".typ\"\n")
	}
	put(t, filepath.Join(ver, "manuscript.typ"), includes.String())
	if code, out, se := e.run("vet", "d", "--workspace", ws, "--config", e.config); code != 0 || !strings.Contains(out, "0 errors, 0 warnings") {
		t.Errorf("vet: %d\n%s%s", code, out, se)
	}
	o := filepath.Join(e.work, "out")
	if code, _, se := e.run("export", "d", "--format", "html", "--out", o, "--workspace", ws, "--config", e.config); code != 0 {
		t.Fatal(se)
	}
	b, err := os.ReadFile(filepath.Join(o, "d", "d-v1.html"))
	if err != nil {
		t.Fatal(err)
	}
	// page-one-off, title-page, place, push-apart, columns, bars, cards, footnote
	for _, w := range []string{"Which chili tonight?", "Chili Recipe Book", "Sample menu", "$75", "Pedicures", "Weeknight chili, 50 min", "red, white, and blue", "The Elements of Style, Rule 1."} {
		if !strings.Contains(string(b), w) {
			t.Errorf("the html lost %q", w)
		}
	}
}

// The cover marks are shown as the printed sheet: the back cover left of the front one, and the two
// insides on the other side.
func TestCoverMarksAreShownAsAFoldedSheet(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	for _, name := range []string{"cover", "inner-cover", "inner-cover-opposite"} {
		code, out, se := e.run("syntax", "try", name)
		if files := strings.Fields(out); code != 0 || len(files) != 2 {
			t.Errorf("try %s: %d, %q, %q: want the 2 sides of one sheet", name, code, out, se)
		}
	}
	dest := filepath.Join(t.TempDir(), "g.pdf")
	if code, _, se := e.run("syntax", "gallery", "smitten", "--out", dest); code != 0 {
		t.Fatalf("%d %s", code, se)
	}
	d, err := pdf.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	shown := 0
	for n := 1; n <= d.Pages(); n++ {
		pg, err := d.ReadPage(n, pdf.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if text := strings.Join(pg.Lines, "\n"); strings.Contains(text, "Outside of the sheet") && strings.Contains(text, "Inside of the sheet") {
			shown++
		}
	}
	if shown != 3 {
		t.Errorf("%d pages of the gallery show both sides of a sheet, want one for each mark", shown)
	}
}
