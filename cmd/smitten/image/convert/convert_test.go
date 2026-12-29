package convert

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

// A square 100 wide and 50 high: red on the left half, nothing on the right half.
const halfRed = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 50"><rect width="50" height="50" fill="#ff0000"/></svg>`

// The smallest lossless WebP: one pixel.
const onePixelWebP = "UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA=="

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	home := t.TempDir()
	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, home), HomeDir: home, WorkDir: home, ConfigDir: filepath.Join(home, "config")}
	code := Run(args, c)
	return code, strings.TrimSpace(so.String()), se.String()
}

func write(t *testing.T, name string, b []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// made runs a convert that must work and reads the new picture.
func made(t *testing.T, in, out string, args ...string) (image.Image, string) {
	t.Helper()
	before, _ := os.ReadFile(in)
	to := filepath.Join(t.TempDir(), out)
	code, so, se := run(t, append([]string{in, "--out", to}, args...)...)
	if code != 0 || so != to {
		t.Fatalf("%v: exit %d, printed %q, %s", args, code, so, se)
	}
	if after, _ := os.ReadFile(in); !bytes.Equal(before, after) {
		t.Error("the original changed")
	}
	if ents, _ := os.ReadDir(filepath.Dir(in)); len(ents) != 1 {
		t.Errorf("%d files beside the original, want it alone", len(ents))
	}
	f, err := os.Open(to)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m, kind, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return m, kind
}

func size(m image.Image) [2]int { return [2]int{m.Bounds().Dx(), m.Bounds().Dy()} }

func alpha(m image.Image, x, y int) uint32 { _, _, _, a := m.At(x, y).RGBA(); return a }

func TestConvertAnSVG(t *testing.T) {
	testutil.RequireTools(t)
	in := write(t, `half "red" #1.SVG`, []byte(halfRed)) // a name with marks Typst would read
	m, kind := made(t, in, "x.png", "--width", "333")
	if kind != "png" || size(m)[0] != 333 || size(m)[1] < 166 || size(m)[1] > 167 {
		t.Errorf("a %s of %v, want a png 333 wide", kind, size(m))
	}
	if alpha(m, 10, 10) != 0xffff || alpha(m, 320, 10) != 0 {
		t.Error("the clear half is not clear")
	}
	if m, kind = made(t, in, "x.jpg", "--width", "200"); kind != "jpeg" || size(m) != [2]int{200, 100} {
		t.Errorf("a %s of %v, want a jpeg of 200 x 100", kind, size(m))
	}
	if r, g, b, _ := m.At(180, 50).RGBA(); r < 0xf000 || g < 0xf000 || b < 0xf000 {
		t.Error("what was clear is not white in the jpeg")
	}
}

// --crop is in percent, --width is the width of the part that is kept.
func TestConvertCrops(t *testing.T) {
	testutil.RequireTools(t)
	in := write(t, "half.svg", []byte(halfRed))
	m, _ := made(t, in, "x.png", "--width", "80", "--crop", "50,0,50,100")
	if size(m) != [2]int{80, 80} || alpha(m, 40, 40) != 0 {
		t.Errorf("the right half is %v, with alpha %d", size(m), alpha(m, 40, 40))
	}
	if m, _ = made(t, in, "x.png", "--width", "80", "--crop", " 0%, 50%, 50%, 50% "); size(m) != [2]int{80, 40} || alpha(m, 79, 39) != 0xffff {
		t.Errorf("the lower left is %v, with alpha %d", size(m), alpha(m, 79, 39))
	}
}

// With no --width the pixels stay as they are, whatever the format.
func TestConvertKeepsThePixels(t *testing.T) {
	testutil.RequireTools(t)
	src := image.NewPaletted(image.Rect(0, 0, 40, 20), color.Palette{color.RGBA{0, 0, 255, 255}, color.RGBA{255, 200, 0, 255}})
	for x := range 40 {
		for y := range 20 {
			src.SetColorIndex(x, y, uint8((x+y)%2))
		}
	}
	var p, j, g bytes.Buffer
	png.Encode(&p, src)
	jpeg.Encode(&j, src, nil)
	gif.EncodeAll(&g, &gif.GIF{Image: []*image.Paletted{src, image.NewPaletted(src.Rect, src.Palette)}, Delay: []int{1, 1}})
	for name, b := range map[string][]byte{"a.png": p.Bytes(), "a.gif": g.Bytes()} {
		in := write(t, name, b)
		m, _ := made(t, in, "x.png")
		if size(m) != [2]int{40, 20} {
			t.Fatalf("%s came out as %v", name, size(m))
		}
		part, _ := made(t, in, "x.png", "--crop", "25,50,50,50")
		if size(part) != [2]int{20, 10} {
			t.Fatalf("a part of %s came out as %v", name, size(part))
		}
		for x := range 40 {
			for y := range 20 {
				if m.At(x, y) != color.NRGBAModel.Convert(src.At(x, y)) && color.RGBAModel.Convert(m.At(x, y)) != color.RGBAModel.Convert(src.At(x, y)) {
					t.Fatalf("%s: pixel %d,%d changed from %v to %v", name, x, y, src.At(x, y), m.At(x, y))
				}
				if x < 20 && y < 10 && color.RGBAModel.Convert(part.At(x, y)) != color.RGBAModel.Convert(src.At(x+10, y+10)) {
					t.Fatalf("%s: pixel %d,%d of the part is not that of the picture", name, x, y)
				}
			}
		}
	}
	if m, kind := made(t, write(t, "a.jpeg", j.Bytes()), "x.jpg"); kind != "jpeg" || size(m) != [2]int{40, 20} {
		t.Errorf("a.jpeg came out as a %s of %v", kind, size(m))
	}
	webp, _ := base64.StdEncoding.DecodeString(onePixelWebP)
	if m, _ := made(t, write(t, "a.webp", webp), "x.png", "--width", "8"); size(m) != [2]int{8, 8} {
		t.Errorf("a.webp came out as %v", size(m))
	}
}

// Lower quality is a smaller file.
func TestConvertQuality(t *testing.T) {
	testutil.RequireTools(t)
	in := filepath.Join(testutil.Root(), "testdata", "extract", "photo.jpg")
	bytesAt := func(args ...string) int {
		to := filepath.Join(t.TempDir(), "x.jpg")
		if code, _, se := run(t, append([]string{in, "--out", to, "--width", "400"}, args...)...); code != 0 {
			t.Fatal(se)
		}
		b, _ := os.ReadFile(to)
		return len(b)
	}
	low, unset, ninety, high := bytesAt("--quality", "10"), bytesAt(), bytesAt("--quality", "90"), bytesAt("--quality", "100")
	if low >= unset || unset != ninety || ninety >= high {
		t.Errorf("sizes %d, %d (unset), %d, %d", low, unset, ninety, high)
	}
}

func TestConvertRefusesAndWritesNothing(t *testing.T) {
	testutil.RequireTools(t)
	dir := t.TempDir()
	svg, pic, junk, junkSVG, text := filepath.Join(dir, "a.svg"), filepath.Join(dir, "a.png"), filepath.Join(dir, "junk.png"), filepath.Join(dir, "junk.svg"), filepath.Join(dir, "a.txt")
	os.WriteFile(svg, []byte(halfRed), 0o644)
	var p bytes.Buffer
	png.Encode(&p, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	os.WriteFile(pic, p.Bytes(), 0o644)
	for _, f := range []string{junk, junkSVG, text} {
		os.WriteFile(f, []byte("junk"), 0o644)
	}
	tall := filepath.Join(dir, "tall.svg")
	os.WriteFile(tall, []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1000"><rect width="1" height="1000"/></svg>`), 0o644)
	out := filepath.Join(dir, "out.png")
	for _, x := range []struct {
		name string
		code int
		args []string
	}{
		{"no file", 2, []string{"--out", out}},
		{"two files", 2, []string{svg, pic, "--out", out}},
		{"no --out", 2, []string{svg, "--width", "9"}},
		{"an svg with no --width", 2, []string{svg, "--out", out}},
		{"width 0", 2, []string{pic, "--out", out, "--width", "0"}},
		{"width too large", 2, []string{pic, "--out", out, "--width", "10001"}},
		{"width in words", 2, []string{pic, "--out", out, "--width", "wide"}},
		{"another format", 2, []string{pic, "--out", filepath.Join(dir, "out.webp")}},
		{"quality of a png", 2, []string{pic, "--out", out, "--quality", "50"}},
		{"quality 0", 2, []string{pic, "--out", filepath.Join(dir, "out.jpg"), "--quality", "0"}},
		{"crop outside", 2, []string{pic, "--out", out, "--crop", "50,0,60,100"}},
		{"crop of nothing", 2, []string{pic, "--out", out, "--crop", "0,0,0,100"}},
		{"crop of three", 2, []string{pic, "--out", out, "--crop", "0,0,100"}},
		{"crop of NaN", 2, []string{pic, "--out", out, "--crop", "NaN,0,50,50"}},
		{"out is the picture", 2, []string{pic, "--out", pic}},
		{"not a picture", 2, []string{text, "--out", out}},
		{"no such file", 2, []string{filepath.Join(dir, "gone.png"), "--out", out}},
		{"a broken png", 1, []string{junk, "--out", out}},
		{"a broken svg", 1, []string{junkSVG, "--out", out, "--width", "9"}},
		{"too many pixels", 1, []string{tall, "--out", out, "--width", "5000"}},
	} {
		if code, so, se := run(t, x.args...); code != x.code || so != "" || !strings.HasPrefix(se, "image convert: ") || strings.Contains(se, "main.typ") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", x.name, code, so, se)
		}
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 6 {
		t.Errorf("%d files, want the 6 there were", len(ents))
	}
	if b, _ := os.ReadFile(pic); !bytes.Equal(b, p.Bytes()) {
		t.Error("the picture was written over")
	}
}

// A phone stores a photo lying down with a mark (EXIF) that says to turn it. It comes out upright, with all
// its pixels.
func TestConvertTurnsAPhotoUpright(t *testing.T) {
	testutil.RequireTools(t)
	src := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for x := range 40 {
		for y := range 20 {
			src.Set(x, y, color.RGBA{uint8(255 * (x / 20)), 0, 0, 255}) // black at the left, red at the right
		}
	}
	var b bytes.Buffer
	jpeg.Encode(&b, src, nil)
	turn := "\xff\xe1\x00\x22Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x06\x00\x00\x00\x00\x00\x00\x00"
	in := write(t, "phone.jpg", append(append([]byte{0xff, 0xd8}, turn...), b.Bytes()[2:]...))
	m, _ := made(t, in, "x.png")
	if size(m) != [2]int{20, 40} {
		t.Fatalf("came out as %v, want 20 x 40", size(m))
	}
	top, _, _, _ := m.At(10, 5).RGBA()
	low, _, _, _ := m.At(10, 35).RGBA()
	if top > 0x2000 || low < 0xe000 {
		t.Errorf("red is %x at the top and %x at the bottom", top, low)
	}
	if m, _ = made(t, in, "x.png", "--crop", "0,0,100,50"); size(m) != [2]int{20, 20} {
		t.Errorf("the top half is %v, want 20 x 20", size(m))
	}
}

// Sizes that do not divide evenly leave no pale or clear line along an edge.
func TestConvertFillsTheEdges(t *testing.T) {
	testutil.RequireTools(t)
	for _, x := range []struct {
		w, h int
		args []string
		want [2]int
	}{
		{60, 40, []string{"--width", "100"}, [2]int{100, 67}},
		{60, 40, []string{"--width", "1000"}, [2]int{1000, 667}},
		{33, 21, []string{"--crop", "50,50,50,50"}, [2]int{16, 10}},
		{33, 21, []string{"--crop", "0,0,50,50"}, [2]int{17, 11}},
		{60, 40, []string{"--width", "100", "--crop", "40,0,60,100"}, [2]int{100, 111}},
		{60, 40, []string{"--width", "101", "--crop", "33.3,33.3,33.3,33.3"}, [2]int{101, 67}},
	} {
		src := image.NewRGBA(image.Rect(0, 0, x.w, x.h))
		for i := 3; i < len(src.Pix); i += 4 {
			src.Pix[i] = 255 // black
		}
		var p bytes.Buffer
		png.Encode(&p, src)
		in := write(t, "black.png", p.Bytes())
		for _, out := range []string{"x.png", "x.jpg"} {
			m, _ := made(t, in, out, x.args...)
			if size(m) != x.want {
				t.Errorf("%v %s: %v, want %v", x.args, out, size(m), x.want)
			}
			b, bad := m.Bounds(), 0
			for i := range b.Dx() {
				for j := range b.Dy() {
					if r, _, _, a := m.At(i, j).RGBA(); a != 0xffff || r > 0x0800 {
						bad++
					}
				}
			}
			if bad > 0 {
				t.Errorf("%dx%d %v %s: %d pixels are not solid black", x.w, x.h, x.args, out, bad)
			}
		}
	}
}
