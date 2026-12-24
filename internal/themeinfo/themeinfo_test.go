package themeinfo

import (
	"reflect"
	"testing"
)

func TestFontsReadsEveryNamedFamily(t *testing.T) {
	src := `#let conf(s, body) = {
  set text(font: ("Libertinus Serif", "DejaVu Sans Mono"), size: 11pt)
  show raw: set text(font: "Fira Code")
  show heading: set text(font: ( "Inter" , "Libertinus Serif" ))
  // set text(font: "In A Comment")
  body
}`
	want := []string{"DejaVu Sans Mono", "Fira Code", "Inter", "Libertinus Serif"}
	if got := Fonts(src); !reflect.DeepEqual(got, want) {
		t.Errorf("Fonts = %v, want %v", got, want)
	}
	if got := Fonts("#let conf(s, body) = body"); len(got) != 0 {
		t.Errorf("no font: %v", got)
	}
}

func TestColorsReadsKeysAndDefaults(t *testing.T) {
	src := `  let colors = s.at("colors", default: (:))
  let accent = colors.at("accent", default: none)
  let header-fill = colors.at("tableHeader", default: none)
  let color-or(key, fallback) = {
    let v = colors.at(key, default: none)
    if v == none { fallback } else { rgb(v) }
  }
  let table-rule = color-or("tableRule", rgb("#e2e2e2"))
  let note-color = color-or("note", rgb("#cccccc"))
  let code-fill = color-or("codeFill", none)
  // colors.at("commented", default: none)
`
	want := []Color{{"accent", "none"}, {"codeFill", "none"}, {"note", "#cccccc"}, {"tableHeader", "none"}, {"tableRule", "#e2e2e2"}}
	if got := Colors(src); !reflect.DeepEqual(got, want) {
		t.Errorf("Colors = %v, want %v", got, want)
	}
}

func TestSplitFontLists(t *testing.T) {
	typst := "Alpha\nBeta\n"
	got := parseFamilies([]byte(typst))
	if !got["alpha"] || !got["beta"] || len(got) != 2 {
		t.Errorf("%v", got)
	}
}
