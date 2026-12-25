package smitten

import (
	"encoding/json"
	"strings"
	"testing"

	"smitten/internal/names"
)

// export formats list prints one line per format in export order: the program, the theme file
// and the built-in themes that make it.
func TestExportFormatsList(t *testing.T) {
	e := newEnv(t)
	code, out, errOut := e.run("export", "formats", "list")
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	var got []string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		got = append(got, strings.Join(strings.Fields(l), " "))
	}
	want := []string{
		"pdf Typst template.typ smith-card, smith-default, smith-program",
		"png Typst template.typ smith-card, smith-default, smith-program",
		"svg Typst template.typ smith-card, smith-default, smith-program",
		"html Pandoc style.css smith-card, smith-default, smith-program",
		"docx Pandoc reference.docx smith-default",
		"pptx Pandoc reference.pptx smith-default",
		"epub Pandoc style.css smith-card, smith-default, smith-program",
		"md Pandoc none smith-card, smith-default, smith-program",
		"adoc Pandoc none smith-card, smith-default, smith-program",
		"txt Pandoc none smith-card, smith-default, smith-program",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	code, out, _ = e.run("export", "formats", "list", "--json")
	var rows []struct {
		Format, Program, ThemeFile string
		Themes                     []string
	}
	if err := json.Unmarshal([]byte(out), &rows); err != nil || code != 0 || len(rows) != 10 || rows[4].Format != "docx" || rows[4].Program != "Pandoc" || strings.Join(rows[4].Themes, ",") != "smith-default" {
		t.Errorf("--json: %d %v %s", code, err, out)
	}
	if code, _, _ := e.run("export", "formats", "list", "extra"); code != 2 {
		t.Errorf("an argument: exit %d", code)
	}
}

// The word after export, vet and config that a command reads as a verb is a name no doc may take.
func TestEveryVerbOfADocCommandIsAReservedDocName(t *testing.T) {
	for cmd, g := range subs {
		for _, w := range verbWords(g) {
			if !names.In(w, names.ReservedDocs) {
				t.Errorf("%s %s is a verb, but %q is not in names.ReservedDocs", cmd, w, w)
			}
		}
	}
}
