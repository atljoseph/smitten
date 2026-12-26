package qr

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"testing"
)

// A picture of a page that has a QR code on it is not a QR code; the code alone is, and one with room around it too.
func TestDecodeWhole(t *testing.T) {
	const link = "https://example.org/a"
	code, err := Encode(link)
	if err != nil {
		t.Fatal(err)
	}
	pic, err := png.Decode(bytes.NewReader(code))
	if err != nil {
		t.Fatal(err)
	}
	for times, want := range map[int]string{1: link, 2: link, 5: ""} { // how much larger the page is than the code
		side := pic.Bounds().Dx() * times
		page := image.NewGray(image.Rect(0, 0, side, side))
		draw.Draw(page, page.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(page, pic.Bounds().Add(image.Pt((side-pic.Bounds().Dx())/2, 0)), pic, image.Point{}, draw.Src)
		var b bytes.Buffer
		if err := png.Encode(&b, page); err != nil {
			t.Fatal(err)
		}
		if got, err := Decode(b.Bytes(), 0); err != nil || got != link {
			t.Fatalf("%d times: Decode gives %q, %v", times, got, err)
		}
		if got, err := DecodeWhole(b.Bytes(), 0); err != nil || got != want {
			t.Errorf("%d times: got %q, %v, want %q", times, got, err, want)
		}
	}
}
