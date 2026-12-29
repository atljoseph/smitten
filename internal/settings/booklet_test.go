package settings

import (
	"path/filepath"
	"testing"
)

// A booklet's page is half of the pdf's paper, so two fill the sheet. A small or unknown paper is
// already the page, and the booklet's own options win.
func TestBookletTakesThePdfsOptionsOnHalfThePaper(t *testing.T) {
	type m = map[string]any
	for name, c := range map[string]struct {
		formats map[string]map[string]any
		paper   string
	}{
		"no pdf options": {map[string]map[string]any{"pdf": {}}, "us-digest"},
		"letter":         {map[string]map[string]any{"pdf": {"papersize": "us-letter"}}, "us-digest"},
		"a4":             {map[string]map[string]any{"pdf": {"papersize": "a4"}}, "a5"},
		"small already":  {map[string]map[string]any{"pdf": {"papersize": "us-digest"}, Booklet: {}}, "us-digest"},
		"its own":        {map[string]map[string]any{"pdf": {"papersize": "a4"}, Booklet: {"papersize": "a6"}}, "a6"},
	} {
		if got := (Settings{Formats: c.formats}).OptionsFor(Booklet)["papersize"]; got != c.paper {
			t.Errorf("%s: %v, want %s", name, got, c.paper)
		}
	}
	s := Settings{Formats: map[string]map[string]any{"pdf": m{"lang": "fr", "papersize": "us-letter"}, Booklet: m{"page": false}}}
	if got := s.OptionsFor(Booklet); got["lang"] != "fr" || got["page"] != false {
		t.Errorf("the options are not joined: %v", got)
	}
	if s.Formats["pdf"]["papersize"] != "us-letter" {
		t.Error("the pdf's own options changed")
	}
}

func TestPngAndBookletNeedOnlyThePdf(t *testing.T) {
	pdf := Settings{Formats: map[string]map[string]any{"pdf": {}}}
	html := Settings{Formats: map[string]map[string]any{"html": {}}}
	for f, want := range map[string]bool{"pdf": true, "png": true, Booklet: true, "svg": false, "html": false} {
		if got := pdf.CanExport(f); got != want {
			t.Errorf("with pdf, %s: %v, want %v", f, got, want)
		}
	}
	if html.CanExport(Booklet) || html.CanExport("png") {
		t.Error("a doc with no pdf was given its pages")
	}
}

// The booklet is a PDF beside the pdf, under a name of its own.
func TestBookletHasItsOwnFile(t *testing.T) {
	out := t.TempDir()
	if got := filepath.Base(ExportFile(out, "menu-v1", BookletSeq)); got != "menu-v1-booklet-seq.pdf" {
		t.Errorf("booklet-seq: %s", got)
	}
	if got := filepath.Base(ExportFile(out, "menu-v1", Booklet)); got != "menu-v1-booklet.pdf" {
		t.Errorf("the file is %s", got)
	}
	write(t, ExportFile(out, "menu-v1", Booklet), "")
	if !HasExports(out, "menu", "v1") {
		t.Error("the booklet does not count as an export")
	}
}
