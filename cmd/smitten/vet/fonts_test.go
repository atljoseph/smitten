package vet

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
	"smitten/internal/themeinfo"
	"smitten/internal/tools"
)

// A font that is nowhere is a missing-font warning naming the file that sets it, whether a setting or a
// section names it; one in a fonts folder or of Typst is not. Neither is an error, so the doc still exports.
func TestMissingFontIsAVetWarning(t *testing.T) {
	testutil.RequireTools(t)
	for _, c := range []struct{ ms, body, file string }{
		{`{"title":"T","text":{"font":"Go"}}`, "= T\n", ""},
		{`{"title":"T"}`, "= T\n\n#text(font: \"DejaVu Sans Mono\")[a]\n", ""},
		{`{"title":"T","text":{"font":"Nonexistent Fontface"}}`, "= T\n", "manuscript.smit.json"},
		{`{"title":"T"}`, "= T\n\n#text(font: \"Nonexistent Fontface\")[a]\n", "manuscript.typ"},
	} {
		ws := tinyWorkspace(t)
		dir := filepath.Join(ws, "documents", "d", "v1")
		write(t, filepath.Join(dir, "manuscript.smit.json"), c.ms)
		write(t, filepath.Join(dir, "manuscript.typ"), c.body)
		code, out, se := call(t, testutil.Home(t), "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
		got := ""
		for _, f := range report(t, out).Warnings {
			if f.Rule == "missing-font" {
				got += f.File
				if !strings.Contains(f.Message, "Nonexistent Fontface") || !strings.Contains(f.Message, `smitten install fonts "Nonexistent Fontface"`) {
					t.Errorf("the message must name the font and the command that gets it: %s", f.Message)
				}
			}
		}
		if code != 0 || got != c.file {
			t.Errorf("%s: exit %d, missing-font in %q, want %q\n%s%s", c.ms, code, got, c.file, out, se)
		}
	}
}

// A font Typst carries is in the pdf and not in the html, so vet says so on stderr, with no finding.
func TestTypstFontInHTMLIsANote(t *testing.T) {
	testutil.RequireTools(t)
	for ms, want := range map[string]bool{
		`{"title":"T","text":{"font":"Libertinus Serif"},"formats":{"html":{}}}`:             true,
		`{"title":"T","text":{"font":"Libertinus Serif"},"formats":{"html":false,"pdf":{}}}`: false,
		`{"title":"T","text":{"font":"Go"},"formats":{"html":{}}}`:                           false,
	} {
		ws := tinyWorkspace(t)
		write(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.smit.json"), ms)
		_, out, se := call(t, testutil.Home(t), "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
		if has := strings.Contains(se, "note:") && strings.Contains(se, "Libertinus Serif"); has != want {
			t.Errorf("%s: note = %v, want %v: %s", ms, has, want, se)
		}
		if strings.Contains(out, "missing-font") {
			t.Errorf("%s: a note is no finding: %s", ms, out)
		}
	}
}

// A font only this computer has is allowed: a note says what it means, and it is no finding. A computer
// with no fonts of its own has nothing to try.
func TestComputerFontIsANote(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	var names []string
	for _, n := range themeinfo.NewFinder(tools.Home{Env: testutil.Env(t, home)}, "").Computer() {
		if !strings.HasPrefix(n, ".") && !strings.ContainsAny(n, `"\\`) {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return
	}
	ws := tinyWorkspace(t)
	write(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.smit.json"), `{"title":"T","text":{"font":"`+names[0]+`"}}`)
	code, out, se := call(t, home, "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
	if code != 0 || strings.Contains(out, "missing-font") || !strings.Contains(se, "note:") || !strings.Contains(se, names[0]) {
		t.Errorf("exit %d\n%s%s", code, out, se)
	}
}

// An easy name works in the text setting only: in a section Typst does not know it, so vet gives the
// font's own name.
func TestEasyFontNameInASectionIsMissing(t *testing.T) {
	testutil.RequireTools(t)
	ws := tinyWorkspace(t)
	write(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.typ"), "= T\n\n#text(font: \"smit-book\")[a]\n")
	_, out, _ := call(t, testutil.Home(t), "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
	for _, f := range report(t, out).Warnings {
		if f.Rule == "missing-font" && strings.Contains(f.Message, "Source Serif 4") {
			return
		}
	}
	t.Errorf("no missing-font that names Source Serif 4: %s", out)
}
