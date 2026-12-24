package assemble

import (
	"bytes"
	"image"
	png2 "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/testutil"
)

const capURL = "https://a.org/x"

// captionDoc compiles a document that calls the real strict lib, with a generated picture a/p.png (no caption
// of its own), a/c.png (its assets entry caption is "Entry caption words"), and a QR code, to svg (or pdf).
func captionDoc(t *testing.T, caps Captions, body, format string) string {
	t.Helper()
	testutil.RequireTools(t)
	dir := t.TempDir()
	var buf bytes.Buffer
	pix := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	for i := range pix.Pix {
		pix.Pix[i] = 0x90
	}
	if err := png2.Encode(&buf, pix); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "a/p.png", buf.String())
	put(t, dir, "a/c.png", buf.String())
	put(t, dir, QRFile(capURL)[1:], buf.String())
	files := []ImageFile{{Alias: "a", Rel: "p.png"}, {Alias: "a", Rel: "c.png", Caption: "Entry caption words"}}
	put(t, dir, "_docsmith/lib.typ", Lib(files, []string{capURL}, nil, "", "", caps, true))
	put(t, dir, "_docsmith/settings.json", "{}")
	put(t, dir, "doc.typ", "#import \"/_docsmith/lib.typ\": *\n#set page(width: 14cm, height: auto, margin: 1cm)\n"+body)
	out := filepath.Join(dir, "doc."+format)
	if o, err := exec.Command("typst", "compile", "--root", dir, filepath.Join(dir, "doc.typ"), out).CombinedOutput(); err != nil {
		t.Fatalf("typst: %v\n%s", err, o)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const longCaption = "[A caption long enough to wrap over several lines when it is held to the width of a small picture]"

// caption-width and caption-align lay the caption of an image figure out against the picture: a 3cm
// picture on a 14cm page with 1cm margins has its left edge 4.5cm into the text.
func TestLibImageCaptionWidthAndAlign(t *testing.T) {
	pic := func(caps Captions, args string) (float64, int) {
		return textXs(t, captionDoc(t, caps, "#pic(\"a/p.png\", width: 3cm, caption: "+longCaption+args+")", "svg"))
	}
	const cm = 28.3465
	defX, defRuns := pic(Captions{}, "")
	leftX, leftRuns := pic(Captions{}, ", caption-width: 8cm, caption-align: left")
	cenX, _ := pic(Captions{}, ", caption-width: 8cm")
	if leftX == defX || leftRuns == defRuns {
		t.Errorf("an 8cm left caption lays out differently from the default: default x %.1f, %d runs; left x %.1f, %d runs", defX, defRuns, leftX, leftRuns)
	}
	if d := leftX - 5.5*cm; d < -2 || d > 2 {
		t.Errorf("left starts at the picture's left edge (5.5cm from the page edge, %.1f): %.1f", 5.5*cm, leftX)
	}
	if cenX >= leftX {
		t.Errorf("an 8cm caption centered on a 3cm picture starts left of the picture's edge: centered %.1f, left %.1f", cenX, leftX)
	}
	// The old names give the same drawing.
	oldX, oldRuns := pic(Captions{}, ", label-width: 8cm, label-align: left")
	if oldX != leftX || oldRuns != leftRuns {
		t.Errorf("label-* are caption-*: %.1f, %d runs and %.1f, %d runs", oldX, oldRuns, leftX, leftRuns)
	}
	// The setting is the default, the call beats it, and the new name beats the old one.
	set := Captions{Image: Caption{Width: "8cm", Align: "left"}}
	if x, r := pic(set, ""); x != leftX || r != leftRuns {
		t.Errorf("image settings: %.1f, %d runs, want %.1f, %d", x, r, leftX, leftRuns)
	}
	if x, _ := pic(set, ", caption-align: center"); x != cenX {
		t.Errorf("a call beats the setting: %.1f, want %.1f", x, cenX)
	}
	if x, _ := pic(set, ", label-align: center"); x != cenX {
		t.Errorf("an old name in a call beats the setting: %.1f, want %.1f", x, cenX)
	}
	if x, r := pic(Captions{}, ", label-align: center, caption-align: left, label-width: 3cm, caption-width: 8cm"); x != leftX || r != leftRuns {
		t.Errorf("the new name wins over the old: %.1f, %d runs, want %.1f, %d", x, r, leftX, leftRuns)
	}
	// An image setting does not touch a QR code that has its own, and a QR code falls back to the image one.
	if x, _ := textXs(t, captionDoc(t, Captions{Image: Caption{Align: "left", Width: "8cm"}}, "#qr(\""+capURL+"\", size: 3cm)", "svg")); x < 5.5*cm-2 {
		t.Errorf("a QR code with no setting of its own follows image.caption*: %.1f", x)
	}
}

// The text under a QR code takes the caption-* names, and they draw what the label-* names drew.
func TestLibQRCaptionNames(t *testing.T) {
	qr := func(args string) string {
		return captionDoc(t, Captions{}, "#qr(\""+capURL+"\", size: 3cm"+args+")", "svg")
	}
	def := qr("")
	left := qr(", caption-width: 6cm, caption-align: left, caption-size: 12pt")
	if def == left {
		t.Error("caption-* change nothing under a QR code")
	}
	if old := qr(", label-width: 6cm, label-align: left, label-size: 12pt"); old != left {
		t.Error("label-* draw something other than caption-*")
	}
	if x, _ := textXs(t, left); x < 5.5*28.3465-2 || x > 5.5*28.3465+2 {
		t.Errorf("caption-align: left starts at the code's left edge: %.1f", x)
	}
}

// A caption of none or "" shows nothing under a picture or a QR code; no caption keeps what it had.
func TestLibCaptionNoneShowsNothing(t *testing.T) {
	glyphs := func(body string) int {
		return strings.Count(captionDoc(t, Captions{}, body, "svg"), "<use ")
	}
	if n := glyphs("#qr(\"" + capURL + "\", size: 3cm)"); n == 0 {
		t.Fatal("a QR code with no caption keeps its link text")
	}
	for _, c := range []string{"none", "\"\""} {
		if n := glyphs("#qr(\"" + capURL + "\", size: 3cm, caption: " + c + ")"); n != 0 {
			t.Errorf("QR caption %s: %d glyphs under the code", c, n)
		}
		if n := glyphs("#pic(\"a/c.png\", width: 3cm, caption: " + c + ")"); n != 0 {
			t.Errorf("image caption %s over an entry caption: %d glyphs", c, n)
		}
		if n := glyphs("#pic(\"a/p.png\", width: 3cm, caption: " + c + ")"); n != 0 {
			t.Errorf("image caption %s: %d glyphs", c, n)
		}
	}
	if n := glyphs("#pic(\"a/p.png\", width: 3cm)"); n != 0 {
		t.Errorf("an image with no caption shows none: %d glyphs", n)
	}
	if n := glyphs("#pic(\"a/c.png\", width: 3cm)"); n == 0 {
		t.Error("an entry caption still shows")
	}
}

// With DOCSMITH_CAPTION_PDF set to a path, writes a sample page there to look at; otherwise skipped quietly.
func TestCaptionSamplePDF(t *testing.T) {
	out := os.Getenv("DOCSMITH_CAPTION_PDF")
	if out == "" {
		return
	}
	body := "#pic(\"a/p.png\", width: 3cm, caption: " + longCaption + ", caption-width: 8cm, caption-align: left)\n\n" +
		"#qr(\"" + capURL + "\", size: 3cm, caption-width: 8cm)\n\n" +
		"#qr(\"" + capURL + "\", size: 3cm, caption: none)\n"
	if err := os.WriteFile(out, []byte(captionDoc(t, Captions{}, body, "pdf")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The lenient lib (Pandoc, vet) takes every option and ignores layout.
func TestLibLenientAcceptsCaptionOptions(t *testing.T) {
	lib := Lib(nil, nil, nil, "", "", Captions{}, false)
	for _, want := range []string{"caption-size: none", "caption-wrap: none", "caption-width: none", "caption-align: none", "label-align: none"} {
		if !strings.Contains(lib, want) {
			t.Errorf("lenient lib lacks %s", want)
		}
	}
}
