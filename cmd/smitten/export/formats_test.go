package export

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	lp "github.com/ledongthuc/pdf"

	"smitten/internal/cli"
	"smitten/internal/pdf"
	"smitten/internal/qr"
	"smitten/internal/rules"
	"smitten/internal/testutil"
)

// writeManuscript replaces the chili-book manuscript of a copied workspace.
func writeManuscript(t *testing.T, ws, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.typ"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The alt text and the caption of assets.smit.json reach the PDF through pic(), and an alt or
// caption written in the call wins over the file's.
func TestPicAltAndCaptionReachThePDF(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for _, c := range []struct{ call, alt, caption, notAlt string }{
		{`#pic("logos/pot.png", width: 30%)`, "A checkered red and yellow tile", "The recipe book's tile", ""},
		{`#pic("pot.png", alt: "Own alt words", caption: "Own caption words")`, "Own alt words", "Own caption words", "A checkered red and yellow tile"},
	} {
		ws := copySample(t)
		writeManuscript(t, ws, "= T\n\n"+c.call+"\n")
		out := t.TempDir()
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", c.call, r.code, r.errOut)
		}
		file := filepath.Join(out, "chili-book", "chili-book-v1.pdf")
		b, _ := os.ReadFile(file)
		if !bytes.Contains(b, []byte("/Alt("+c.alt+")")) {
			t.Errorf("%s: the PDF has no alt text %q", c.call, c.alt)
		}
		if c.notAlt != "" && bytes.Contains(b, []byte(c.notAlt)) {
			t.Errorf("%s: the file's alt text must lose to the one in the call", c.call)
		}
		d, err := pdf.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		pg, err := d.ReadPage(1, pdf.Options{NoImages: true})
		d.Close()
		if err != nil || !strings.Contains(strings.Join(pg.Lines, " "), c.caption) {
			t.Errorf("%s: page 1 lacks the caption %q: %v %v", c.call, c.caption, pg.Lines, err)
		}
	}
}

