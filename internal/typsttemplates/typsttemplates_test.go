package typsttemplates

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// licenseText holds a sentence that only that license's full text has.
var licenseText = map[string][]string{
	"MIT-0": {"MIT No Attribution", "Permission is hereby granted, free of charge", "THE SOFTWARE IS PROVIDED \"AS IS\""},
}

func TestTheTemplatesAreCarried(t *testing.T) {
	got := strings.Join(Names(), ",")
	if want := "appreciated-letter,booklet,brochure,business-cards,card-sheet,certificate,charged-ieee,checklist,flyer,plain-sheet,program,slides,study-card"; got != want {
		t.Errorf("names = %s, want %s", got, want)
	}
	kinds := map[string]string{"appreciated-letter": "letter", "charged-ieee": "paper",
		"plain-sheet": "sheet", "flyer": "flyer", "checklist": "checklist", "program": "program", "study-card": "card",
		"certificate": "certificate", "brochure": "brochure", "slides": "slides", "card-sheet": "cards", "business-cards": "cards", "booklet": "booklet"}
	themes := map[string]string{"program": "smit-program", "study-card": "smit-card",
		"brochure": "smit-brochure", "slides": "smit-slides", "booklet": "smit-booklet"}
	for _, i := range List() {
		if i.Kind != kinds[i.Name] || i.Theme != themes[i.Name] {
			t.Errorf("%+v", i)
		}
		if i.Curated() {
			if i.Source != "smitten" || i.Version != "" || i.License != "" {
				t.Errorf("curated row %+v", i)
			}
		} else if i.Source != "https://typst.app/universe/package/"+i.Name || i.Version == "" {
			t.Errorf("%+v", i)
		}
	}
	if _, ok := Get("nope"); ok {
		t.Error("Get found a template that is not there")
	}
}

func TestEmbeddedTemplatesAreSelfContained(t *testing.T) {
	for _, i := range List() {
		if i.Curated() {
			continue
		}
		text, ok := Get(i.Name)
		if !ok {
			t.Fatalf("%s: no file", i.Name)
		}
		if strings.Contains(text, "@preview") {
			t.Errorf("%s holds @preview", i.Name)
		}
		head := text[:strings.Index(text, "\n\n")]
		for _, l := range strings.Split(head, "\n") {
			if !strings.HasPrefix(l, "//") {
				t.Errorf("%s: the header line %q is not a // comment", i.Name, l)
			}
		}
		for _, want := range append([]string{"Source: " + i.Source, "Version: " + i.Version, "License: " + i.License}, licenseText[i.License]...) {
			if !strings.Contains(head, want) {
				t.Errorf("%s: the header lacks %q", i.Name, want)
			}
		}
		if n := strings.Count(text, "\n"); n != i.Lines {
			t.Errorf("%s: sources.json says %d lines, the file has %d", i.Name, i.Lines, n)
		}
	}
}

// A curated template is a bare skeleton of #todo placeholders: no import, no color, no set or show rule.
func TestCuratedTemplatesAreBareSkeletons(t *testing.T) {
	colorLit := regexp.MustCompile(`rgb\(|luma\(|cmyk\(|oklab\(|oklch\(|"#[0-9a-fA-F]{3,8}"|\b(red|blue|green|black|white|gray|orange|purple|yellow|navy|teal|maroon)\b`)
	n := 0
	for _, i := range List() {
		if !i.Curated() {
			continue
		}
		n++
		text, ok := Get(i.Name)
		if !ok {
			t.Fatalf("%s: no file", i.Name)
		}
		if strings.Contains(text, "#import") || strings.Contains(text, "#set") || strings.Contains(text, "#show") ||
			strings.Contains(text, "image(") || strings.Contains(text, "read(") {
			t.Errorf("%s holds an import, a rule or a file reader", i.Name)
		}
		if m := colorLit.FindString(text); m != "" {
			t.Errorf("%s holds the color literal %q", i.Name, m)
		}
		if !strings.Contains(text, "#todo[") {
			t.Errorf("%s has no #todo placeholder", i.Name)
		}
		if got := strings.Count(text, "\n"); got != i.Lines {
			t.Errorf("%s: sources.json says %d lines, the file has %d", i.Name, i.Lines, got)
		}
	}
	if n != 11 {
		t.Errorf("%d curated templates, want 11", n)
	}
}

func TestBibliographyIsInlined(t *testing.T) {
	text, _ := Get("charged-ieee")
	if strings.Contains(text, `bibliography("refs.bib")`) || !strings.Contains(text, "bibliography(bytes(\"") {
		t.Error("charged-ieee does not inline its refs.bib")
	}
}

// Each template compiles on its own in an empty folder: no package, no other file.
func TestEmbeddedTemplatesCompile(t *testing.T) {
	typst, err := exec.LookPath("typst")
	if err != nil {
		if os.Getenv("SMITTEN_REQUIRE_TOOLS") == "1" {
			t.Fatal("typst is not on PATH and SMITTEN_REQUIRE_TOOLS=1")
		}
		t.Skip("typst is not on PATH")
	}
	for _, i := range List() {
		if i.Curated() { // #todo comes from the smitten author lib, not plain Typst
			continue
		}
		n := i.Name
		text, _ := Get(n)
		dir := t.TempDir()
		src := filepath.Join(dir, n+".typ")
		if err := os.WriteFile(src, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(typst, "compile", src, filepath.Join(dir, n+".pdf"))
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s does not compile: %v\n%s", n, err, out)
		}
	}
}
