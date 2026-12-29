package export

import (
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"smitten/internal/testutil"
)

// --ppi sets the pixels of a png page, and asks for the png by itself.
func TestPPISetsThePixelsOfAPage(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	smallDoc(t, ws, `{"title":"Small","formats":{"pdf":{"papersize":"us-letter"},"png":{},"html":false}}`)
	for _, x := range []struct {
		args []string
		w, h int
	}{{[]string{"--format", "png"}, 1224, 1584}, {[]string{"--ppi", "72"}, 612, 792}, {[]string{"--format", "png", "--ppi", "36"}, 306, 396}} {
		if r := call(t, env, cfg, append([]string{"small", "--workspace", ws, "--out", out}, x.args...)...); r.code != 0 {
			t.Fatalf("%v: exit %d, %s", x.args, r.code, r.errOut)
		}
		f, err := os.Open(filepath.Join(out, "small", "small-v1-png", "small-v1-1.png"))
		if err != nil {
			t.Fatal(err)
		}
		m, _, err := image.DecodeConfig(f)
		f.Close()
		if err != nil || m.Width != x.w || m.Height != x.h {
			t.Errorf("%v: %d x %d (%v), want %d x %d", x.args, m.Width, m.Height, err, x.w, x.h)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "small", "small-v1.pdf")); err == nil {
		t.Error("--ppi made the pdf too")
	}
	for _, args := range [][]string{{"--ppi", "35"}, {"--ppi", "601"}, {"--ppi", "x"}, {"--ppi", "72", "--format", "pdf"}, {"--ppi", "72", "--sheet", "us-letter"}} {
		if r := call(t, env, cfg, append([]string{"small", "--workspace", ws, "--out", out}, args...)...); r.code != 2 {
			t.Errorf("%v: exit %d, want 2", args, r.code)
		}
	}
}
