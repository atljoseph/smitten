package smitten

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"smitten/internal/testutil"
)

// margin: 0 leaves the border out of a QR code, so the code is as wide as the size written. Without
// margin the border is part of that width.
func TestQRMarginZeroIsTheExactSize(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := filepath.Join(e.work, "docs")
	for _, a := range [][]string{{"workspaces", "new", ws, "--name", "mine"}, {"docs", "new", "d", "--as", "v1", "--workspace", ws}} {
		if code, _, se := e.run(append(a, "--config", e.config)...); code != 0 {
			t.Fatal(se)
		}
	}
	// share is the width of the dark part of a 2in page, as a share of the page.
	share := func(margin string) float64 {
		put(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.typ"),
			"#set page(width: 2in, height: 2in, margin: 0.5in, header: none, footer: none)\n#qr(\"https://example.org\", size: 1in, caption: none"+margin+")\n")
		o := filepath.Join(t.TempDir(), "out")
		if code, _, se := e.run("export", "d", "--format", "png", "--out", o, "--workspace", ws, "--config", e.config); code != 0 {
			t.Fatal(se)
		}
		f, err := os.Open(filepath.Join(o, "d", "d-v1-png", "d-v1-1.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		img, err := png.Decode(f)
		if err != nil {
			t.Fatal(err)
		}
		b := img.Bounds()
		lo, hi := b.Max.X, b.Min.X
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
					lo, hi = min(lo, x), max(hi, x+1)
				}
			}
		}
		return float64(hi-lo) / float64(b.Dx())
	}
	if got := share(", margin: 0"); math.Abs(got-0.5) > 0.01 {
		t.Errorf("margin: 0: the code is %.3f of the page, want 0.500", got)
	}
	if got := share(""); got > 0.42 {
		t.Errorf("no margin written: the code is %.3f of the page, so the border is gone", got)
	}
}
