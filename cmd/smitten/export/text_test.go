package export

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	lp "github.com/ledongthuc/pdf"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"

	"smitten/internal/testutil"
)

func utf16be(s string) []byte {
	var b []byte
	for _, u := range utf16.Encode([]rune(s)) {
		b = append(b, byte(u>>8), byte(u))
	}
	return b
}

// renamed is a font file with one name in it changed for another of the same length, in both of the ways
// a font writes its names.
func renamed(t *testing.T, b []byte, from, to string) []byte {
	t.Helper()
	if len(from) != len(to) || !bytes.Contains(b, utf16be(from)) {
		t.Fatalf("the font does not name %q", from)
	}
	return bytes.ReplaceAll(bytes.ReplaceAll(b, utf16be(from), utf16be(to)), []byte(from), []byte(to))
}

// ownFont puts a font in the workspace's fonts folder, with one name in it changed for another of the
// same length, and returns the file's bytes.
func ownFont(t *testing.T, ws string, b []byte, from, to string) []byte {
	t.Helper()
	b = renamed(t, b, from, to)
	dir := filepath.Join(ws, "fonts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "own.ttf"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return b
}

// textDoc is the sample workspace with a short document and the text setting given.
func textDoc(t *testing.T, text map[string]any) string {
	t.Helper()
	ws := copySample(t)
	writeManuscript(t, ws, "= One\n\n== Two\n\nplain *bold* #text(size: 33pt)[big]\n")
	editManuscriptJSON(t, ws, func(m map[string]any) {
		m["formats"] = map[string]any{"pdf": map[string]any{}, "svg": map[string]any{}, "html": map[string]any{}, "epub": map[string]any{}}
		if text != nil {
			m["text"] = text
		}
	})
	return ws
}

func exportOne(t *testing.T, ws, format string) string {
	t.Helper()
	env, cfg := setup(t)
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", format, "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	return filepath.Join(out, "chili-book", "v1", "chili-book."+format)
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// With no text setting the theme's font stays; with one, the PDF carries the font named.
func TestTextFontReachesThePDF(t *testing.T) {
	testutil.RequireTools(t)
	if pdf := read(t, exportOne(t, textDoc(t, nil), "pdf")); !strings.Contains(pdf, "LibertinusSerif") || strings.Contains(pdf, "GoRegular") {
		t.Error("with no text setting the theme's font must stay")
	}
	pdf := read(t, exportOne(t, textDoc(t, map[string]any{"font": "Go"}), "pdf"))
	if !strings.Contains(pdf, "GoRegular") || !strings.Contains(pdf, "Go-Bold") {
		t.Error("the PDF does not carry Go, regular and bold")
	}
}

// The sizes reach the page, and a size written in a section still wins.
func TestTextSizesReachThePage(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := textDoc(t, map[string]any{"size": "13pt", "h1": "29pt", "h2": "21pt"})
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	sizes := map[string]float64{}
	f, r, err := lp.Open(filepath.Join(out, "chili-book", "v1", "chili-book.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, c := range r.Page(1).Content().Text {
		sizes[c.S] = max(sizes[c.S], c.FontSize)
	}
	for char, want := range map[string]float64{"O": 29, "T": 21, "p": 13, "g": 33} {
		if got := sizes[char]; got < want-0.1 || got > want+0.1 {
			t.Errorf("%q is %vpt, want %v", char, got, want)
		}
	}
}

// A font file in the workspace's fonts folder can be named with no other setting.
func TestWorkspaceFontIsFound(t *testing.T) {
	testutil.RequireTools(t)
	ws := textDoc(t, map[string]any{"font": "Go Mine"})
	own := ownFont(t, ws, gomono.TTF, "Go Mono", "Go Mine")
	page := read(t, exportOne(t, ws, "html"))
	if !strings.Contains(page, base64.StdEncoding.EncodeToString(own)) {
		t.Error("the html does not carry the workspace's font")
	}
}

// When the workspace and the user's fonts folder hold a font of one name, the workspace's is used, in the PDF and in
// the html.
func TestWorkspaceFontWins(t *testing.T) {
	testutil.RequireTools(t)
	ws := textDoc(t, map[string]any{"font": "Go"})
	own := ownFont(t, ws, goregular.TTF, "GoRegular", "GoSpecial")
	if pdf := read(t, exportOne(t, ws, "pdf")); !strings.Contains(pdf, "GoSpecial") || strings.Contains(pdf, "GoRegular") {
		t.Error("the PDF must carry the workspace's regular face, not the other one")
	}
	page := read(t, exportOne(t, ws, "html"))
	if !strings.Contains(page, base64.StdEncoding.EncodeToString(own)) || strings.Contains(page, base64.StdEncoding.EncodeToString(goregular.TTF)) {
		t.Error("the html must carry the workspace's regular face, not the other one")
	}
}

// The html and the epub hold the font files and the sizes; the epub's style sheet points at files that
// are in the book.
func TestTextReachesHTMLAndEPUB(t *testing.T) {
	testutil.RequireTools(t)
	ws := textDoc(t, map[string]any{"font": "Go", "size": "13pt", "h1": "29pt"})
	page := read(t, exportOne(t, ws, "html"))
	for _, want := range []string{"@font-face", `font-family: "Go"`, "font-size: 13pt", "font-size: 29pt"} {
		if !strings.Contains(page, want) {
			t.Errorf("the html lacks %s", want)
		}
	}
	if strings.Contains(page, `url("fonts/`) || strings.Contains(page, "url(fonts/") {
		t.Error("the html names a font file outside itself")
	}
	book := zipText(t, exportOne(t, ws, "epub"))
	fonts, css := 0, ""
	for name, text := range book {
		if strings.HasSuffix(name, ".ttf") {
			fonts++
		}
		if strings.HasSuffix(name, ".css") {
			css += text
		}
	}
	if fonts != 4 || !strings.Contains(css, "font-size: 29pt") {
		t.Errorf("the epub holds %d font files, want 4; css:\n%s", fonts, css)
	}
	for _, part := range strings.Split(css, `url("../`)[1:] {
		file, _, _ := strings.Cut(part, `"`)
		if _, ok := book["EPUB/"+file]; !ok {
			t.Errorf("the style sheet names %s, which is not in the epub", file)
		}
	}
}

// An easy name stands for the font's own, and a font that is not there is a note with the command that
// gets it: the export goes on. A font in the user's own fonts folder is found from every workspace.
func TestEasyFontNameAndTheUsersFolder(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := textDoc(t, map[string]any{"font": "smit-modern"})
	run := func() (string, string) {
		out := t.TempDir()
		r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out)
		if r.code != 0 {
			t.Fatalf("exit %d: %s", r.code, r.errOut)
		}
		return read(t, filepath.Join(out, "chili-book", "v1", "chili-book.html")), r.errOut
	}
	if page, _ := run(); !strings.Contains(page, `font-family: "Inter"`) {
		t.Error("smit-modern does not stand for Inter")
	}
	dir := filepath.Join(filepath.Dir(cfg), "fonts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	own := renamed(t, gomono.TTF, "Go Mono", "Go Mine")
	editManuscriptJSON(t, ws, func(m map[string]any) { m["text"] = map[string]any{"font": "Go Mine"} })
	if _, note := run(); !strings.Contains(note, `smitten install fonts "Go Mine"`) {
		t.Errorf("no note with the command: %s", note)
	}
	if err := os.WriteFile(filepath.Join(dir, "own.ttf"), own, 0o644); err != nil {
		t.Fatal(err)
	}
	if page, note := run(); !strings.Contains(page, base64.StdEncoding.EncodeToString(own)) || strings.Contains(note, "note:") {
		t.Errorf("a font in the user's fonts folder is not used: %s", note)
	}
}

// A font that is nowhere never stops an export: the text is drawn in the default font.
func TestUnknownFontStillExports(t *testing.T) {
	testutil.RequireTools(t)
	if pdf := read(t, exportOne(t, textDoc(t, map[string]any{"font": "Nonexistent Fontface"}), "pdf")); !strings.Contains(pdf, "LibertinusSerif") {
		t.Error("the PDF does not fall back to the default font")
	}
}
