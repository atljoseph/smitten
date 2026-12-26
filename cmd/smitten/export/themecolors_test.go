package export

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

const themeBody = "= Colour\n\n#table(columns: 2, [a], [b])\n\n#todo[word]\n\n```\ncode\n```\n\n#rect(fill: swatch(\"planning\"))[p]\n"

func writeThemeDoc(t *testing.T, ms string) string {
	t.Helper()
	ws := copySample(t)
	writeManuscript(t, ws, themeBody)
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	return ws
}

// The theme owns the table rule, the To-do bar and the code fill, and #swatch draws a named colour.
// Set, each shows on the page; unset, the table rule is #e2e2e2, the bar #cccccc and a code block has no fill.
func TestThemeColorsReachThePDFPage(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	set := `{"title":"T","colors":{"tableRule":"#aa0011","note":"#0b5345","codeFill":"#f5f5f2","named":{"planning":"#1757ac"}},"formats":{"svg":{}}}`
	unset := `{"title":"T","colors":{"named":{"planning":"#1757ac"}},"formats":{"svg":{}}}`
	for _, c := range []struct {
		ms   string
		want map[string]bool
	}{
		{set, map[string]bool{`stroke="#aa0011"`: true, `fill="#0b5345"`: true, `fill="#f5f5f2"`: true, `fill="#1757ac"`: true, `stroke="#e2e2e2"`: false, `fill="#cccccc"`: false}},
		{unset, map[string]bool{`stroke="#aa0011"`: false, `stroke="#e2e2e2"`: true, `fill="#cccccc"`: true, `fill="#f5f5f2"`: false, `fill="#1757ac"`: true}},
	} {
		ws := writeThemeDoc(t, c.ms)
		out := t.TempDir()
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "svg", "--out", out); r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.errOut)
		}
		svg, err := os.ReadFile(filepath.Join(out, "chili-book", "chili-book-v1-svg", "chili-book-v1-1.svg"))
		if err != nil {
			t.Fatal(err)
		}
		for k, want := range c.want {
			if has := strings.Contains(string(svg), k); has != want {
				t.Errorf("%s: the page has %s = %v, want %v", c.ms, k, has, want)
			}
		}
	}
}

// A swatch the manuscript does not name stops the export, and the Typst error names it.
func TestUnknownSwatchStopsTheExport(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := writeThemeDoc(t, `{"title":"T","colors":{"named":{"planing":"#1757ac"}},"formats":{"pdf":{}}}`)
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", t.TempDir())
	if r.code == 0 || !strings.Contains(r.errOut, "unknown swatch planning") {
		t.Errorf("exit %d, want a failure naming the swatch: %s", r.code, r.errOut)
	}
}

// The To-do note keeps its bar in html and in docx, where Pandoc cannot see a hand-drawn block: html
// gets a div of class todo with the rule of style.css and the note colour, docx the Todo style, which
// has a left border.
func TestTodoKeepsItsBarInHTMLAndDocx(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := writeThemeDoc(t, `{"title":"T","colors":{"note":"#0b5345","named":{"planning":"#1757ac"}},"formats":{"html":{},"docx":{}}}`)
	out := t.TempDir()
	for _, f := range []string{"html", "docx"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	dir := out
	page, err := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<div class="todo"`, `.todo { border-left: 3px solid #cccccc;`, `.todo { border-left-color: #0b5345; }`, "<strong>To do:</strong> word"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the html lacks %s", want)
		}
	}
	if strings.Contains(string(page), "smitten-todo") {
		t.Error("the html keeps the lib's marker")
	}
	zr, err := zip.OpenReader(filepath.Join(dir, "chili-book", "chili-book-v1.docx"))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	parts := map[string]string{}
	for _, f := range zr.File {
		if f.Name == "word/document.xml" || f.Name == "word/styles.xml" {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			b, _ := io.ReadAll(rc)
			rc.Close()
			parts[f.Name] = string(b)
		}
	}
	if !strings.Contains(parts["word/document.xml"], `<w:pStyle w:val="Todo"`) {
		t.Error("no paragraph of the docx has the Todo style")
	}
	st := parts["word/styles.xml"]
	i := strings.Index(st, `w:styleId="Todo"`)
	if i < 0 || !strings.Contains(st[i:i+strings.Index(st[i:], "</w:style>")], "<w:pBdr>") || !strings.Contains(st[i:], `<w:left w:val="single"`) {
		t.Error("the Todo style of the docx has no left border")
	}
}

func TestMarkTodoLeavesOtherDivsAlone(t *testing.T) {
	span := map[string]any{"t": "Span", "c": []any{[]any{"smitten-todo", []any{}, []any{}}, []any{}}}
	str := map[string]any{"t": "Str", "c": "x"}
	div := func(class string, first any) map[string]any {
		return map[string]any{"t": "Div", "c": []any{[]any{"", []any{class}, []any{}}, []any{map[string]any{"t": "Para", "c": []any{first, str}}}}}
	}
	for _, c := range []struct {
		div  map[string]any
		want string
	}{{div("rect", span), "todo"}, {div("rect", str), "rect"}, {div("other", span), "other"}} {
		markTodo(c.div)
		attr := c.div["c"].([]any)[0].([]any)
		if got := attr[1].([]any)[0]; got != c.want {
			t.Errorf("class %v, want %s", got, c.want)
		}
	}
}
