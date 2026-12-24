package qr

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/testutil"
	"github.com/makiuchi-d/gozxing"
	zqr "github.com/makiuchi-d/gozxing/qrcode"
)

// TestMakeFixtures writes the QR and blank fixtures once when DOCSMITH_MAKE_FIXTURES=1.
func TestMakeFixtures(t *testing.T) {
	if os.Getenv("DOCSMITH_MAKE_FIXTURES") != "1" {
		t.Skip("fixtures are kept in testdata/")
	}
	dir := filepath.Join(testutil.Root(), "testdata", "extract")
	bm, err := zqr.NewQRCodeWriter().EncodeWithoutHint("https://example.org/qr-target", gozxing.BarcodeFormat_QR_CODE, 200, 200)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewGray(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			if bm.Get(x, y) {
				img.SetGray(x, y, color.Gray{0})
			} else {
				img.SetGray(x, y, color.Gray{255})
			}
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	os.WriteFile(filepath.Join(dir, "qr.png"), b.Bytes(), 0o644)
	blank := image.NewGray(image.Rect(0, 0, 100, 100))
	for i := range blank.Pix {
		blank.Pix[i] = 255
	}
	b.Reset()
	png.Encode(&b, blank)
	os.WriteFile(filepath.Join(dir, "blank.png"), b.Bytes(), 0o644)
	// vectorqr.typ draws a QR code as filled boxes, not as a picture; vectorqr.pdf is its Typst export.
	vm, err := zqr.NewQRCodeWriter().Encode(vectorQRLink, gozxing.BarcodeFormat_QR_CODE, 0, 0, map[gozxing.EncodeHintType]interface{}{gozxing.EncodeHintType_MARGIN: 4})
	if err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	sb.WriteString("#set page(width: 21cm, height: 14cm)\n= Vector QR page\nA QR code drawn as shapes, not as a picture.\n\n")
	fmt.Fprintf(&sb, "#box(width: %dcm, height: %dcm, fill: white)[\n", vm.GetWidth()/5+1, vm.GetHeight()/5+1)
	for y := 0; y < vm.GetHeight(); y++ {
		for x := 0; x < vm.GetWidth(); x++ {
			if vm.Get(x, y) {
				// a little over one module so the boxes leave no hairline seams
				fmt.Fprintf(&sb, "#place(dx: %dmm * 2, dy: %dmm * 2, rect(width: 2.1mm, height: 2.1mm, fill: black, stroke: none))\n", x, y)
			}
		}
	}
	sb.WriteString("]\n")
	os.WriteFile(filepath.Join(dir, "vectorqr.typ"), []byte(sb.String()), 0o644)
}

// vectorQRLink is the link the vectorqr.pdf fixture holds.
const vectorQRLink = "https://example.org/vector-qr"

// DecodeAll reads every code in a picture, where Decode stops at the first.
func TestDecodeAll(t *testing.T) {
	a, err := Encode("https://example.org/one")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Encode("https://example.org/two")
	if err != nil {
		t.Fatal(err)
	}
	ia, _ := png.Decode(bytes.NewReader(a))
	ib, _ := png.Decode(bytes.NewReader(b))
	w, h := ia.Bounds().Dx(), ia.Bounds().Dy()
	both := image.NewGray(image.Rect(0, 0, 2*w, h))
	draw.Draw(both, image.Rect(0, 0, w, h), ia, image.Point{}, draw.Src)
	draw.Draw(both, image.Rect(w, 0, 2*w, h), ib, image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, both); err != nil {
		t.Fatal(err)
	}
	got, err := DecodeAll(buf.Bytes(), 0)
	if err != nil || len(got) != 2 {
		t.Fatalf("want both codes, got %q %v", got, err)
	}
	if got, _ := DecodeAll(buf.Bytes(), 100); got != nil {
		t.Fatalf("over the pixel limit it must not decode, got %q", got)
	}
}

func TestDecode(t *testing.T) {
	dir := filepath.Join(testutil.Root(), "testdata", "extract")
	read := func(n string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	got, err := Decode(read("qr.png"), 0)
	if err != nil || got != "https://example.org/qr-target" {
		t.Fatalf("qr.png: %q %v", got, err)
	}
	if got, err := Decode(read("blank.png"), 0); err != nil || got != "" {
		t.Fatalf("blank: %q %v", got, err)
	}
	if _, err := Decode([]byte("not an image"), 0); err != ErrNotImage {
		t.Fatalf("text: %v", err)
	}
	if got, _ := Decode(read("qr.png"), 100); got != "" {
		t.Fatalf("over the pixel limit it must not decode, got %q", got)
	}
}
