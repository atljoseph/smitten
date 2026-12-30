// Package extract reads a source into the extracted layout (extract.json, chunk-NN.md and
// images/) that `extract` and `docs new --source` share. A PDF is read in Go; a DOCX, PPTX or
// HTML file goes through Pandoc, always with --sandbox. It reads local files only, never
// opens a link and never runs anything inside the source.
package extract

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	_ "image/gif"  // image formats the images are read from
	_ "image/jpeg" // image formats the images are read from

	"smitten/internal/pdf"
	"smitten/internal/qr"
	docrules "smitten/internal/rules"
	"smitten/internal/tools"
)

// Types are the source types extract reads, with the dot, in lowercase.
var Types = []string{".pdf", ".docx", ".pptx", ".html", ".htm"}

// TypeOf returns the lowercase extension of path when extract reads it.
func TypeOf(path string) (string, bool) {
	ext := strings.ToLower(filepath.Ext(path))
	for _, t := range Types {
		if t == ext {
			return ext, true
		}
	}
	return ext, false
}

// NeedsPandoc is true for the types that go through Pandoc.
func NeedsPandoc(ext string) bool { return ext != ".pdf" }

// Refusal is a source that exists but cannot be taken: corrupt, locked or over a limit. A
// command exits 1 on it, not 2.
type Refusal struct{ Msg string }

func (r *Refusal) Error() string { return r.Msg }

func refuse(format string, a ...any) error { return &Refusal{fmt.Sprintf(format, a...)} }

// Limits are the limits on a hostile file. They are fields of one struct so a test can lower
// the one it checks. The starting values are to tune on the guide PDF in step 4a.
type Limits struct {
	MaxBytes  int64         // file size
	MaxPages  int           // pages of a PDF
	MaxPixels int64         // pixels in one image
	Timeout   time.Duration // time for one source
	Hook      func()        // a test sets it to wait past a lowered Timeout; called at each page and step
}

// VectorQRShapes is the number of filled shapes on a page from which extract flags a possible
// QR code drawn as shapes. A starting value, to tune on the guide PDF.
const VectorQRShapes = 40

// Options are the limits and the chunk sizes, all starting values.
type Options struct {
	Limits     Limits
	ChunkPages int // pages a chunk holds in a PDF
	ChunkWords int // words after which a source with no pages is cut at the next paragraph break
}

// DefaultOptions are the starting values the plan sets.
func DefaultOptions() Options {
	return Options{
		Limits:     Limits{MaxBytes: 50 << 20, MaxPages: 300, MaxPixels: 50_000_000, Timeout: 120 * time.Second},
		ChunkPages: 10,
		ChunkWords: 5000,
	}
}

// Defaults is what the commands use; a test sets it to lower a limit.
var Defaults = DefaultOptions()

// Tools says where Pandoc and Typst are and what environment they get. Neither is needed for a
// PDF: without Typst, a page drawn as shapes is only flagged.
type Tools struct {
	Pandoc string
	Typst  string
	Env    []string
}

// Manifest is extract.json.
type Manifest struct {
	Source   string         `json:"source"`
	Pages    int            `json:"pages,omitempty"`
	Chunks   []Chunk        `json:"chunks"`
	Sections []Section      `json:"sections,omitempty"` // the files of sections/, none for a PDF
	Images   []ImageRef     `json:"images"`
	Links    []Link         `json:"links"`
	Hidden   []Hidden       `json:"hidden"`
	Personal []Personal     `json:"personal"`
	Flags    []Flag         `json:"flags"`
	Palette  []PaletteColor `json:"palette,omitempty"`
	texts    []chunkText    // not written
}

type chunkText struct{ file, text string }

// PaletteColor is one colour the PDF paints: "#rrggbb", how often it paints it (fills, strokes
// and text) and the pages it appears on. Black, white and greys are not listed.
type PaletteColor struct {
	Color string `json:"color"`
	Uses  int    `json:"uses"`
	Pages []int  `json:"pages"`
}

// MaxPalette is how many colours extract.json lists.
const MaxPalette = 8

// topPalette keeps the MaxPalette most used colours, most used first (ties by colour).
func topPalette(uses map[string]int, pages map[string][]int) []PaletteColor {
	var out []PaletteColor
	for c, n := range uses {
		out = append(out, PaletteColor{Color: c, Uses: n, Pages: pages[c]})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Uses != out[j].Uses {
			return out[i].Uses > out[j].Uses
		}
		return out[i].Color < out[j].Color
	})
	if len(out) > MaxPalette {
		out = out[:MaxPalette]
	}
	return out
}

