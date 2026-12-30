package assemble

import (
	"bytes"
	"image"
	png2 "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/internal/testutil"
)

func TestLibMapsEverySourceForm(t *testing.T) {
	d := t.TempDir()
	put(t, d, "logos/pot.png", "png")
	put(t, d, "logos/sub/deep.png", "png")
	put(t, d, "logos/notes.txt", "x")
	put(t, d, "logos/assets.smit.json", `{"pot.png":{"alt":"A \"pot\"","caption":"Cap"}}`)
	put(t, d, "local/pot.png", "png")
	al := []settings.AliasDecl{{Name: "logos", Dir: filepath.Join(d, "logos")}, {Name: "local", Dir: filepath.Join(d, "local")}}
	lib := Lib(ImageFiles(al), nil, nil, "", "", Captions{}, true)
	for _, want := range []string{
		`"logos/pot.png": (path: "/logos/pot.png", alt: "A \"pot\"", caption: "Cap")`,
		`"pot.png": (path: "/logos/pot.png"`, // the first alias that holds a bare name wins
		`"local/pot.png": (path: "/local/pot.png", alt: "", caption: "")`,
		`"logos/sub/deep.png"`,
		`"smitten: no image " + src`,
	} {
		if !strings.Contains(lib, want) {
			t.Errorf("lib lacks %s\n%s", want, lib)
		}
	}
	if strings.Contains(lib, `"deep.png"`) || strings.Contains(lib, "notes.txt") {
		t.Errorf("only top-level files get a bare key, and only images are listed:\n%s", lib)
	}
	if !strings.Contains(Lib(nil, nil, nil, "", "", Captions{}, true), "(:)") {
		t.Error("an empty dictionary is (:)")
	}
	if strings.Contains(Lib(nil, nil, nil, "", "", Captions{}, false), "panic") {
		t.Error("the vet lib never panics")
	}
}

func TestLibMapsEveryQRLink(t *testing.T) {
	urls, bad := QRSources("a #qr(\"https://a.org/x\") b\n#qr( \"https://b.org\", size: 3cm)\n#qr(u)\n#pic(\"x.png\") #xqr(\"no\")")
	if len(urls) != 2 || urls[0] != "https://a.org/x" || urls[1] != "https://b.org" || len(bad) != 1 || bad[0] != 3 {
		t.Fatalf("urls %v, bad lines %v", urls, bad)
	}
	lib := Lib(nil, urls, nil, "", "", Captions{}, true)
	for _, want := range []string{
		`"https://a.org/x": "` + QRFile("https://a.org/x") + `"`,
		`"smitten: no qr " + src.slice(3)`,
	} {
		if !strings.Contains(lib, want) {
			t.Errorf("lib lacks %s\n%s", want, lib)
		}
	}
	if strings.Contains(Lib(nil, urls, nil, "", "", Captions{}, false), "no qr") {
		t.Error("the vet lib never panics")
	}
}

func TestLibHasTodoAndSwatch(t *testing.T) {
	strict, lenient := Lib(nil, nil, nil, "", "", Captions{}, true), Lib(nil, nil, nil, "", "", Captions{}, false)
	for _, want := range []string{
		`#let todo(body) = [#block[*To do:* #body] <smitten-todo>]`,
		`json("/_smitten/settings.json")`,
		`panic("smitten: unknown swatch " + name)`,
	} {
		if !strings.Contains(strict, want) {
			t.Errorf("the strict lib lacks %s\n%s", want, strict)
		}
	}
	// Pandoc cannot read settings.json, and it keeps a rect, not a block, as a Div.
	if strings.Contains(lenient, "json(") || strings.Contains(lenient, "panic") || !strings.Contains(lenient, "#let todo(body) = rect[") || !strings.Contains(lenient, "#let swatch(name)") {
		t.Errorf("the lenient lib:\n%s", lenient)
	}
}

func TestQRSourcesFindsQRPics(t *testing.T) {
	urls, bad := QRSources("#pic(\"qr:https://a.org/x\", width: 3cm)\n#pic(\"qr:\" + u)\n#qr(\"https://b.org\")")
	if len(urls) != 2 || urls[0] != "https://b.org" && urls[1] != "https://b.org" || len(bad) != 1 || bad[0] != 2 {
		t.Fatalf("urls %v, bad lines %v", urls, bad)
	}
	if got := PicSources("#pic(\"qr:https://a.org/x\") #pic(\"x.png\")"); len(got) != 1 || got[0] != "x.png" {
		t.Errorf("a qr: pic is not an image file: %v", got)
	}
}

