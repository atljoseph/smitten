package export

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/settings"
	"smitten/internal/testutil"
)

var pageColors = map[string][3]uint32{"red": {255, 65, 54}, "green": {46, 204, 64}, "blue": {0, 116, 217}, "yellow": {255, 220, 0}, "navy": {0, 31, 63}, "gray": {170, 170, 170}, "white": {255, 255, 255}}

// colorDoc is a doc with one page of each color.
func colorDoc(t *testing.T, ws string, colors ...string) {
	t.Helper()
	smallDoc(t, ws, `{"title":"Small","page":{"header":false,"footer":false},"formats":{"pdf":{"papersize":"us-letter"},"html":false}}`)
	var pages []string
	for _, c := range colors {
		pages = append(pages, "#page(margin: 0pt, fill: "+c+")[]")
	}
	writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"), strings.Join(pages, "\n"))
}

func readPNG(t *testing.T, path string) image.Image {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func wantColor(t *testing.T, m image.Image, x, y int, name string) {
	t.Helper()
	r, g, b, _ := m.At(x, y).RGBA()
	if got := [3]uint32{r >> 8, g >> 8, b >> 8}; got != pageColors[name] {
		t.Errorf("at %d, %d the picture is %v, want %s", x, y, got, name)
	}
}

// --per-image puts the pages on fewer pictures, in order and with their numbers, in a folder of their own.
// The last picture holds what is left, and the pages exported before stay as they were.
func TestPerImagePutsPagesOnOnePicture(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	colorDoc(t, ws, "red", "green", "blue", "yellow", "navy")
	export := func(args ...string) []string {
		t.Helper()
		r := call(t, env, cfg, append([]string{"small", "--workspace", ws, "--out", out}, args...)...)
		if r.code != 0 {
			t.Fatalf("%v: exit %d, stderr %q", args, r.code, r.errOut)
		}
		return strings.Fields(strings.ReplaceAll(r.out, filepath.Join(out, "small")+string(filepath.Separator), ""))
	}
	single := filepath.Join(out, "small", "small-v1-png", "small-v1-1.png")
	export("--format", "png")
	before, _ := os.ReadFile(single)

	got := export("--per-image", "4")
	folder := "small-v1-png-4-per-image"
	want := []string{filepath.Join(folder, "small-v1-4-per-image-1.png"), filepath.Join(folder, "small-v1-4-per-image-2.png")}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("made %v, want %v", got, want)
	}
	first, last := readPNG(t, filepath.Join(out, "small", got[0])), readPNG(t, filepath.Join(out, "small", got[1]))
	if first.Bounds().Dx() != 1440 || last.Bounds().Dx() != 1440 || last.Bounds().Dy() >= first.Bounds().Dy() {
		t.Errorf("the pictures are %v and %v; want both 1440 wide and the last one shorter", first.Bounds(), last.Bounds())
	}
	h := first.Bounds().Dy()
	for i, c := range []string{"red", "green", "blue", "yellow"} {
		wantColor(t, first, 360+i%2*720, h/4+i/2*h/2, c)
	}
	wantColor(t, last, 360, last.Bounds().Dy()/2, "navy")
	wantColor(t, last, 1080, last.Bounds().Dy()/2, "gray") // nothing beside the fifth page
	number := false
	for y := range 22 {
		for x := 24; x < 48; x++ {
			r, _, _, _ := last.At(x, y).RGBA()
			number = number || r>>8 < 100
		}
	}
	if !number {
		t.Error("the page has no number above it")
	}

	if after, _ := os.ReadFile(single); !bytes.Equal(before, after) {
		t.Error("the single page changed")
	}
	if n, _ := filepath.Glob(filepath.Join(out, "small", "small-v1-png", "*")); len(n) != 5 {
		t.Errorf("want the 5 single pages: %v", n)
	}
	if n, _ := filepath.Glob(filepath.Join(out, "small", "*.pdf")); len(n) != 0 {
		t.Errorf("a pdf was made too: %v", n)
	}

	if m := readPNG(t, filepath.Join(out, "small", export("--per-image", "4", "--ppi", "72")[0])); m.Bounds().Dx() != 720 {
		t.Errorf("at 72 pixels to an inch the picture is %v, want 720 wide", m.Bounds())
	}
	// a shorter doc leaves no old picture behind
	colorDoc(t, ws, "red", "green", "blue")
	export("--per-image", "4")
	if n, _ := filepath.Glob(filepath.Join(out, "small", folder, "*")); len(n) != 1 {
		t.Errorf("want 1 picture of 3 pages: %v", n)
	}
}