// Chunk is one chunk-NN.md and, for a PDF, the pages it covers.
type Chunk struct {
	File  string `json:"file"`
	Pages []int  `json:"pages,omitempty"`
}

// ImageRef is one saved image.
type ImageRef struct {
	File   string `json:"file"`
	Page   int    `json:"page,omitempty"`
	SameAs string `json:"sameAs,omitempty"` // the name of the file saved first when this picture has the same bytes: nothing new was written, and File is that first file
}

// Link is a link, a printed web address or a decoded QR code.
type Link struct {
	Page int    `json:"page,omitempty"`
	URL  string `json:"url"`
	From string `json:"from"`
}

// Hidden is text a reader cannot see.
type Hidden struct {
	Page int    `json:"page,omitempty"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Personal is a contact or identity detail a person must clear: a phone number or an email
// address. Pictures are not personal here: they are in Images, and a picture of a person is a
// face in the intake record, not an extract personal candidate.
type Personal struct {
	Page int    `json:"page,omitempty"`
	Kind string `json:"kind"`
	File string `json:"file,omitempty"`
	Text string `json:"text,omitempty"`
}

// Flag is something that could not be read or checked.
type Flag struct {
	Page  int    `json:"page,omitempty"`
	Issue string `json:"issue"`
}

// clock holds the time limit of one source.
type clock struct {
	start time.Time
	lim   Limits
}

func (c *clock) tick() error {
	if c.lim.Hook != nil {
		c.lim.Hook()
	}
	if c.lim.Timeout > 0 && time.Since(c.start) > c.lim.Timeout {
		return refuse("reading the file took longer than the limit of %s", c.lim.Timeout)
	}
	return nil
}

func (c *clock) remaining() time.Duration {
	if c.lim.Timeout <= 0 {
		return 24 * time.Hour
	}
	d := c.lim.Timeout - time.Since(c.start)
	if d < time.Millisecond {
		d = time.Millisecond
	}
	return d
}

// Build reads src and writes the layout into dst, an existing empty folder. A Refusal means the
// source cannot be taken (the command exits 1); any other error is a failure to run.
func Build(src, dst string, tl Tools, o Options) (*Manifest, error) {
	ext, ok := TypeOf(src)
	if !ok {
		return nil, fmt.Errorf("%s is not a type extract reads; it reads %s", filepath.Base(src), strings.Join(Types, ", "))
	}
	st, err := os.Stat(src)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%s is a folder", src)
	}
	if o.Limits.MaxBytes > 0 && st.Size() > o.Limits.MaxBytes {
		return nil, refuse("%s is %d bytes, over the limit of %d bytes", filepath.Base(src), st.Size(), o.Limits.MaxBytes)
	}
	ck := &clock{start: time.Now(), lim: o.Limits}
	if err := os.MkdirAll(filepath.Join(dst, "images"), 0o755); err != nil {
		return nil, err
	}
	b := &builder{src: src, dst: dst, o: o, ck: ck, tl: tl, seen: map[[sha256.Size]byte]saved{}, m: &Manifest{
		Source: filepath.Base(src), Chunks: []Chunk{}, Images: []ImageRef{}, Links: []Link{},
		Hidden: []Hidden{}, Personal: []Personal{}, Flags: []Flag{},
	}}
	if ext == ".pdf" {
		err = b.pdf()
	} else {
		err = b.pandoc(ext)
	}
	if err != nil {
		return nil, err
	}
	if err := b.write(); err != nil {
		return nil, err
	}
	return b.m, nil
}

type builder struct {
	src, dst string
	o        Options
	ck       *clock
	tl       Tools
	m        *Manifest
	seen     map[[sha256.Size]byte]saved // the images written so far, by the hash of their bytes
}

// saved is an image file written under images/ and the link of the QR code in it, if any.
type saved struct{ rel, qr string }

func (b *builder) write() error {
	for _, c := range b.m.texts {
		if err := os.WriteFile(filepath.Join(b.dst, c.file), []byte(c.text), 0o644); err != nil {
			return err
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(b.m); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(b.dst, "extract.json"), buf.Bytes(), 0o644)
}

var (
	phoneRe = regexp.MustCompile(`(?:^|\D)((?:1[\s.-]?)?(?:\(\d{3}\)|\d{3})[\s.-]*\d{3}[\s.-]*\d{4})(?:\D|$)`)
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+`)
	urlRe   = regexp.MustCompile(`https?://[^\s<>"')\]]+`)
)