// The qr size setting is the default of both qr() and a pic("qr:") with no width or height; an
// empty size is the built-in 2.5cm.
func TestLibQRSizeDefault(t *testing.T) {
	for _, strict := range []bool{true, false} {
		lib := Lib(nil, nil, nil, "4cm", "9cm", Captions{}, strict)
		for _, want := range []string{"#let qr(url, size: 4cm, ..args)", "{ (width: 4cm) }"} {
			if !strings.Contains(lib, want) {
				t.Errorf("strict %v: lib lacks %s\n%s", strict, want, lib)
			}
		}
		if strings.Contains(lib, "2.5cm") {
			t.Errorf("strict %v: the setting replaces 2.5cm everywhere", strict)
		}
		if def := Lib(nil, nil, nil, "", "", Captions{}, strict); !strings.Contains(def, "size: 2.5cm") || !strings.Contains(def, "(width: 2.5cm)") {
			t.Errorf("strict %v: the built-in size is 2.5cm", strict)
		}
	}
}

// image.width is the default width of a #pic with neither width nor height; a QR code never takes it,
// and with no setting the lib adds no width to a picture.
func TestLibImageWidthDefault(t *testing.T) {
	const line = "{ (width: 9cm) } else { sizing }"
	for _, strict := range []bool{true, false} {
		if lib := Lib(nil, nil, nil, "", "9cm", Captions{}, strict); !strings.Contains(lib, "not is-qr and args.named().at(\"width\", default: none) == none and args.named().at(\"height\", default: none) == none "+line) {
			t.Errorf("strict %v: lib lacks the image default\n%s", strict, lib)
		}
		if lib := Lib(nil, nil, nil, "", "", Captions{}, strict); strings.Contains(lib, "not is-qr") {
			t.Errorf("strict %v: no setting, no default width", strict)
		}
	}
}

// A QR code carries a label under it: the name the author wrote (or the URL), kept apart from the
// resolved link, in a block that does not split across a page, sized from the code's measured width.
func TestLibQRLabelUnderTheCode(t *testing.T) {
	links := map[string]string{"local-library-locator": "https://a.org/x"}
	urls := []string{"https://a.org/x"}
	strict := Lib(nil, urls, links, "", "", Captions{}, true)
	for _, want := range []string{
		`let qr-label = if is-qr and not no-caption { src.slice(3) } else { none }`,
		`block(breakable: false, layout(sz => {`,
		`let w = measure(img, width: sz.width).width`,
		`let fs = if c-size == auto { w / 9 } else { c-size }`,
		`calc.min(measure(box(width: c-width)).width, room)`,
		`c-align == left`,
		`sym.zws`,
		`show figure.caption: it =>`,
		`#let pic(src, alt: auto, caption: auto, caption-size: none, caption-wrap: none, caption-width: none, caption-align: none, label-size: none, label-wrap: none, label-width: none, label-align: none, margin: auto, ..args) = {`,
		`let img = image(file, alt: alt-text, ..sizing, ..args)`,
		`figure(body, caption: cap)`,
		`<smitten-pic>`,
	} {
		if !strings.Contains(strict, want) {
			t.Errorf("strict lib lacks %s\n%s", want, strict)
		}
	}
	if strings.Contains(strict, "alt: url, caption: \"\", label") {
		t.Error("the label is not part of the alt")
	}
	// Pandoc cannot measure or lay out: the image, then a plain paragraph with the label.
	lenient := Lib(nil, urls, links, "", "", Captions{}, false)
	for _, want := range []string{
		`#let pic(src, alt: auto, caption: auto, caption-size: none, caption-wrap: none, caption-width: none, caption-align: none, label-size: none, label-wrap: none, label-width: none, label-align: none, ..args) = {`,
		`<smitten-pic>#if qr-label != none [`,
		"#qr-label]",
	} {
		if !strings.Contains(lenient, want) {
			t.Errorf("lenient lib lacks %s\n%s", want, lenient)
		}
	}
	for _, bad := range []string{"layout(", "measure(", "context"} {
		if strings.Contains(lenient, bad) {
			t.Errorf("the lenient lib cannot use %s", bad)
		}
	}
}

// The caption settings are the defaults of the caption options in both libs, one set for QR codes and one for images.
func TestLibCaptionSettings(t *testing.T) {
	for _, strict := range []bool{true, false} {
		lib := Lib(nil, nil, nil, "", "", Captions{
			QR:    Caption{Size: "9pt", NoWrap: true},
			Image: Caption{Width: "6cm", Align: "left"},
		}, strict)
		want := "#let smitten-caption = (qr: (size: 9pt, wrap: false, width: auto, align: center), image: (size: auto, wrap: true, width: 6cm, align: left))"
		if !strings.Contains(lib, want) {
			t.Errorf("strict %v: the settings are not the defaults\n%s", strict, lib)
		}
	}
}

