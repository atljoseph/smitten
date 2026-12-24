package extract

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"

	"docsmith/internal/qr"
)

const formURL = "http://www.example.org/HealthandSafety/form.aspx"

func testBuilder(t *testing.T) *builder {
	t.Helper()
	dst := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dst, "images"), 0o755); err != nil {
		t.Fatal(err)
	}
	return &builder{dst: dst, seen: map[[sha256.Size]byte]saved{}, o: DefaultOptions(), m: &Manifest{Images: []ImageRef{}, Links: []Link{}, Personal: []Personal{}, Flags: []Flag{}}}
}

// A byte-identical image is written once; the later copy is recorded as sameAs the first file,
// and the kept file's QR code is still decoded.
func TestSameBytesAreWrittenOnce(t *testing.T) {
	png, err := qr.Encode(formURL)
	if err != nil {
		t.Fatal(err)
	}
	b := testBuilder(t)
	for i, name := range []string{"page-105-1.png", "page-106-1.png", "page-107-1.png"} {
		got, err := b.saveImage(name, png, 105+i)
		if err != nil {
			t.Fatal(err)
		}
		if got != "images/page-105-1.png" {
			t.Errorf("%s: kept file %q", name, got)
		}
	}
	files, _ := os.ReadDir(filepath.Join(b.dst, "images"))
	if len(files) != 1 || files[0].Name() != "page-105-1.png" {
		t.Errorf("files written: %v", files)
	}
	want := []ImageRef{{File: "images/page-105-1.png", Page: 105}, {File: "images/page-106-1.png", Page: 106, SameAs: "page-105-1.png"}, {File: "images/page-107-1.png", Page: 107, SameAs: "page-105-1.png"}}
	if len(b.m.Images) != 3 {
		t.Fatalf("images: %+v", b.m.Images)
	}
	for i, w := range want {
		g := b.m.Images[i]
		if g.Page != w.Page || g.SameAs != w.SameAs || g.File != "images/page-105-1.png" {
			t.Errorf("image %d: got %+v, want %+v", i, g, w)
		}
	}
	if len(b.m.Links) == 0 || b.m.Links[0].URL != formURL || b.m.Links[0].From != "qr" || b.m.Links[0].Page != 105 {
		t.Errorf("QR link of the kept file: %+v", b.m.Links)
	}
}

// A picture is not a personal candidate: it belongs in Images, and a picture of a person is a
// face in the intake record. Extract must not emit a personal "image" kind, which the intake
// schema refuses (it accepts only face, name, phone or email).
func TestSavedImageIsNotAPersonalCandidate(t *testing.T) {
	png, err := qr.Encode(formURL)
	if err != nil {
		t.Fatal(err)
	}
	b := testBuilder(t)
	if _, err := b.saveImage("page-1-1.png", png, 1); err != nil {
		t.Fatal(err)
	}
	if len(b.m.Images) != 1 {
		t.Fatalf("the picture should be in Images: %+v", b.m.Images)
	}
	for _, p := range b.m.Personal {
		if p.Kind == "image" {
			t.Errorf("extract emitted a personal %q candidate; pictures are not personal (intake accepts only face, name, phone, email)", p.Kind)
		}
	}
}
