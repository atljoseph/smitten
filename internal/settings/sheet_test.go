package settings

import (
	"math"
	"testing"

	"smitten/internal/rules"
)

// The page grows to the shape of the sheet and never shrinks, so nothing laid out on it is cut.
func TestPageShapeGrowsToTheSheet(t *testing.T) {
	for _, c := range []struct {
		paper, sheet string
		w, h         float64
		ok           bool
	}{
		{"us-digest", "us-letter", 472.9, 612, true},
		{"us-letter", "us-legal", 612, 1008, true},
		{"a5", "a4", 419.5, 595.3, false},
		{"us-letter", "", 612, 792, false},
		{"unknown", "us-letter", 0, 0, false},
	} {
		got, ok := PageShape(c.paper, c.sheet)
		if ok != c.ok || math.Abs(got[0]-c.w) > 1.5 || math.Abs(got[1]-c.h) > 1.5 {
			t.Errorf("%s on %s: %v %v, want %v by %v, %v", c.paper, c.sheet, got, ok, c.w, c.h, c.ok)
		}
	}
}

func TestSheetIsAKnownPaperForThePdf(t *testing.T) {
	for text, want := range map[string]bool{
		`{"formats":{"pdf":{"sheet":"us-letter"}}}`:  false,
		`{"formats":{"pdf":{"sheet":"letter"}}}`:     true,
		`{"formats":{"pdf":{"sheet":true}}}`:         true,
		`{"formats":{"html":{"sheet":"us-letter"}}}`: true,
	} {
		_, fs := ReadBytes([]byte(text), Workspace, "work.smit.json", "")
		if got := len(fs) == 1 && fs[0].Rule == rules.BadOption; got != want {
			t.Errorf("%s: %v", text, fs)
		}
	}
}