// A QR code takes qr.captionX, else the old qr.labelX, else image.captionX; an image takes image.captionX.
func TestCaptionsOfFallbacks(t *testing.T) {
	s := func(v string) *string { return &v }
	f := false
	res := &settings.Resolved{}
	res.Settings.QR = settings.QR{CaptionSize: s("10pt"), LabelSize: s("7pt"), LabelWidth: s("5cm"), LabelWrap: &f}
	res.Settings.Image = settings.Image{CaptionSize: s("12pt"), CaptionWidth: s("9cm"), CaptionAlign: s("left")}
	got := captionsOf(res)
	wantQR := Caption{Size: "10pt", NoWrap: true, Width: "5cm", Align: "left"}
	if got.QR != wantQR {
		t.Errorf("qr: %+v, want %+v", got.QR, wantQR)
	}
	if want := (Caption{Size: "12pt", Width: "9cm", Align: "left"}); got.Image != want {
		t.Errorf("image: %+v, want %+v", got.Image, want)
	}
}

// The vet scan still reads the first string literal when named arguments follow it.
func TestQRSourcesWithLabelArguments(t *testing.T) {
	urls, bad := QRSources("#qr(\"name\", label-size: 9pt, label-wrap: false)\n#pic(\"qr:https://x.org/a\", width: 3cm, label-wrap: false)")
	if len(urls) != 2 || urls[0] != "name" || urls[1] != "https://x.org/a" || len(bad) != 0 {
		t.Errorf("urls %v, bad lines %v", urls, bad)
	}
}