func (b *builder) personalText(page int, text string) {
	for _, line := range strings.Split(text, "\n") {
		for _, m := range phoneRe.FindAllStringSubmatch(line, -1) {
			b.m.Personal = append(b.m.Personal, Personal{Page: page, Kind: "phone", Text: m[1]})
		}
		for _, e := range emailRe.FindAllString(line, -1) {
			b.m.Personal = append(b.m.Personal, Personal{Page: page, Kind: "email", Text: e})
		}
	}
}

func (b *builder) addLink(page int, url, from string) {
	for _, l := range b.m.Links {
		if l.Page == page && l.URL == url {
			return
		}
	}
	b.m.Links = append(b.m.Links, Link{Page: page, URL: url, From: from})
}

// saveImage writes a PNG or an SVG under images/ and decodes any QR code in it. A picture whose bytes
// are those of one saved before is not written again: it is listed with sameAs and gets the
// first file's QR link on its page. It returns the path of
// the file that holds the picture, relative to the extract folder.
func (b *builder) saveImage(name string, data []byte, page int) (string, error) {
	sum := sha256.Sum256(data)
	if first, ok := b.seen[sum]; ok {
		b.m.Images = append(b.m.Images, ImageRef{File: first.rel, Page: page, SameAs: path.Base(first.rel)})
		if first.qr != "" {
			b.addLink(page, first.qr, "qr")
		}
		return first.rel, nil
	}
	if err := os.WriteFile(filepath.Join(b.dst, "images", name), data, 0o644); err != nil {
		return "", err
	}
	rel := "images/" + name
	first := saved{rel: rel}
	b.m.Images = append(b.m.Images, ImageRef{File: rel, Page: page})
	if path.Ext(name) == ".svg" { // shapes, with no pixels to look for a code in
		b.seen[sum] = first
		return rel, nil
	}
	u, err := qr.Decode(data, b.o.Limits.MaxPixels)
	if err != nil {
		b.m.Flags = append(b.m.Flags, Flag{Page: page, Issue: fmt.Sprintf("image could not be checked for a QR code: %v", err)})
	} else if u != "" {
		first.qr = u
		b.addLink(page, u, "qr")
	}
	b.seen[sum] = first
	return rel, nil
}

// qrPage renders page n of the source PDF with Typst and decodes every QR code in the picture,
// adding each link with from "qr-page". It reports whether it found one. With no Typst, or when
// the render fails, it finds nothing and the page keeps its shapes flag: a missing program never
// breaks an extract.
func (b *builder) qrPage(n int) bool {
	if b.tl.Typst == "" {
		return false
	}
	abs, err := filepath.Abs(b.src)
	if err != nil {
		return false
	}
	dir, err := os.MkdirTemp("", "smitten-qrpage-")
	if err != nil {
		return false
	}
	defer os.RemoveAll(dir)
	doc := fmt.Sprintf("#set page(width: auto, height: auto, margin: 0pt)\n#image(%q, page: %d, width: 8.5in)\n", filepath.ToSlash(abs), n)
	typ, png := filepath.Join(dir, "page.typ"), filepath.Join(dir, "page.png")
	if os.WriteFile(typ, []byte(doc), 0o644) != nil {
		return false
	}
	if _, _, err := tools.Run(b.tl.Typst, []string{"compile", "--root", string(filepath.Separator), "--ppi", "200", typ, png}, dir, b.tl.Env, nil); err != nil {
		return false
	}
	data, err := os.ReadFile(png)
	if err != nil {
		return false
	}
	urls, err := qr.DecodeAll(data, b.o.Limits.MaxPixels)
	if err != nil {
		return false
	}
	for _, u := range urls {
		b.addLink(n, u, "qr-page")
	}
	return len(urls) > 0
}

