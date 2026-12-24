package pdf

import "testing"

// A page paints red twice (a fill and its text), blue once (a stroke), orange once (a CMYK fill)
// and a Separation tint, black, white and grey that must not be counted.
func TestPageColoursCountsFillsStrokesAndText(t *testing.T) {
	pg := walk(t, "1 0 0 rg 10 10 100 100 re f "+
		"BT /F1 12 Tf 50 700 Td (Red words) Tj ET "+
		"0 0 1 RG 20 20 50 50 re S "+
		"0 0.5 1 0 k 0 0 5 5 re f "+
		"0.5 g 0 0 5 5 re f 1 g 0 0 5 5 re f 0 0 0 1 k 0 0 5 5 re f 0 0 0 RG 0 0 5 5 re S "+
		"/Cs1 cs 1 scn 0 0 5 5 re f")
	want := map[string]int{"#ff0000": 2, "#0000ff": 1, "#ff8000": 1}
	if len(pg.Colors) != len(want) {
		t.Fatalf("colours %v, want %v", pg.Colors, want)
	}
	for c, n := range want {
		if pg.Colors[c] != n {
			t.Errorf("%s used %d times, want %d (all: %v)", c, pg.Colors[c], n, pg.Colors)
		}
	}
}

func TestPageColoursKeepsStrokeAndFillApartAcrossQ(t *testing.T) {
	pg := walk(t, "q 0 1 0 rg 0 0 5 5 re f Q 0 0 5 5 re f")
	if pg.Colors["#00ff00"] != 1 || len(pg.Colors) != 1 {
		t.Errorf("a fill restored by Q must not be counted again: %v", pg.Colors)
	}
}
