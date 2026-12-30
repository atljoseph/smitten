package vet

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// A papersize that no page has is reported, with the file that sets it and the size the pages are.
// A page that has it, in either direction, is enough, and a size the workspace sets for every doc is not
// this doc's to answer for.
func TestAPapersizeThatDoesNothingIsReported(t *testing.T) {
	testutil.RequireTools(t)
	const a5 = `"formats":{"pdf":{"papersize":"a5"}}`
	const own = "#set page(width: 4in, height: 6in)\n= Hi\n\nWords.\n"
	const plain = "= Hi\n\nWords.\n"
	for name, c := range map[string]struct {
		workspace, doc, manuscript, text string
		file, says                       string // "" when nothing is reported
	}{
		"the doc sets its page":   {`{}`, `{"current":"v1"}`, `{"title":"D",` + a5 + `}`, own, "manuscript.smit.json", "4 by 6 inches"},
		"set in doc.smit.json":    {`{}`, `{"current":"v1",` + a5 + `}`, `{"title":"D"}`, own, "../doc.smit.json", `"a5"`},
		"the theme sets its page": {`{}`, `{"current":"v1"}`, `{"title":"D","theme":"smit-slides",` + a5 + `}`, plain, "manuscript.smit.json", "smit-slides"},
		"obeyed":                  {`{}`, `{"current":"v1"}`, `{"title":"D",` + a5 + `}`, plain, "", ""},
		"every page on its side":  {`{}`, `{"current":"v1"}`, `{"title":"D",` + a5 + `}`, "#set page(flipped: true)\n" + plain, "", ""},
		"one odd page":            {`{}`, `{"current":"v1"}`, `{"title":"D",` + a5 + `}`, "#page(width: 4in, height: 6in)[Cover]\n" + plain, "", ""},
		"only the workspace's":    {`{` + a5 + `}`, `{"current":"v1"}`, `{"title":"D"}`, own, "", ""},
		"no papersize":            {`{}`, `{"current":"v1"}`, `{"title":"D","formats":{"pdf":{}}}`, own, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			ws := t.TempDir()
			write(t, filepath.Join(ws, "work.smit.json"), c.workspace)
			write(t, filepath.Join(ws, "documents", "doc", "doc.smit.json"), c.doc)
			write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json"), c.manuscript)
			write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.typ"), c.text)
			code, r := vetReport(t, ws)
			if code != 0 {
				t.Fatalf("exit %d, %v", code, r.Errors)
			}
			var found int
			for _, w := range r.Warnings {
				if w.Rule != "unused-papersize" {
					continue
				}
				found++
				if w.File != c.file || !strings.Contains(w.Message, c.says) {
					t.Errorf("got %s: %s, want %s and %q", w.File, w.Message, c.file, c.says)
				}
			}
			if want := map[bool]int{true: 1, false: 0}[c.file != ""]; found != want {
				t.Errorf("%d unused-papersize warnings, want %d: %v", found, want, r.Warnings)
			}
		})
	}
}

// A papersize Typst does not know stops the export, so vet says so too.
func TestAPapersizeTypstDoesNotKnowIsAnError(t *testing.T) {
	testutil.RequireTools(t)
	ws := t.TempDir()
	write(t, filepath.Join(ws, "work.smit.json"), `{}`)
	write(t, filepath.Join(ws, "documents", "doc", "doc.smit.json"), `{"current":"v1"}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json"), `{"title":"D","formats":{"pdf":{"papersize":"letter"}}}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.typ"), "= Hi\n")
	code, r := vetReport(t, ws)
	if code != 1 || len(r.Errors) != 1 || r.Errors[0].Rule != "bad-option" || r.Errors[0].File != "manuscript.smit.json" || !strings.Contains(r.Errors[0].Message, `"letter"`) {
		t.Errorf("exit %d, %v", code, r.Errors)
	}
}