// qrDoc compiles a document that calls the real strict lib, with a QR image on disk, to svg.
func qrDoc(t *testing.T, label Captions, body string) string {
	t.Helper()
	testutil.RequireTools(t)
	dir := t.TempDir()
	const u = "https://a.org/x"
	png := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	var buf bytes.Buffer
	if err := png2.Encode(&buf, png); err != nil {
		t.Fatal(err)
	}
	long := "https://example.org/" + strings.Repeat("abcdefghij", 7)
	put(t, dir, QRFile(u)[1:], buf.String())
	put(t, dir, QRFile(long)[1:], buf.String())
	put(t, dir, "_smitten/lib.typ", Lib(nil, []string{u, long}, map[string]string{"mmmmmmmm": u}, "", "", label, true))
	put(t, dir, "_smitten/settings.json", "{}")
	put(t, dir, "doc.typ", "#import \"/_smitten/lib.typ\": *\n#set page(width: 14cm, height: auto, margin: 1cm)\n"+body)
	out := filepath.Join(dir, "doc.svg")
	if o, err := exec.Command("typst", "compile", "--root", dir, filepath.Join(dir, "doc.typ"), out).CombinedOutput(); err != nil {
		t.Fatalf("typst: %v\n%s", err, o)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// advance is x of the second glyph of the first text run: the advance of an m times the font size.
func advance(t *testing.T, svg string) float64 {
	t.Helper()
	m := regexp.MustCompile(`<use[^>]* x="([0-9.]+)"`).FindAllStringSubmatch(svg, 2)
	if len(m) < 2 {
		t.Fatalf("no text in the svg")
	}
	v, _ := strconv.ParseFloat(m[1][1], 64)
	return v
}

// The label is drawn in every case of the spec, at a size that follows the code, and an explicit
// size or setting wins in the order call, then setting, then default.
func TestLibQRLabelCompilesAndSizes(t *testing.T) {
	testutil.RequireTools(t)
	ref := qrDoc(t, Captions{}, "#text(size: 100pt)[mm]\n")
	m100 := advance(t, ref) // the advance of an m at 100pt
	size := func(label Captions, call string) float64 {
		return advance(t, qrDoc(t, label, call)) / m100 * 100
	}
	small := size(Captions{}, "#qr(\"mmmmmmmm\")")
	big := size(Captions{}, "#qr(\"mmmmmmmm\", size: 5cm)")
	if small < 7.5 || small > 8.2 {
		t.Errorf("the default of a 2.5cm code is about 8pt: %.2f", small)
	}
	if r := big / small; r < 1.97 || r > 2.03 {
		t.Errorf("a code twice as wide gets a label twice as big: %.2f and %.2f", small, big)
	}
	if got := size(Captions{}, "#pic(\"qr:mmmmmmmm\", width: 5cm, height: auto)"); got < big-.1 || got > big+.1 {
		t.Errorf("pic and qr agree: %.2f %.2f", got, big)
	}
	if got := size(Captions{}, "#pic(\"qr:mmmmmmmm\", height: 5cm)"); got < big-.1 || got > big+.1 {
		t.Errorf("a code given only a height takes its size from the measured width: %.2f %.2f", got, big)
	}
	if got := size(Captions{}, "#pic(\"qr:mmmmmmmm\", width: 40%)"); got < 14.5 || got > 15.7 {
		t.Errorf("a code at 40%% of 12cm is 4.8cm wide, a label of about 15.1pt: %.2f", got)
	}
	if got := size(Captions{}, "#qr(\"mmmmmmmm\", label-size: 12pt)"); got < 11.9 || got > 12.1 {
		t.Errorf("label-size on the call: %.2f", got)
	}
	if got := size(Captions{QR: Caption{Size: "10pt"}}, "#qr(\"mmmmmmmm\")"); got < 9.9 || got > 10.1 {
		t.Errorf("qr.labelSize: %.2f", got)
	}
	if got := size(Captions{QR: Caption{Size: "10pt"}}, "#qr(\"mmmmmmmm\", label-size: 11pt)"); got < 10.9 || got > 11.1 {
		t.Errorf("the call beats the setting: %.2f", got)
	}
}

// Wrap on keeps a long URL inside the width of the code over several lines; wrap off keeps one line.
func TestLibQRLabelWrap(t *testing.T) {
	long := "https://example.org/" + strings.Repeat("abcdefghij", 7)
	runs := func(svg string) int {
		return len(regexp.MustCompile(`<g transform="matrix\(1 0 0 -1 [^"]*">\s*<use`).FindAllString(svg, -1))
	}
	on := runs(qrDoc(t, Captions{}, "#qr(\""+long+"\", size: 3cm)"))
	off := runs(qrDoc(t, Captions{}, "#qr(\""+long+"\", size: 3cm, label-wrap: false)"))
	setOff := runs(qrDoc(t, Captions{QR: Caption{NoWrap: true}}, "#qr(\""+long+"\", size: 3cm)"))
	callOn := runs(qrDoc(t, Captions{QR: Caption{NoWrap: true}}, "#qr(\""+long+"\", size: 3cm, label-wrap: true)"))
	if on < 4 || off != 1 || setOff != 1 || callOn != on {
		t.Errorf("text runs: wrap on %d, off %d, setting off %d, call on over a setting off %d", on, off, setOff, callOn)
	}
	if withCap := runs(qrDoc(t, Captions{}, "#qr(\""+long+"\", size: 3cm, caption: [The link])")); withCap <= on {
		t.Errorf("a caption still makes a figure around the code and its label: %d runs, %d without", withCap, on)
	}
}

// textXs gives the absolute x of the start of the leftmost text run of the svg and how many runs there are. The svg
// nests every frame in a group that translates it, so the x of a run is the sum of the translations around it.
func textXs(t *testing.T, svg string) (min float64, runs int) {
	t.Helper()
	tok := regexp.MustCompile(`<g( transform="(translate|matrix)\(([^")]*)\)")?>|</g>|<use `)
	var stack []float64
	sum := 0.0
	min = 1e9
	for _, m := range tok.FindAllStringSubmatch(svg, -1) {
		switch {
		case m[0] == "</g>":
			sum -= stack[len(stack)-1]
			stack = stack[:len(stack)-1]
		case m[0] == "<use ":
		default:
			x := 0.0
			if m[2] == "translate" {
				x, _ = strconv.ParseFloat(strings.Fields(m[3])[0], 64)
			} else if m[2] == "matrix" {
				x, _ = strconv.ParseFloat(strings.Fields(m[3])[4], 64)
			}
			stack = append(stack, x)
			sum += x
			if m[2] == "matrix" {
				runs++
				if sum < min {
					min = sum
				}
			}
		}
	}
	if runs == 0 {
		t.Fatal("no text in the svg")
	}
	return min, runs
}

// label-width wraps the label at that width, wider than the code if it likes, and label-align says whether it
// starts at the code's left edge or is centered on the code. Page 14cm, 1cm margins, a 3cm code: the code's
// left edge is 4.5cm into the text (127.56pt).
func TestLibQRLabelWidthAndAlign(t *testing.T) {
	long := "https://example.org/" + strings.Repeat("abcdefghij", 7)
	qr := func(label Captions, args string) (float64, int) {
		return textXs(t, qrDoc(t, label, "#qr(\""+long+"\", size: 3cm"+args+")"))
	}
	const cm = 28.3465
	defX, defRuns := qr(Captions{}, "")
	leftX, leftRuns := qr(Captions{}, ", label-width: 6cm, label-align: left")
	cenX, cenRuns := qr(Captions{}, ", label-width: 6cm")
	if leftRuns >= defRuns || leftRuns != cenRuns {
		t.Errorf("a 6cm label wraps in fewer lines than a 3cm one: default %d, left %d, centered %d", defRuns, leftRuns, cenRuns)
	}
	if d := leftX - defX; d < -2 || d > 2 {
		t.Errorf("left starts where a default label does, at the code's left edge: %.1f and %.1f", leftX, defX)
	}
	if d := leftX - cenX; d < 1.5*cm-2 || d > 1.5*cm+2 {
		t.Errorf("a 6cm label centered on a 3cm code starts 1.5cm left of the code's edge: left %.1f, centered %.1f", leftX, cenX)
	}
	// The setting is the default and the call beats it.
	if x, r := qr(Captions{QR: Caption{Width: "6cm", Align: "left"}}, ""); x != leftX || r != leftRuns {
		t.Errorf("settings: %.1f, %d runs; call: %.1f, %d runs", x, r, leftX, leftRuns)
	}
	if x, r := qr(Captions{QR: Caption{Width: "6cm", Align: "left"}}, ", label-align: center"); x != cenX || r != cenRuns {
		t.Errorf("a call beats the setting: %.1f, %d runs, want %.1f, %d", x, r, cenX, cenRuns)
	}
	// label-wrap: false keeps one line whatever the width.
	if _, r := qr(Captions{}, ", label-width: 6cm, label-wrap: false"); r != 1 {
		t.Errorf("wrap off keeps one line: %d runs", r)
	}
	// A label wider than the page wraps at the room: centered at the 12cm text width, left at the 7.5cm right of the
	// code's left edge, and none of it crashes.
	wideX, wideRuns := qr(Captions{}, ", label-width: 40cm")
	roomX, roomRuns := qr(Captions{}, ", label-width: 12cm")
	if wideX != roomX || wideRuns != roomRuns || wideX > 1.5*cm {
		t.Errorf("40cm clamps to the 12cm text width: %.1f, %d runs and %.1f, %d runs", wideX, wideRuns, roomX, roomRuns)
	}
	wl, wr := qr(Captions{}, ", label-width: 40cm, label-align: left")
	rl, rr := qr(Captions{}, ", label-width: 7.5cm, label-align: left")
	if wl != rl || wr != rr || wr < 2 {
		t.Errorf("left clamps to the room right of the code's edge: %.1f, %d runs and %.1f, %d runs", wl, wr, rl, rr)
	}
}

func TestLibLandscape(t *testing.T) {
	strict, lenient := Lib(nil, nil, nil, "", "", Captions{}, true), Lib(nil, nil, nil, "", "", Captions{}, false)
	if !strings.Contains(strict, "#let landscape(body) = ") || !strings.Contains(strict, "flipped: true") {
		t.Errorf("the strict lib lacks a flipped page:\n%s", strict)
	}
	if !strings.Contains(lenient, "#let landscape(body) = body\n") || strings.Contains(lenient, "flipped") {
		t.Errorf("the lenient lib must show the body as written:\n%s", lenient)
	}
}

// What vet accepts and what an export holds are the same pictures: one that vet passed and the lib does
// not know stops the PDF and is left out of a web page with no word.
func TestVetAndExportKnowTheSamePictures(t *testing.T) {
	dir := t.TempDir()
	al := []settings.AliasDecl{{Name: "local", Dir: dir}}
	files := []string{"a.png", "a.JPG", "a.jpeg", "a.gif", "a.svg", "a.webp", "sub/in.png", "a.tiff", "a.tif", "a.bmp", "a.pdf", "a.txt", "none", ".dot.png", "sub/.dot.png"}
	for _, f := range files {
		put(t, dir, f, "x")
	}
	export := map[string]bool{}
	for _, im := range ImageFiles(al) {
		export[im.Rel] = true
	}
	if len(export) != 7 {
		t.Errorf("an export holds %v, want the first 7 of %v", export, files)
	}
	for _, f := range files {
		if _, st := settings.FindImage("local/"+f, al); (st == rules.ImageOK) != export[f] {
			t.Errorf("%s: vet status %v, in an export %v", f, st, export[f])
		}
	}
}
