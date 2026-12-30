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
		"small already":  {map[string]map[string]any{"pdf": {"papersize": "us-digest"}, PDFBooklet: {}}, "us-digest"},
		"its own":        {map[string]map[string]any{"pdf": {"papersize": "a4"}, PDFBooklet: {"papersize": "a6"}}, "a6"},
	} {
		if got := (Settings{Formats: c.formats}).OptionsFor(PDFBooklet)["papersize"]; got != c.paper {
			t.Errorf("%s: %v, want %s", name, got, c.paper)
		}
	}
	s := Settings{Formats: map[string]map[string]any{"pdf": m{"lang": "fr", "papersize": "us-letter"}, PDFBooklet: m{"page": false}}}
	if got := s.OptionsFor(PDFBooklet); got["lang"] != "fr" || got["page"] != false {
		t.Errorf("the options are not joined: %v", got)
	}
	if s.Formats["pdf"]["papersize"] != "us-letter" {
		t.Error("the pdf's own options changed")
	}
}

func TestPngAndBookletNeedOnlyThePdf(t *testing.T) {
	pdf := Settings{Formats: map[string]map[string]any{"pdf": {}}}
	html := Settings{Formats: map[string]map[string]any{"html": {}}}
	for f, want := range map[string]bool{"pdf": true, "png": true, PDFBooklet: true, "svg": false, "html": false} {
		if got := pdf.CanExport(f); got != want {
			t.Errorf("with pdf, %s: %v, want %v", f, got, want)
		}
	}
	if html.CanExport(PDFBooklet) || html.CanExport("png") {
		t.Error("a doc with no pdf was given its pages")
	}
}

// The booklet is a PDF beside the pdf, under a name of its own.
func TestBookletHasItsOwnFile(t *testing.T) {
	out := t.TempDir()
	if got := filepath.Base(ExportFile(out, "menu-v1", PDFBookletSeq)); got != "menu-v1-booklet-seq.pdf" {
		t.Errorf("pdf-booklet-seq: %s", got)
	}
	if got := filepath.Base(ExportFile(out, "menu-v1", PDFBooklet)); got != "menu-v1-booklet.pdf" {
		t.Errorf("the file is %s", got)
	}
	write(t, ExportFile(out, "menu-v1", PDFBooklet), "")
	if !HasExports(out, "menu", "v1") {
		t.Error("the booklet does not count as an export")
	}
}

// The pictures of a booklet are its own pages: they take its options, need only the pdf, and go in a folder
// that counts as an export.
func TestBookletPicturesFollowTheBooklet(t *testing.T) {
	type m = map[string]any
	s := Settings{Formats: map[string]map[string]any{"pdf": m{"papersize": "us-letter"}, PDFBooklet: m{"lang": "fr"}, PDFBookletSeq: m{"lang": "de"}, PNGBookletSeq: m{"page": false}}}
	if got := s.OptionsFor(PNGBooklet); got["papersize"] != "us-digest" || got["lang"] != "fr" {
		t.Errorf("png-booklet: %v", got)
	}
	if got := s.OptionsFor(PNGBookletSeq); got["papersize"] != "us-digest" || got["lang"] != "de" || got["page"] != false {
		t.Errorf("png-booklet-seq: %v", got)
	}
	for _, f := range []string{PNGBooklet, PNGBookletSeq} {
		if !(Settings{Formats: map[string]map[string]any{"pdf": {}}}).CanExport(f) || !ValidFormat(f) || !PageFormat(f) || ThemeFile(f) != "template.typ" {
			t.Errorf("%s is not a format of its own", f)
		}
		out := t.TempDir()
		write(t, filepath.Join(ExportFolder(out, "menu-v1", f), PageName("menu-v1", f)+"-1.png"), "")
		if !HasExports(out, "menu", "v1") {
			t.Errorf("%s does not count as an export", f)
		}
	}
}

// png and svg are the pdf's pages as pictures: listed or not they start from the pdf's options, and
// their own win.
func TestPicturesOfThePagesTakeThePdfsOptions(t *testing.T) {
	type m = map[string]any
	pdf := m{"papersize": "a5", "lang": "fr"}
	for _, f := range []string{"png", "svg"} {
		for name, c := range map[string]struct {
			own         m
			paper, lang string
		}{
			"not listed":    {nil, "a5", "fr"},
			"listed":        {m{}, "a5", "fr"},
			"its own paper": {m{"papersize": "a4"}, "a4", "fr"},
			"its own lang":  {m{"lang": "de"}, "a5", "de"},
		} {
			s := Settings{Formats: map[string]map[string]any{"pdf": pdf}}
			if c.own != nil {
				s.Formats[f] = c.own
			}
			got := s.OptionsFor(f)
			if got["papersize"] != c.paper || got["lang"] != c.lang {
				t.Errorf("%s, %s: %v, want %s and %s", f, name, got, c.paper, c.lang)
			}
		}
	}
	if len(pdf) != 2 || pdf["papersize"] != "a5" || pdf["lang"] != "fr" {
		t.Errorf("the pdf's own options changed: %v", pdf)
	}
	alone := Settings{Formats: map[string]map[string]any{"png": m{"papersize": "a4"}}}
	if got := alone.OptionsFor("png")["papersize"]; got != "a4" {
		t.Errorf("a png with no pdf: %v", got)
	}
}