// The contents are an authored section: chili-book's PDF lists its recipes on page 2, once.
func TestChiliBookPDFHasAContentsPage(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", testutil.Workspace(), "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	d, err := pdf.Open(filepath.Join(out, "chili-book", "chili-book-v1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	pg, err := d.ReadPage(2, pdf.Options{NoImages: true})
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(pg.Lines, " ")
	if !strings.Contains(text, "Table of Contents") || !strings.Contains(text, "Weeknight chili") {
		t.Errorf("page 2 must be the contents with Weeknight chili listed: %v", pg.Lines)
	}
	if n := strings.Count(text, "Table of Contents"); n != 1 {
		t.Errorf("Table of Contents appears %d times on page 2, want 1", n)
	}
}

// png writes one file per page, named <doc>-<version>-<page>.png; svg the same.
func TestPNGAndSVGGiveOneFilePerPage(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= One\n\n#pagebreak()\n\n== Two\n\n#pagebreak()\n\n== Three\n")
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"),
		[]byte(`{"title":"T","formats":{"png":{},"svg":{}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"png", "svg"} {
		out := t.TempDir()
		r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out)
		if r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
		dir := filepath.Join(out, "chili-book", "chili-book-v1-"+f)
		for _, n := range []string{"1", "2", "3"} {
			b, err := os.ReadFile(filepath.Join(dir, "chili-book-v1-"+n+"."+f))
			if err != nil || len(b) == 0 {
				t.Errorf("%s page %s: %v", f, n, err)
			}
		}
		if ents, _ := os.ReadDir(dir); len(ents) != 3 {
			t.Errorf("%s: want 3 files, got %d", f, len(ents))
		}
		if lines := strings.Fields(r.out); len(lines) != 3 {
			t.Errorf("%s: stdout names %d files: %q", f, len(lines), r.out)
		}
	}
}

// Page 10 comes after page 9, not after page 1: with ten or more pages, every file's number is
// still its page's number. Page n holds n teal bars, so a file tells which page it is.
func TestPNGAndSVGNumberTenPagesAndMoreInOrder(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	const pages = 12
	var bars []string
	for n := 1; n <= pages; n++ {
		bars = append(bars, strings.Repeat("#rect(width: 100pt, height: 20pt, fill: rgb(\"#11aa99\"))\n\n", n))
	}
	writeManuscript(t, ws, "= T\n\n"+strings.Join(bars, "#pagebreak()\n\n"))
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"),
		[]byte(`{"title":"T","formats":{"png":{},"svg":{}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	const barPixels = 200 * 40 // 100pt by 20pt at 144 pixels an inch
	count := map[string]func([]byte) int{
		"svg": func(b []byte) int { return bytes.Count(b, []byte("#11aa99")) },
		"png": func(b []byte) int {
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			teal, r := 0, img.Bounds()
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					if c := color.NRGBAModel.Convert(img.At(x, y)); c == (color.NRGBA{0x11, 0xaa, 0x99, 0xff}) {
						teal++
					}
				}
			}
			return (teal + barPixels/2) / barPixels
		},
	}
	for f, bars := range count {
		out := t.TempDir()
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
		dir := filepath.Join(out, "chili-book", "chili-book-v1-"+f)
		if ents, _ := os.ReadDir(dir); len(ents) != pages {
			t.Errorf("%s: want %d files, got %d", f, pages, len(ents))
		}
		for n := 1; n <= pages; n++ {
			b, err := os.ReadFile(filepath.Join(dir, "chili-book-v1-"+strconv.Itoa(n)+"."+f))
			if err != nil {
				t.Fatal(err)
			}
			if got := bars(b); got != n {
				t.Errorf("%s: file %d holds page %d", f, n, got)
			}
		}
	}
}

func zipText(t *testing.T, path string) map[string]string {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = string(b)
	}
	return out
}

// slideText is the text of every slide of a pptx, as XML.
func slideText(t *testing.T, path string) string {
	t.Helper()
	text := ""
	for n, x := range zipText(t, path) {
		if strings.HasPrefix(n, "ppt/slides/slide") {
			text += x
		}
	}
	return text
}

// html and pptx each export the chili-book example, from the sandboxed JSON.
func TestDocFormatsExportChiliBook(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	out := t.TempDir()
	// the shipped cover passes caption: none; here it takes the caption of the asset file
	ws := copySample(t)
	ms := filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.typ")
	b, err := os.ReadFile(ms)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), ", caption: none") {
		t.Fatal("the chili-book cover must pass caption: none")
	}
	writeManuscript(t, ws, strings.Replace(string(b), ", caption: none", "", 1))
	for _, f := range []string{"html", "pptx"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	dir := out
	html, err := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.html"))
	if err != nil || !strings.Contains(string(html), "Weeknight chili") || !strings.Contains(string(html), "data:image/png;base64") || !strings.Contains(string(html), "<figcaption><p>The recipe book&#39;s tile</p></figcaption>") {
		t.Errorf("html: %v; it must hold the text, the embedded image and the caption", err)
	}
	if strings.Contains(string(html), "<link") {
		t.Error("the html must be one file: no linked style sheet")
	}
	if !strings.Contains(string(html), `<nav id="TOC"`) {
		t.Error("the contents section makes the html hold a nav#TOC")
	}
	pptx := filepath.Join(dir, "chili-book", "chili-book-v1.pptx")
	media := 0
	for n := range zipText(t, pptx) {
		if strings.HasPrefix(n, "ppt/media/") {
			media++
		}
	}
	if text := slideText(t, pptx); media == 0 || !strings.Contains(text, "The recipe book") || !strings.Contains(text, "Weeknight chili") {
		t.Errorf("pptx: %d media files; it must hold the image and the caption text", media)
	}
}

// An Image target that is not a staged asset stops the export before Pandoc writes anything.
func TestImageTargetOutsideTheAssetSetStopsTheExport(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	var so, se bytes.Buffer
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: env, WorkDir: wd(t), TempDir: os.TempDir()}
	s, e := newSession(c, options{workspace: testutil.Workspace(), config: cfg})
	if e != nil {
		t.Fatal(e.msg)
	}
	j, e := s.job("chili-book", "", "pptx")
	if e != nil {
		t.Fatal(e.msg, e.findings)
	}
	defer j.close()
	p, e := j.prepare()
	if e != nil {
		t.Fatal(e.msg, e.findings)
	}
	img := func(src string) any {
		var doc any
		body := `{"blocks":[{"t":"Para","c":[{"t":"Image","c":[["",[],[]],[],["` + src + `",""]]}]}],"meta":{},"pandoc-api-version":[1,23,1,2]}`
		if err := json.Unmarshal([]byte(body), &doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}
	for _, src := range []string{"/etc/passwd", "../../secret.png", "/logos/nope.png"} {
		dest := filepath.Join(t.TempDir(), "out.pptx")
		p.Doc = img(src)
		_, err := j.docFormat(p, "pptx", dest)
		var ee *exitErr
		if !errors.As(err, &ee) || len(ee.findings) != 1 || ee.findings[0].Rule != rules.UnsafeCode {
			t.Errorf("%s: want unsafe-code, got %v", src, err)
		}
		if _, err := os.Stat(dest); err == nil {
			t.Errorf("%s: nothing may be written", src)
		}
	}
	p.Doc = img("/logos/pot.png")
	dest := filepath.Join(t.TempDir(), "out.pptx")
	if _, err := j.docFormat(p, "pptx", dest); err != nil {
		t.Fatalf("a staged asset is fine: %v", err)
	}
	media := 0
	for n := range zipText(t, dest) {
		if strings.HasPrefix(n, "ppt/media/") {
			media++
		}
	}
	if media != 1 {
		t.Errorf("the staged image is not in the pptx: %d media files", media)
	}
}

func TestOutlineArgsReadTheAuthorsOutlineCall(t *testing.T) {
	for _, c := range []struct {
		src  string
		want string
	}{
		{"= T\n#outline(title: [Table of Contents], depth: 3)\n", "--toc --toc-depth 3 --metadata toc-title=Table of Contents"},
		{"#outline(title: [In this book], depth: 2)", "--toc --toc-depth 2 --metadata toc-title=In this book"},
		{`#outline(title: "Inhalt")`, "--toc --toc-depth 3 --metadata toc-title=Inhalt"},
		{"#outline(title: none, depth: 1)", "--toc --toc-depth 1 --metadata toc-title="},
		{"#outline()", "--toc --toc-depth 3 --metadata toc-title=Table of Contents"},
		{"= T\n\nno contents here\n", ""},
	} {
		if got := strings.Join(outlineArgs(c.src), " "); got != c.want {
			t.Errorf("%q: got %q, want %q", c.src, got, c.want)
		}
	}
}

// The author's contents file decides the output: an edited title and depth, with set and show
// rules and intro text, reach the PDF, the pptx and the html, and the file vets clean.
func TestEditedContentsFileReachesEveryFormat(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	body := "Intro line before the list.\n#set outline(indent: 1.5em)\n#set outline.entry(fill: none)\n" +
		"#show outline.entry.where(level: 1): set text(weight: \"bold\")\n#outline(title: [In this book], depth: 1)\n#pagebreak()\n"
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "sections", "010-contents.typ"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for _, f := range []string{"pdf", "html", "pptx"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	dir := out
	d, err := pdf.Open(filepath.Join(dir, "chili-book", "chili-book-v1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	pg, err := d.ReadPage(2, pdf.Options{NoImages: true})
	d.Close()
	text := strings.Join(pg.Lines, " ")
	if err != nil || !strings.Contains(text, "In this book") || strings.Contains(text, "Weeknight chili") || !strings.Contains(text, "Intro line") {
		t.Errorf("page 2 must be the edited contents (depth 1, no recipes): %v %v", pg.Lines, err)
	}
	html, _ := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.html"))
	if !strings.Contains(string(html), `<nav id="TOC"`) || !strings.Contains(string(html), "In this book") {
		t.Error("the html must carry the edited contents title")
	}
	if !strings.Contains(slideText(t, filepath.Join(dir, "chili-book", "chili-book-v1.pptx")), "In this book") {
		t.Error("the pptx must carry the edited contents title")
	}
}

// A bare #outline() takes the theme's title in the PDF and Pandoc's default in the html.
func TestBareOutlineIsTitledTableOfContents(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "sections", "010-contents.typ"), []byte("#outline()\n#pagebreak()\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for _, f := range []string{"pdf", "html"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	dir := out
	d, err := pdf.Open(filepath.Join(dir, "chili-book", "chili-book-v1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	pg, err := d.ReadPage(2, pdf.Options{NoImages: true})
	d.Close()
	if err != nil || !strings.Contains(strings.Join(pg.Lines, " "), "Table of Contents") {
		t.Errorf("page 2 must be titled Table of Contents: %v %v", pg.Lines, err)
	}
	html, _ := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.html"))
	if !strings.Contains(string(html), `<h2 id="toc-title">Table of Contents</h2>`) {
		t.Error("the html contents title must be Table of Contents")
	}
}

// qr("...") draws a QR code from the link in every export: the PDF holds the image with the link
// as alt text, the html embeds a PNG that decodes back to exactly the link, and the caption shows.
func TestQRDrawsTheLinkInPDFAndHTML(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	const url = "https://example.org/x"
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\nScan this: #qr(\""+url+"\", size: 3cm, caption: [The link])\n")
	out := t.TempDir()
	for _, f := range []string{"pdf", "html"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	dir := out
	b, err := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.pdf"))
	if err != nil || !bytes.Contains(b, []byte("/Alt("+url+")")) {
		t.Errorf("the PDF must hold the QR image with the link as alt text: %v", err)
	}
	html, err := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.html"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(html)
	i := strings.Index(h, "data:image/png;base64,")
	if i < 0 || !strings.Contains(h, `alt="`+url+`"`) || !strings.Contains(h, "The link") {
		t.Fatalf("the html must embed the QR image with the link as alt text and the caption")
	}
	rest := h[i+len("data:image/png;base64,"):]
	raw, err := base64.StdEncoding.DecodeString(rest[:strings.Index(rest, `"`)])
	if err != nil {
		t.Fatal(err)
	}
	if got, err := qr.Decode(raw, 0); err != nil || got != url {
		t.Errorf("the html image decodes to %q (%v), want %q", got, err, url)
	}
}

// A qr() whose link is not a string literal, or whose link cannot be drawn, stops the export.
func TestQRNeedsALiteralLink(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n#let u = \"https://example.org\"\n#qr(u)\n")
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", t.TempDir())
	if r.code == 0 || !strings.Contains(r.errOut, "qr() takes the link as a plain string") {
		t.Errorf("want the plain string error, got exit %d: %s", r.code, r.errOut)
	}
}

// pic("qr:<link>") is a QR code that sizes, takes alt text and a caption like any picture: the
// PDF holds the image with the given alt, the html image decodes to exactly the link and carries
// the alt, and the width reaches the html.
func TestQRIsAPicSource(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	const url = "https://example.org/x"
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n#pic(\"qr:"+url+"\", width: 4cm, alt: \"Scan me\", caption: [Get it])\n")
	out := t.TempDir()
	for _, f := range []string{"pdf", "html"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	dir := out
	b, err := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.pdf"))
	if err != nil || !bytes.Contains(b, []byte("/Alt(Scan me)")) {
		t.Errorf("the PDF must hold the QR image with the given alt text: %v", err)
	}
	html, err := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.html"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(html)
	i := strings.Index(h, "data:image/png;base64,")
	if i < 0 || !strings.Contains(h, `alt="Scan me"`) || !strings.Contains(h, "Get it") || !strings.Contains(h, "width:4cm") {
		t.Fatalf("the html must embed the QR image with the alt text, the caption and the width")
	}
	rest := h[i+len("data:image/png;base64,"):]
	raw, err := base64.StdEncoding.DecodeString(rest[:strings.Index(rest, `"`)])
	if err != nil {
		t.Fatal(err)
	}
	if got, err := qr.Decode(raw, 0); err != nil || got != url {
		t.Errorf("the html image decodes to %q (%v), want %q", got, err, url)
	}
}

// qr() is a shorthand for pic("qr:..."): size is the width and alt now works.
func TestQRShorthandTakesAlt(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n#qr(\"https://example.org/y\", size: 3cm, alt: \"Y\")\n")
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	b, err := os.ReadFile(filepath.Join(out, "chili-book", "chili-book-v1.pdf"))
	if err != nil || !bytes.Contains(b, []byte("/Alt(Y)")) {
		t.Errorf("the PDF must hold the QR image with alt Y: %v", err)
	}
}

// qr.size in the manuscript is the width of a QR code that names no size (a qr() and a pic("qr:")
// alike); a size written on one call wins; with none it is 2.5cm. image.width is the width of a
// picture with no width or height, a QR code never takes it, and a call's width or height wins.
func TestQRSizeAndImageWidthReachTheHTML(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for _, c := range []struct{ name, settings, qrWant, picWant string }{
		{"built-in", "", "width:2.5cm", ""},
		{"qr size", `"qr":{"size":"4cm"},`, "width:4cm", ""},
		{"image width", `"image":{"width":"12cm"},`, "width:2.5cm", "width:12cm"},
		{"both", `"qr":{"size":"4cm"},"image":{"width":"12cm"},`, "width:4cm", "width:12cm"},
	} {
		ws := copySample(t)
		writeManuscript(t, ws, "= T\n\n#qr(\"https://example.org/a\")\n\n#pic(\"qr:https://example.org/b\")\n\n#qr(\"https://example.org/c\", size: 1cm)\n\n"+
			"#pic(\"logos/pot.png\")\n\n#pic(\"pot.png\", width: 3cm)\n\n#pic(\"pot.png\", height: 2cm)\n")
		ms := `{"title":"T","assets":[{"alias":"logos","path":"../../../shared/logos"}],` + c.settings + `"formats":{"pdf":{},"html":{}}}`
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		for _, f := range []string{"pdf", "html"} {
			if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
				t.Fatalf("%s %s: exit %d: %s", c.name, f, r.code, r.errOut)
			}
		}
		b, err := os.ReadFile(filepath.Join(out, "chili-book", "chili-book-v1.html"))
		if err != nil {
			t.Fatal(err)
		}
		h := string(b)
		if n := strings.Count(h, c.qrWant); n != 2 {
			t.Errorf("%s: want two QR codes at %s: %d", c.name, c.qrWant, n)
		}
		if c.picWant != "" && strings.Count(h, c.picWant) != 1 {
			t.Errorf("%s: want the one #pic with no size at %s: %d", c.name, c.picWant, strings.Count(h, c.picWant))
		}
		if strings.Count(h, "width:1cm") != 1 || strings.Count(h, "width:3cm") != 1 {
			t.Errorf("%s: a call's own width must win: 1cm %d, 3cm %d", c.name, strings.Count(h, "width:1cm"), strings.Count(h, "width:3cm"))
		}
	}
}

// A pic("qr:" + x) is the same plain string error as qr(x).
func TestQRPicNeedsALiteralLink(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n#let u = \"https://example.org\"\n#pic(\"qr:\" + u)\n")
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", t.TempDir())
	if r.code == 0 || !strings.Contains(r.errOut, "takes the link as a plain string") {
		t.Errorf("want the plain string error, got exit %d: %s", r.code, r.errOut)
	}
}

// A name in links reaches every export: #go("name")[text] is a link to the real URL, #go("name")
// alone shows the URL, and #qr("name") and #pic("qr:name") draw the code of the real URL. A name
// that links does not name fails the export before anything is written.
func TestNamedLinksReachTheHTMLAndThePDF(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	const url, other = "https://example.org/guide?a=1", "https://example.org/other"
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\nRead the #go(\"guide-online\")[online guide] or #go(\"other-page\").\n\n#qr(\"guide-online\", size: 3cm)\n\n#pic(\"qr:other-page\", width: 3cm)\n")
	ms := `{"title":"T","links":{"guide-online":"` + url + `","other-page":"` + other + `"},"formats":{"pdf":{},"html":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for _, f := range []string{"pdf", "html"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	b, err := os.ReadFile(filepath.Join(out, "chili-book", "chili-book-v1.html"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(b)
	for _, want := range []string{`<a href="` + url + `">online guide</a>`, `<a href="` + other + `">` + other + `</a>`} {
		if !strings.Contains(h, want) {
			t.Errorf("the html lacks %s", want)
		}
	}
	var decoded []string
	for rest := h; ; {
		i := strings.Index(rest, "data:image/png;base64,")
		if i < 0 {
			break
		}
		rest = rest[i+len("data:image/png;base64,"):]
		raw, err := base64.StdEncoding.DecodeString(rest[:strings.Index(rest, `"`)])
		if err != nil {
			t.Fatal(err)
		}
		got, err := qr.Decode(raw, 0)
		if err != nil {
			t.Fatal(err)
		}
		decoded = append(decoded, got)
	}
	if len(decoded) != 2 || decoded[0] != url || decoded[1] != other {
		t.Errorf("the QR codes decode to %v, want %q and %q", decoded, url, other)
	}
	pdf, err := os.ReadFile(filepath.Join(out, "chili-book", "chili-book-v1.pdf"))
	if err != nil || !bytes.Contains(pdf, []byte("/URI("+url+")")) || !bytes.Contains(pdf, []byte("/Alt("+url+")")) {
		t.Errorf("the PDF must link to the real URL and name it as the QR alt text: %v", err)
	}
}

func TestUnknownLinkNameStopsTheExport(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for _, f := range []string{"pdf", "html"} {
		ws := copySample(t)
		writeManuscript(t, ws, "= T\n\n#go(\"no-such-page\")[x]\n")
		ms := `{"title":"T","links":{"guide-online":"https://example.org/g"},"formats":{"pdf":{},"html":{}}}`
		if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", t.TempDir())
		if r.code == 0 || !strings.Contains(r.errOut, "unknown-link") || !strings.Contains(r.errOut, "no-such-page") || !strings.Contains(r.errOut, "line 3") {
			t.Errorf("%s: exit %d, want a failure naming the line and the name: %s", f, r.code, r.errOut)
		}
	}
}

// pdfText joins the lines of a page read from a PDF and drops the zero-width characters the reader puts
// between glyphs (and the break points the label holds), so a label can be searched as written.
func pdfText(lines []string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.Join(lines, ""), "\u200b", ""), " ", "")
}

// A QR code has a label directly under it in every export: the name the author wrote when the source
// is a name in links, the URL as written when it is a URL. A figure caption passed in the call stays.
func TestQRLabelUnderTheCode(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	const url, raw = "https://example.org/locator", "https://example.org/raw?a=1"
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n#qr(\"local-library-locator\", size: 3cm)\n\n#pic(\"qr:"+raw+"\", width: 3cm)\n")
	ms := `{"title":"T","links":{"local-library-locator":"` + url + `"},"formats":{"pdf":{},"html":{},"pptx":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for _, f := range []string{"pdf", "html", "pptx"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	dir := out
	b, err := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.html"))
	if err != nil {
		t.Fatal(err)
	}
	h := string(b)
	for _, label := range []string{"local-library-locator", raw} {
		i := strings.Index(h, "<span id=\"smitten-pic\"></span></p>\n<p>"+label+"</p>")
		if i < 0 || !strings.Contains(h[strings.LastIndex(h[:i], "<img"):i], "data:image/png;base64,") {
			t.Errorf("the html lacks the label %q as a paragraph right after its image", label)
		}
	}
	if strings.Contains(h, "<figcaption") || strings.Contains(h, "Figure") {
		t.Error("a label is not a figure caption")
	}
	pptx := slideText(t, filepath.Join(dir, "chili-book", "chili-book-v1.pptx"))
	if !strings.Contains(pptx, "local-library-locator") || !strings.Contains(pptx, "example.org/raw?a=1") {
		t.Error("the pptx lacks a label")
	}
	d, err := pdf.Open(filepath.Join(dir, "chili-book", "chili-book-v1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	pg, err := d.ReadPage(1, pdf.Options{NoImages: true})
	text := pdfText(pg.Lines)
	if err != nil || !strings.Contains(text, "local-library-locator") || !strings.Contains(text, raw) {
		t.Errorf("the PDF page lacks the labels: %v %v", pg.Lines, err)
	}
}

// A long label wraps inside the width of the code and the export still compiles: a 90-character URL
// and a 40-character name break over lines, and every character of them is in the PDF text.
func TestQRLongLabelWraps(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	raw := "https://example.org/" + strings.Repeat("abcdefghij", 7)
	name := "a-very-long-and-plain-link-name-here-ok"
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n#qr(\""+name+"\", size: 3cm)\n\n#qr(\""+raw+"\", size: 3cm)\n")
	ms := `{"title":"T","links":{"` + name + `":"https://example.org/n"},"formats":{"pdf":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pdf", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	d, err := pdf.Open(filepath.Join(out, "chili-book", "chili-book-v1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	pg, err := d.ReadPage(1, pdf.Options{NoImages: true})
	if err != nil {
		t.Fatal(err)
	}
	if flat := pdfText(pg.Lines); !strings.Contains(flat, name) || !strings.Contains(flat, raw) {
		t.Errorf("the PDF text lacks the long labels: %v", pg.Lines)
	}
	for _, l := range pg.Lines {
		if strings.Contains(l, "abcdefghij") && len(strings.ReplaceAll(l, "\u200b", "")) >= len(raw) {
			t.Errorf("the label did not wrap: %q", l)
		}
	}
}

// label-size and label-wrap on a call, and qr.labelSize and qr.labelWrap in the manuscript, never reach
// Typst's image() (it would refuse them) or Pandoc: every format exports and the label is there.
func TestQRLabelArgumentsAndSettingsExport(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= T\n\n#qr(\"local-library-locator\", label-size: 9pt, label-wrap: false)\n\n#pic(\"qr:https://example.org/b\", width: 3cm, label-wrap: true, label-width: 6cm, label-align: left)\n\n#qr(\"local-library-locator\", label-width: 40cm, label-align: center)\n")
	ms := `{"title":"T","links":{"local-library-locator":"https://example.org/locator"},"qr":{"labelSize":"10pt","labelWrap":false,"labelWidth":"5cm","labelAlign":"left"},"formats":{"pdf":{},"html":{}}}`
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smit.json"), []byte(ms), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	for _, f := range []string{"pdf", "html"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	b, err := os.ReadFile(filepath.Join(out, "chili-book", "chili-book-v1.html"))
	if err != nil {
		t.Fatal(err)
	}
	if h := string(b); strings.Count(h, "<p>local-library-locator</p>") != 2 || !strings.Contains(h, "<p>https://example.org/b</p>") || strings.Contains(h, "label-size") || strings.Contains(h, "label-wrap") || strings.Contains(h, "label-width") || strings.Contains(h, "label-align") {
		t.Errorf("the html lacks the labels or shows an argument: %s", h)
	}
}

// pageSizes gives the width and height in points of every page of a PDF.
func pageSizes(t *testing.T, file string) [][2]float64 {
	t.Helper()
	f, r, err := lp.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out [][2]float64
	for i := 1; i <= r.NumPage(); i++ {
		b := r.Page(i).V.Key("MediaBox")
		out = append(out, [2]float64{b.Index(2).Float64() - b.Index(0).Float64(), b.Index(3).Float64() - b.Index(1).Float64()})
	}
	return out
}

// landscapeDoc exports a portrait paragraph, a #landscape table of rows rows and a portrait
// paragraph to PDF and HTML, and gives the output folder.
func landscapeDoc(t *testing.T, pre, rows int) string {
	t.Helper()
	env, cfg := setup(t)
	ws := copySample(t)
	var cells strings.Builder
	for i := 1; i <= rows; i++ {
		cells.WriteString("[Row" + strconv.Itoa(i) + " a], [Row" + strconv.Itoa(i) + " b], [Row" + strconv.Itoa(i) + " c],\n")
	}
	lead := "Before the table.\n\n"
	if pre == 1 {
		lead += "#pagebreak()\n"
	}
	writeManuscript(t, ws, "= T\n\n"+lead+"#landscape[#table(columns: 3, table.header([Head A], [Head B], [Head C]),\n"+cells.String()+")]\n\nAfter the table.\n")
	out := t.TempDir()
	for _, f := range []string{"pdf", "html"} {
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", f, "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", f, r.code, r.errOut)
		}
	}
	return out
}

// #landscape puts its content on landscape pages and the text before and after stays on portrait
// pages. Pandoc formats show the table as written.
func TestLandscapePutsTheTableOnAWidePage(t *testing.T) {
	testutil.RequireTools(t)
	for _, pre := range []int{0, 1} {
		dir := landscapeDoc(t, pre, 3)
		sizes := pageSizes(t, filepath.Join(dir, "chili-book", "chili-book-v1.pdf"))
		if len(sizes) != 3 {
			t.Fatalf("pagebreak %d: %d pages, want 3: %v", pre, len(sizes), sizes)
		}
		if sizes[0][0] >= sizes[0][1] || sizes[1][0] <= sizes[1][1] || sizes[2][0] >= sizes[2][1] {
			t.Errorf("pagebreak %d: want portrait, landscape, portrait: %v", pre, sizes)
		}
		b, _ := os.ReadFile(filepath.Join(dir, "chili-book", "chili-book-v1.html"))
		h := string(b)
		for _, want := range []string{"Head A", "Row3 c", "Before the table.", "After the table."} {
			if !strings.Contains(h, want) {
				t.Errorf("the html lacks %q", want)
			}
		}
		if strings.Contains(h, "landscape") || strings.Contains(h, "flipped") {
			t.Error("the html shows stray text")
		}
	}
}

// A table longer than one landscape page runs on across landscape pages and repeats its header row.
func TestLandscapeTableRunsOnAndRepeatsItsHeader(t *testing.T) {
	testutil.RequireTools(t)
	dir := landscapeDoc(t, 0, 40)
	file := filepath.Join(dir, "chili-book", "chili-book-v1.pdf")
	sizes := pageSizes(t, file)
	if len(sizes) != 4 || sizes[1][0] <= sizes[1][1] || sizes[2][0] <= sizes[2][1] || sizes[3][0] >= sizes[3][1] {
		t.Fatalf("want portrait, 2 landscape, portrait: %v", sizes)
	}
	d, err := pdf.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, n := range []int{2, 3} {
		pg, err := d.ReadPage(n, pdf.Options{NoImages: true})
		if err != nil || !strings.Contains(strings.Join(pg.Lines, " "), "Head A") {
			t.Errorf("landscape page %d lacks the repeated header row: %v %v", n, pg.Lines, err)
		}
	}
}

// A Word file can come in and never goes out: --format docx is refused with the reason, and nothing is made.
func TestWordIsNotAnExportFormat(t *testing.T) {
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "docx", "--out", out)
	if ents, _ := os.ReadDir(out); r.code != 2 || !strings.Contains(r.errOut, "brings Word files in but does not make them") || len(ents) != 0 {
		t.Errorf("--format docx: exit %d, %d files, stderr %q", r.code, len(ents), r.errOut)
	}
	editManuscriptJSON(t, ws, func(m map[string]any) {
		m["formats"] = map[string]any{"pdf": map[string]any{}, "docx": map[string]any{}}
	})
	r = call(t, env, cfg, "chili-book", "--workspace", ws, "--out", out)
	if ents, _ := os.ReadDir(out); r.code != 1 || !strings.Contains(r.errOut, "error bad-option") || !strings.Contains(r.errOut, "brings Word files in but does not make them") || len(ents) != 0 {
		t.Errorf("docx in formats: exit %d, %d files, stderr %q", r.code, len(ents), r.errOut)
	}
}