// The sides of a booklet go on fewer pictures too, with the pages where the booklet has them.
func TestPerImageTakesTheBooklets(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	colorDoc(t, ws, "red", "green", "blue", "yellow")
	for _, f := range []string{settings.PNGBooklet, settings.PNGBookletSeq} {
		r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", f, "--per-image", "2")
		want := filepath.Join(out, "small", "small-v1-"+f+"-2-per-image", "small-v1-"+strings.TrimPrefix(f, "png-")+"-2-per-image-1.png")
		if r.code != 0 || strings.TrimSpace(r.out) != want {
			t.Fatalf("%s: exit %d, stderr %q, printed %q, want %q", f, r.code, r.errOut, r.out, want)
		}
		m := readPNG(t, want)
		for i, c := range []string{"yellow", "red", "green", "blue"} {
			wantColor(t, m, 180+i*360, m.Bounds().Dy()/2, c)
		}
	}
}

func TestPerImageIsForAPNGAndTwoToNinePages(t *testing.T) {
	env, cfg := setup(t)
	ws := copySample(t)
	for _, x := range []struct {
		args []string
		want string
	}{
		{[]string{"--per-image", "1"}, "--per-image must be a whole number from 2 to 9"},
		{[]string{"--per-image", "10"}, "--per-image must be a whole number from 2 to 9"},
		{[]string{"--per-image", "four"}, "--per-image must be a whole number from 2 to 9"},
		{[]string{"--per-image", "4", "--format", "svg"}, "--per-image is for png, png-booklet and png-booklet-seq, not svg"},
		{[]string{"--per-image", "4", "--sheet", "a4"}, "--per-image is for png, png-booklet and png-booklet-seq, not pdf"},
	} {
		if r := call(t, env, cfg, append(x.args, "--workspace", ws)...); r.code != 2 || !strings.Contains(r.errOut, x.want) {
			t.Errorf("%v: exit %d, stderr %q", x.args, r.code, r.errOut)
		}
	}
}

// No row of a page is left out on the picture, or a line of text looks cut off. The page has one line from
// corner to corner, so in every row it is one step further right. A page of png is drawn at its size; the
// sheet of a booklet is shrunk by putPages.
func TestPerImageLeavesOutNoRow(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	colorDoc(t, ws)
	writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"),
		"#page(width: 360pt, height: 216pt, margin: 0pt, line(end: (360pt, 216pt), stroke: 6pt))")
	export := func(args ...string) string {
		r := call(t, env, cfg, append([]string{"small", "--workspace", ws, "--out", out, "--format", "png"}, args...)...)
		if r.code != 0 {
			t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
		}
		return strings.TrimSpace(r.out)
	}
	place := image.Rect(24, 24, 24+684, 24+410) // 5 in 100 smaller than the page alone
	shrunk := filepath.Join(out, "shrunk.png")
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 732, 458))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(shrunk, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := putPages(shrunk, []string{export()}, []image.Rectangle{place}); err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]string{"drawn": export("--per-image", "4"), "shrunk": shrunk} {
		m := readPNG(t, file)
		middle := func(y int) float64 {
			ink, at := 0.0, 0.0
			for x := range place.Dx() {
				v, _, _, _ := m.At(place.Min.X+x, place.Min.Y+y).RGBA()
				ink, at = ink+float64(0xffff-v), at+float64(x)*float64(0xffff-v)
			}
			return at / ink
		}
		for y := 10; y < place.Dy()-10; y++ {
			if step := middle(y) - middle(y-1); step < 1 || step > 2.4 {
				t.Errorf("%s: from row %d to %d the line moves %.2f pixels, want about 1.67", name, y-1, y, step)
			}
		}
	}
}

// All pages shrink alike, so a small one still looks small, and none grows. The numbers run on.
func TestLookSheetsKeepsPagesInScale(t *testing.T) {
	got := lookSheets([]image.Point{{684, 885}, {342, 443}, {684, 885}}, 2, 24)
	if len(got) != 2 || got[1].first != 2 || len(got[1].pages) != 1 {
		t.Fatalf("%+v", got)
	}
	if a, b := got[0].pages[0], got[0].pages[1]; a != image.Rect(24, 24, 708, 909) || b != image.Rect(732, 24, 1074, 467) || got[0].size != image.Pt(1440, 933) {
		t.Errorf("the pages are at %v and %v on %v", a, b, got[0].size)
	}
	j := &job{s: &session{o: options{perImage: 4}}}
	if ppi := j.lookPixels([][2]float64{{612, 792}, {306, 396}}); math.Abs(ppi-144*342/612.0) > 0.001 {
		t.Errorf("a large page gets %v pixels to an inch", ppi)
	}
	if ppi := j.lookPixels([][2]float64{{252, 144}}); ppi != 144 {
		t.Errorf("a small page grew: %v pixels to an inch", ppi)
	}
}