func (b *builder) pdf() error {
	d, err := pdf.Open(b.src)
	if err != nil {
		if err == pdf.ErrEncrypted {
			return refuse("%s is locked with a password", filepath.Base(b.src))
		}
		if os.IsNotExist(err) {
			return err
		}
		return refuse("%s could not be read: %v", filepath.Base(b.src), err)
	}
	defer d.Close()
	pages := d.Pages()
	if pages <= 0 {
		return refuse("%s has no pages that can be read", filepath.Base(b.src))
	}
	if b.o.Limits.MaxPages > 0 && pages > b.o.Limits.MaxPages {
		return refuse("%s has %d pages, over the limit of %d", filepath.Base(b.src), pages, b.o.Limits.MaxPages)
	}
	b.m.Pages = pages
	for _, kv := range d.Meta() {
		b.m.Hidden = append(b.m.Hidden, Hidden{Kind: "metadata", Text: kv[0] + ": " + kv[1]})
	}
	pageText := make([]string, pages+1)
	colorUses, colorPages := map[string]int{}, map[string][]int{}
	for n := 1; n <= pages; n++ {
		if err := b.ck.tick(); err != nil {
			return err
		}
		pg, err := d.ReadPage(n, pdf.Options{MaxPixels: b.o.Limits.MaxPixels})
		if err != nil {
			return refuse("%s could not be read: %v", filepath.Base(b.src), err)
		}
		for c, k := range pg.Colors {
			colorUses[c] += k
			colorPages[c] = append(colorPages[c], n)
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "<!-- page %d -->\n", n)
		for _, l := range pg.Lines {
			sb.WriteString(l + "\n")
		}
		pageText[n] = sb.String()
		if len(pg.Lines) == 0 {
			b.m.Flags = append(b.m.Flags, Flag{Page: n, Issue: "no text found"})
		}
		for _, h := range pg.Hidden {
			b.m.Hidden = append(b.m.Hidden, Hidden{Page: n, Kind: h.Kind, Text: h.Text})
		}
		b.personalText(n, strings.Join(pg.Lines, "\n"))
		for _, l := range pg.Links {
			b.addLink(n, l.URL, l.From)
		}
		for i, im := range pg.Images {
			if im.Issue != "" {
				if im.TooLarge {
					return refuse("page %d: %s, over the limit of %d pixels", n, im.Issue, b.o.Limits.MaxPixels)
				}
				b.m.Flags = append(b.m.Flags, Flag{Page: n, Issue: im.Issue})
				continue
			}
			if _, err := b.saveImage(fmt.Sprintf("page-%02d-%d.png", n, i+1), im.PNG, n); err != nil {
				return err
			}
		}
		if pg.Shapes >= VectorQRShapes && !b.qrPage(n) {
			b.m.Flags = append(b.m.Flags, Flag{Page: n, Issue: fmt.Sprintf("%d shapes are drawn on this page; a QR code drawn as shapes is not decoded, so a person checks the page for one", pg.Shapes)})
		}
	}
	b.m.Palette = topPalette(colorUses, colorPages)
	b.m.Flags = append(b.m.Flags, Flag{Issue: "alt text not checked in PDF"})
	per := b.o.ChunkPages
	if per <= 0 {
		per = 10
	}
	for first, k := 1, 1; first <= pages; first, k = first+per, k+1 {
		last := min(first+per-1, pages)
		var sb strings.Builder
		for n := first; n <= last; n++ {
			sb.WriteString(pageText[n])
			if n < last {
				sb.WriteString("\n")
			}
		}
		name := fmt.Sprintf("chunk-%02d.md", k)
		b.m.Chunks = append(b.m.Chunks, Chunk{File: name, Pages: []int{first, last}})
		b.m.texts = append(b.m.texts, chunkText{name, sb.String()})
	}
	sortStable(b.m)
	return nil
}

// sortStable puts the lists in page order, keeping the order within a page.
func sortStable(m *Manifest) {
	sort.SliceStable(m.Images, func(i, j int) bool { return m.Images[i].Page < m.Images[j].Page })
	sort.SliceStable(m.Links, func(i, j int) bool { return m.Links[i].Page < m.Links[j].Page })
	sort.SliceStable(m.Personal, func(i, j int) bool { return m.Personal[i].Page < m.Personal[j].Page })
}

// runPandoc runs Pandoc with --sandbox always first, inside the time left.
func (b *builder) runPandoc(dir string, stdin []byte, args ...string) ([]byte, error) {
	so, se, err := tools.RunWithin(b.ck.remaining(), b.tl.Pandoc, append([]string{"--sandbox"}, args...), dir, b.tl.Env, stdin)
	if err != nil {
		if errors.Is(err, tools.ErrTooLong) {
			return nil, refuse("reading the file took longer than the limit of %s", b.o.Limits.Timeout)
		}
		msg := strings.TrimSpace(string(se))
		if msg == "" {
			msg = err.Error()
		}
		return nil, refuse("%s could not be read: %s", filepath.Base(b.src), msg)
	}
	return so, nil
}

