package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"docsmith/internal/testutil"
)

// TestMakeJPEG writes testdata/extract/photo.jpg once when DOCSMITH_MAKE_FIXTURES=1: a small
// JPEG with an EXIF segment that holds a made-up GPS tag, to show extract drops it.
func TestMakeJPEG(t *testing.T) {
	if os.Getenv("DOCSMITH_MAKE_FIXTURES") != "1" {
		t.Skip("fixtures are kept in testdata/")
	}
	img := image.NewRGBA(image.Rect(0, 0, 64, 48))
	for y := 0; y < 48; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 4), uint8(y * 5), 120, 255})
		}
	}
	var b bytes.Buffer
	jpeg.Encode(&b, img, nil)
	raw := b.Bytes()
	exif := append([]byte("Exif\x00\x00"), []byte("GPSLatitude 12.3456 N GPSLongitude 65.4321 W")...)
	seg := []byte{0xFF, 0xE1, byte((len(exif) + 2) >> 8), byte(len(exif) + 2)}
	seg = append(seg, exif...)
	out := append(append(append([]byte{}, raw[:2]...), seg...), raw[2:]...)
	os.WriteFile(filepath.Join(testutil.Root(), "testdata", "extract", "photo.jpg"), out, 0o644)
}

func open(t *testing.T, name string) *Doc {
	t.Helper()
	d, err := Open(filepath.Join(testutil.Root(), "testdata", "extract", name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestJPEGImageKeepsNoMetadata(t *testing.T) {
	d := open(t, "photo.pdf")
	pg, err := d.ReadPage(1, Options{MaxPixels: 1e6})
	if err != nil || len(pg.Images) != 1 {
		t.Fatalf("%v %+v", err, pg)
	}
	im := pg.Images[0]
	if im.Issue != "" || im.W != 64 || im.H != 48 || !bytes.HasPrefix(im.PNG, []byte("\x89PNG")) {
		t.Fatalf("%+v", im)
	}
	if bytes.Contains(im.PNG, []byte("GPS")) || bytes.Contains(im.PNG, []byte("Exif")) {
		t.Error("the saved image carries location data")
	}
}

func TestImageOverPixelLimit(t *testing.T) {
	d := open(t, "photo.pdf")
	pg, _ := d.ReadPage(1, Options{MaxPixels: 100})
	if len(pg.Images) != 1 || pg.Images[0].Issue == "" || len(pg.Images[0].PNG) != 0 {
		t.Errorf("%+v", pg.Images)
	}
}

func TestReadsTextLinksAndHiddenText(t *testing.T) {
	d := open(t, "hostile.pdf")
	if d.Pages() != 3 {
		t.Fatal(d.Pages())
	}
	pg, err := d.ReadPage(1, Options{})
	if err != nil || len(pg.Lines) < 2 || pg.Lines[0] != "Hostile page" {
		t.Fatalf("%v %q", err, pg.Lines)
	}
	if len(pg.Hidden) != 2 || pg.Hidden[0].Kind != "white-text" || pg.Hidden[1].Kind != "tiny-text" {
		t.Errorf("%+v", pg.Hidden)
	}
	found := false
	for _, l := range pg.Links {
		found = found || (l.URL == "https://example.org/annotated" && l.From == "link")
	}
	if !found {
		t.Errorf("%+v", pg.Links)
	}
	if _, err := Open(filepath.Join(t.TempDir(), "none.pdf")); err == nil {
		t.Error("a missing file opened")
	}
}

func TestDamagedFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.pdf")
	os.WriteFile(p, []byte("%PDF-1.4\nnonsense"), 0o644)
	if _, err := Open(p); err == nil {
		t.Error("a damaged PDF opened")
	}
}