func fmtName(ext string) string {
	if ext == ".htm" {
		return "html"
	}
	return strings.TrimPrefix(ext, ".")
}

// ReadText reads a file as plain words for compare. A PDF is read in Go and keeps its
// `<!-- page N -->` markers; DOCX, PPTX and HTML go through Pandoc as plain text with no
// wrapping; .md and .txt are taken as they are. The limits apply to every type but the last.
func ReadText(path string, tl Tools, o Options) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if st.IsDir() {
		return "", fmt.Errorf("%s is a folder", path)
	}
	if o.Limits.MaxBytes > 0 && st.Size() > o.Limits.MaxBytes {
		return "", refuse("%s is %d bytes, over the limit of %d bytes", filepath.Base(path), st.Size(), o.Limits.MaxBytes)
	}
	ck := &clock{start: time.Now(), lim: o.Limits}
	switch ext {
	case ".md", ".txt":
		b, err := os.ReadFile(path)
		return strings.ReplaceAll(string(b), "\r\n", "\n"), err
	case ".pdf":
		d, err := pdf.Open(path)
		if err != nil {
			if err == pdf.ErrEncrypted {
				return "", refuse("%s is locked with a password", filepath.Base(path))
			}
			return "", refuse("%s could not be read: %v", filepath.Base(path), err)
		}
		defer d.Close()
		pages := d.Pages()
		if pages <= 0 {
			return "", refuse("%s has no pages that can be read", filepath.Base(path))
		}
		if o.Limits.MaxPages > 0 && pages > o.Limits.MaxPages {
			return "", refuse("%s has %d pages, over the limit of %d", filepath.Base(path), pages, o.Limits.MaxPages)
		}
		var sb strings.Builder
		for n := 1; n <= pages; n++ {
			if err := ck.tick(); err != nil {
				return "", err
			}
			pg, err := d.ReadPage(n, pdf.Options{NoImages: true})
			if err != nil {
				return "", refuse("%s could not be read: %v", filepath.Base(path), err)
			}
			fmt.Fprintf(&sb, "<!-- page %d -->\n%s\n", n, strings.Join(pg.Lines, "\n"))
		}
		return sb.String(), nil
	case ".docx", ".pptx", ".html", ".htm":
		b := &builder{src: path, o: o, ck: ck, tl: tl}
		abs, _ := filepath.Abs(path)
		out, err := b.runPandoc(filepath.Dir(abs), nil, "--from", fmtName(ext), "--to", "json", abs)
		if err != nil {
			return "", err
		}
		if out, err = plainPictures(out); err != nil {
			return "", err
		}
		if out, err = b.runPandoc(filepath.Dir(abs), out, "--from", "json", "--to", "plain", "--wrap=none"); err != nil {
			return "", err
		}
		return strings.ReplaceAll(string(out), "\r\n", "\n"), nil
	}
	return "", fmt.Errorf("%s is not a type compare reads", path)
}

// plainPictures turns each picture of a Pandoc JSON document into its description. Pandoc writes a picture as
// plain text with brackets round that, and compare took "[A" for a word the new file had lost.
func plainPictures(doc []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.UseNumber()
	var d any
	if err := dec.Decode(&d); err != nil {
		return nil, err
	}
	docrules.Walk(d, func(m map[string]any) {
		if c, ok := m["c"].([]any); ok && m["t"] == "Image" && len(c) == 3 {
			m["t"], m["c"] = "Span", c[:2]
		}
	})
	return json.Marshal(d)
}

func decodeImage(data []byte, maxPixels int64) (png []byte, limit error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, nil
	}
	if maxPixels > 0 && int64(cfg.Width)*int64(cfg.Height) > maxPixels {
		return nil, refuse("an image of %d x %d pixels is over the limit of %d pixels", cfg.Width, cfg.Height, maxPixels)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, nil
	}
	var buf bytes.Buffer
	if err := encodePNG(&buf, img); err != nil {
		return nil, nil
	}
	return buf.Bytes(), nil
}

func encodePNG(buf *bytes.Buffer, img image.Image) error { return png.Encode(buf, img) }
