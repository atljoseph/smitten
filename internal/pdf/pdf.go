// Package pdf reads a PDF in pure Go for extract: the page count, the text of each page in
// the order the file draws it (with its line breaks), hidden text, link annotations, images
// and the file's own properties. It stands on github.com/ledongthuc/pdf for the file
// structure, fonts and text decoding, and adds what that library does not give: fill colour,
// text size and the image bytes. It never opens a link and never runs anything in the file.
package pdf

import (
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"

	lp "github.com/ledongthuc/pdf"
)

// ErrEncrypted is returned for a file that needs a password.
var ErrEncrypted = errors.New("the PDF is locked with a password")

// Doc is an open PDF.
type Doc struct {
	f *os.File
	r *lp.Reader
}

// Open opens a PDF. A file that needs a password gives ErrEncrypted; any other failure to
// parse gives an error that says the file could not be read.
func Open(path string) (d *Doc, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if x := recover(); x != nil {
			f.Close()
			d, err = nil, fmt.Errorf("the PDF is damaged (%v)", x)
		}
	}()
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	r, err := lp.NewReader(f, st.Size())
	if err != nil {
		f.Close()
		if errors.Is(err, lp.ErrInvalidPassword) {
			return nil, ErrEncrypted
		}
		return nil, fmt.Errorf("the PDF is damaged (%v)", err)
	}
	return &Doc{f: f, r: r}, nil
}

// Close closes the file.
func (d *Doc) Close() error { return d.f.Close() }

// Pages is the page count the file states.
func (d *Doc) Pages() (n int) {
	defer func() {
		if recover() != nil {
			n = 0
		}
	}()
	return d.r.NumPage()
}

// Sizes is the width and height of every page, in points, as its MediaBox gives them. A page with no
// box of its own takes the one of the group it is in.
func (d *Doc) Sizes() (out [][2]float64) {
	defer func() { _ = recover() }()
	for n := 1; n <= d.r.NumPage(); n++ {
		v := d.r.Page(n).V
		for v.Key("MediaBox").Len() != 4 && !v.Key("Parent").IsNull() {
			v = v.Key("Parent")
		}
		b := v.Key("MediaBox")
		out = append(out, [2]float64{b.Index(2).Float64() - b.Index(0).Float64(), b.Index(3).Float64() - b.Index(1).Float64()})
	}
	return out
}

// Meta returns the file's own title, subject, keywords and author strings, in that order,
// leaving out empty ones. These are the strings extract lists as hidden text of kind metadata.
func (d *Doc) Meta() (out [][2]string) {
	defer func() { _ = recover() }()
	info := d.r.Trailer().Key("Info")
	for _, k := range []string{"Title", "Subject", "Keywords", "Author"} {
		if s := strings.TrimSpace(info.Key(k).Text()); s != "" {
			out = append(out, [2]string{k, s})
		}
	}
	return out
}

// Hidden is text the page draws that a reader cannot see.
type Hidden struct {
	Kind string // "white-text" or "tiny-text"
	Text string
}

// Link is a link annotation or a web address printed in the text.
type Link struct {
	URL  string
	From string // "link" or "text"
}

// Image is one picture on a page, always re-encoded as PNG, so nothing of the original
// file's own metadata (such as location data) is kept.
type Image struct {
	PNG   []byte
	W, H  int
	Issue string // set when the image could not be saved; PNG is empty then
	// TooLarge is set when the image is over Options.MaxPixels (Issue is set too).
	TooLarge bool
}

// Page is what one page holds.
type Page struct {
	Lines  []string // visible text, one entry per line, in drawing order
	Hidden []Hidden
	Links  []Link
	Images []Image
	Shapes int // filled shapes drawn on the page (a QR code drawn as vector shapes is many of them)
	// Colors counts how often each coloured fill, stroke and text colour was painted on the
	// page, keyed "#rrggbb". Black, white and greys are left out.
	Colors map[string]int
}

// Options for reading a page.
type Options struct {
	MaxPixels int64 // an image with more pixels is not decoded and gets an Issue
	NoImages  bool  // skip images (the text-only readers)
}

// TinySize is the type size under which text counts as hidden, in points. A starting value.
const TinySize = 2.0

var urlRe = regexp.MustCompile(`https?://[^\s<>"')\]]+`)

// bareRe finds a web address printed without a scheme, such as Ready.gov/pets. It needs a dot
// in the host and a slash after it, so "e.g." and "and/or" are not taken for one.
var bareRe = regexp.MustCompile(`(?:^|[\s(<"'])((?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,}/[^\s<>"')\]]+)`)

// ReadPage reads page n (counted from 1). A page that cannot be parsed returns an error.
func (d *Doc) ReadPage(n int, o Options) (pg Page, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("page %d is damaged (%v)", n, x)
		}
	}()
	p := d.r.Page(n)
	if p.V.IsNull() {
		return pg, fmt.Errorf("page %d not found", n)
	}
	w := &walker{d: d, res: p.Resources(), opt: o, g: gstate{ctm: ident}}
	w.run(p.V.Key("Contents"), 0)
	w.flush()
	pg.Colors = w.colors
	pg.Lines, pg.Hidden, pg.Images, pg.Shapes = w.lines, w.hidden, w.images, w.shapes
	pg.Links = d.links(p, pg.Lines)
	return pg, nil
}

// links lists annotation links in position order (top to bottom, then left to right), then
// the web addresses in the text, leaving out one the annotations already gave.
func (d *Doc) links(p lp.Page, lines []string) []Link {
	type ann struct {
		url  string
		x, y float64
	}
	var anns []ann
	func() {
		defer func() { _ = recover() }()
		a := p.V.Key("Annots")
		for i := 0; i < a.Len(); i++ {
			v := a.Index(i)
			if v.Key("Subtype").Name() != "Link" {
				continue
			}
			u := v.Key("A").Key("URI")
			if u.Kind() != lp.String {
				continue
			}
			s := strings.TrimSpace(u.Text())
			if s == "" {
				continue
			}
			rc := v.Key("Rect")
			anns = append(anns, ann{s, rc.Index(0).Float64(), rc.Index(3).Float64()})
		}
	}()
	sort.SliceStable(anns, func(i, j int) bool {
		if anns[i].y != anns[j].y {
			return anns[i].y > anns[j].y
		}
		return anns[i].x < anns[j].x
	})
	var out []Link
	seen := map[string]bool{}
	for _, a := range anns {
		if !seen[a.url] {
			seen[a.url] = true
			out = append(out, Link{a.url, "link"})
		}
	}
	for _, l := range lines {
		for _, u := range urlRe.FindAllString(l, -1) {
			u = strings.TrimRight(u, ".,;:!?")
			if !seen[u] {
				seen[u] = true
				out = append(out, Link{u, "text"})
			}
		}
		rest := urlRe.ReplaceAllString(l, " ")
		for _, m := range bareRe.FindAllStringSubmatch(rest, -1) {
			u := strings.TrimRight(m[1], ".,;:!?")
			if !seen[u] {
				seen[u] = true
				out = append(out, Link{u, "text"})
			}
		}
	}
	return out
}

// mat is a PDF affine matrix [a b c d e f].
type mat [6]float64

var ident = mat{1, 0, 0, 1, 0, 0}

// mul returns m applied first, then n.
func (m mat) mul(n mat) mat {
	return mat{
		m[0]*n[0] + m[1]*n[2], m[0]*n[1] + m[1]*n[3],
		m[2]*n[0] + m[3]*n[2], m[2]*n[1] + m[3]*n[3],
		m[4]*n[0] + m[5]*n[2] + n[4], m[4]*n[1] + m[5]*n[3] + n[5],
	}
}

type gstate struct {
	ctm   mat
	white bool
	cs    string // colour space of the fill: "gray", "rgb", "cmyk", "other"; "" is the default for the operator used
	scs   string // the same for the stroke
	fill  string // "#rrggbb" of the fill, "" when unknown, grey or not a device space
	line  string // the same for the stroke
}

type walker struct {
	d   *Doc
	res lp.Value // the fonts, pictures and colour spaces the content being walked names: the page's, or a form's own
	opt Options

	g      gstate
	stack  []gstate
	tm     mat
	tlm    mat
	tl     float64
	tfs    float64
	enc    lp.TextEncoding
	fonts  map[string]*lp.Font
	widths map[string]*glyphWidths
	gw     *glyphWidths // widths of the current font
	endX   float64      // device x where the last visible text ended
	endOK  bool         // endX is known: the last show had a width for every glyph
	moved  bool         // a move came since the last show, so a new word may start
	curY   float64
	have   bool
	cur    strings.Builder // visible text of the current line
	hid    strings.Builder // hidden text being gathered
	hidK   string
	lines  []string
	hidden []Hidden
	images []Image
	depth  int
	shapes int // filled shapes so far
	colors map[string]int
	pend   int // shapes in the path being built
}

func (w *walker) flushHidden() {
	if t := strings.Join(strings.Fields(w.hid.String()), " "); t != "" {
		w.hidden = append(w.hidden, Hidden{Kind: w.hidK, Text: t})
	}
	w.hid.Reset()
	w.hidK = ""
}

// flushLine ends the visible line being built.
func (w *walker) flushLine() {
	if t := strings.Join(strings.Fields(w.cur.String()), " "); t != "" {
		w.lines = append(w.lines, t)
	}
	w.cur.Reset()
	w.have = false
}

func (w *walker) flush() {
	w.flushLine()
	w.flushHidden()
}

func (w *walker) size() float64 {
	m := w.tm.mul(w.g.ctm)
	return w.tfs * math.Hypot(m[2], m[3])
}

func (w *walker) fontFor(name string) *lp.Font {
	if w.fonts == nil {
		w.fonts = map[string]*lp.Font{}
	}
	if f, ok := w.fonts[name]; ok {
		return f
	}
	f := lp.Font{V: w.res.Key("Font").Key(name)}
	w.fonts[name] = &f
	return &f
}

// glyphWidths gives the width of a glyph in thousandths of the text size.
type glyphWidths struct {
	two bool // codes are two bytes (a Type0 font with an Identity encoding)
	f   lp.Font
	cid map[int]float64 // the W array of a Type0 font's descendant
	dw  float64
}

// widthsFor returns the widths of the font named name, or nil when it gives none.
func (w *walker) widthsFor(name string, f *lp.Font) *glyphWidths {
	if g, ok := w.widths[name]; ok {
		return g
	}
	if w.widths == nil {
		w.widths = map[string]*glyphWidths{}
	}
	g := readWidths(*f)
	w.widths[name] = g
	return g
}

func readWidths(f lp.Font) (g *glyphWidths) {
	defer func() {
		if recover() != nil {
			g = nil
		}
	}()
	if f.V.Key("Subtype").Name() != "Type0" {
		if f.V.Key("Widths").Len() == 0 {
			return nil
		}
		return &glyphWidths{f: f}
	}
	if !strings.HasPrefix(f.V.Key("Encoding").Name(), "Identity") {
		return nil
	}
	d := f.V.Key("DescendantFonts").Index(0)
	g = &glyphWidths{two: true, cid: map[int]float64{}, dw: 1000}
	if v := d.Key("DW"); v.Kind() == lp.Integer || v.Kind() == lp.Real {
		g.dw = v.Float64()
	}
	a := d.Key("W")
	for i := 0; i < a.Len(); {
		first := int(a.Index(i).Float64())
		next := a.Index(i + 1)
		if next.Kind() == lp.Array {
			for k := 0; k < next.Len(); k++ {
				g.cid[first+k] = next.Index(k).Float64()
			}
			i += 2
			continue
		}
		last, wd := int(next.Float64()), a.Index(i+2).Float64()
		for c := first; c <= last && c-first < 70000; c++ {
			g.cid[c] = wd
		}
		i += 3
	}
	return g
}

// width is the summed width of the glyphs in s, and false when any glyph has none.
func (g *glyphWidths) width(s string) (float64, bool) {
	if g == nil {
		return 0, false
	}
	var total float64
	step := 1
	if g.two {
		step = 2
		if len(s)%2 != 0 {
			return 0, false
		}
	}
	for i := 0; i < len(s); i += step {
		code := int(s[i])
		if g.two {
			code = code<<8 | int(s[i+1])
			wd, ok := g.cid[code]
			if !ok {
				wd = g.dw
			}
			total += wd
			continue
		}
		wd := g.f.Width(code)
		if wd <= 0 {
			return 0, false
		}
		total += wd
	}
	return total, true
}

// show draws text, then moves the text matrix past it.
func (w *walker) show(s string) {
	w.draw(s)
	w.advance(s)
}

// draw puts text on the visible line or in the hidden run.
func (w *walker) draw(s string) {
	enc := w.enc
	if enc == nil {
		return
	}
	text := enc.Decode(s)
	if text == "" {
		return
	}
	pos := w.tm.mul(w.g.ctm)
	y := pos[5]
	kind := ""
	switch {
	case w.g.white:
		kind = "white-text"
	case w.size() < TinySize:
		kind = "tiny-text"
	}
	if kind != "" {
		if w.hidK != kind {
			w.flushHidden()
		}
		w.hidK = kind
		if w.hid.Len() > 0 && w.moved && !strings.HasSuffix(w.hid.String(), " ") && !strings.HasPrefix(text, " ") {
			w.hid.WriteByte(' ')
		}
		w.hid.WriteString(text)
		w.moved = false
		return
	}
	w.flushHidden()
	w.paint(w.g.fill)
	if w.have && math.Abs(y-w.curY) > 1.0 {
		w.flushLine()
	}
	if w.have && w.moved && !strings.HasSuffix(w.cur.String(), " ") && !strings.HasPrefix(text, " ") && !w.joined(pos[4], y) {
		w.cur.WriteByte(' ')
	}
	w.cur.WriteString(text)
	w.curY, w.have, w.moved = y, true, false
}

// spaceGap is the gap, as a share of the text size, from which two pieces of text on a line
// are two words. A space is a quarter of the size or more; kerning and per-glyph positioning
// leave far less.
const spaceGap = 0.2

// joined says whether text starting at device x on the line at y continues the last text
// without a space: the last show ended where this one starts, give or take kerning.
func (w *walker) joined(x, y float64) bool {
	if !w.endOK || math.Abs(y-w.curY) > 1.0 {
		return false
	}
	gap, size := x-w.endX, w.size()
	return gap < spaceGap*size && gap > -0.5*size
}

// advance moves the text matrix past the glyphs of the raw string s that was just shown and
// notes where they end. It leaves endOK false when the font gives no width for a glyph.
func (w *walker) advance(s string) {
	total, ok := w.gw.width(s)
	w.endOK = ok
	if !ok {
		return
	}
	w.tm = mat{1, 0, 0, 1, total / 1000 * w.tfs, 0}.mul(w.tm)
	w.endX = w.tm.mul(w.g.ctm)[4]
}

func nums(args []lp.Value) []float64 {
	out := make([]float64, 0, len(args))
	for _, a := range args {
		if a.Kind() == lp.Integer || a.Kind() == lp.Real {
			out = append(out, a.Float64())
		}
	}
	return out
}

func popArgs(stk *lp.Stack) []lp.Value {
	var args []lp.Value
	for stk.Len() > 0 {
		args = append(args, stk.Pop())
	}
	for i, j := 0, len(args)-1; i < j; i, j = i+1, j-1 {
		args[i], args[j] = args[j], args[i]
	}
	return args
}

// run walks one content stream. A Form XObject is walked too, to three levels.
func (w *walker) run(strm lp.Value, depth int) {
	if strm.Kind() == lp.Null || depth > 3 {
		return
	}
	lp.Interpret(strm, func(stk *lp.Stack, op string) {
		args := popArgs(stk)
		n := nums(args)
		switch op {
		case "q":
			w.stack = append(w.stack, w.g)
		case "Q":
			if k := len(w.stack); k > 0 {
				w.g = w.stack[k-1]
				w.stack = w.stack[:k-1]
			}
		case "cm":
			if len(n) == 6 {
				w.g.ctm = mat{n[0], n[1], n[2], n[3], n[4], n[5]}.mul(w.g.ctm)
			}
		case "BT":
			w.tm, w.tlm = ident, ident
		case "g":
			w.g.white, w.g.cs, w.g.fill = len(n) == 1 && n[0] >= 0.99, "gray", ""
		case "rg":
			w.g.white, w.g.cs, w.g.fill = len(n) == 3 && n[0] >= 0.99 && n[1] >= 0.99 && n[2] >= 0.99, "rgb", hexOf("rgb", n)
		case "k":
			w.g.white, w.g.cs, w.g.fill = len(n) == 4 && n[0] <= 0.01 && n[1] <= 0.01 && n[2] <= 0.01 && n[3] <= 0.01, "cmyk", hexOf("cmyk", n)
		case "G":
			w.g.scs, w.g.line = "gray", ""
		case "RG":
			w.g.scs, w.g.line = "rgb", hexOf("rgb", n)
		case "K":
			w.g.scs, w.g.line = "cmyk", hexOf("cmyk", n)
		case "CS":
			w.g.scs, w.g.line = "other", ""
			if len(args) == 1 {
				w.g.scs = w.spaceKind(args[0].Name())
			}
		case "SC", "SCN":
			w.g.line = hexOf(w.g.scs, n)
		case "cs":
			// a new colour space starts at its initial colour, which is black
			w.g.white, w.g.cs, w.g.fill = false, "other", ""
			if len(args) == 1 {
				w.g.cs = w.spaceKind(args[0].Name())
			}
		case "sc", "scn":
			w.g.white, w.g.fill = isWhite(w.g.cs, n), hexOf(w.g.cs, n)
		case "Tf":
			if len(args) == 2 {
				f := w.fontFor(args[0].Name())
				w.enc = f.Encoder()
				w.gw = w.widthsFor(args[0].Name(), f)
				w.tfs = args[1].Float64()
			}
		case "TL":
			if len(n) == 1 {
				w.tl = n[0]
			}
		case "TD", "Td":
			if len(n) == 2 {
				if op == "TD" {
					w.tl = -n[1]
				}
				w.tlm = mat{1, 0, 0, 1, n[0], n[1]}.mul(w.tlm)
				w.tm = w.tlm
				w.moved = true
			}
		case "Tm":
			if len(n) == 6 {
				w.tm = mat{n[0], n[1], n[2], n[3], n[4], n[5]}
				w.tlm = w.tm
				w.moved = true
			}
		case "T*":
			w.nextLine()
		case "\"":
			if len(args) == 3 {
				w.nextLine()
				w.show(args[2].RawString())
			}
		case "'":
			if len(args) == 1 {
				w.nextLine()
				w.show(args[0].RawString())
			}
		case "Tj":
			if len(args) == 1 {
				w.show(args[0].RawString())
			}
		case "TJ":
			if len(args) == 1 {
				v := args[0]
				for i := 0; i < v.Len(); i++ {
					x := v.Index(i)
					if x.Kind() == lp.String {
						w.show(x.RawString())
					} else {
						w.tm = mat{1, 0, 0, 1, -x.Float64() / 1000 * w.tfs, 0}.mul(w.tm)
						if x.Float64() <= -250 {
							w.moved = true // a wide gap between pieces is a space
						}
					}
				}
			}
		case "re", "h":
			w.pend++
		case "f", "F", "f*", "B", "B*", "b", "b*":
			w.shapes += w.pend
			w.pend = 0
			w.paint(w.g.fill)
			if op != "f" && op != "F" && op != "f*" {
				w.paint(w.g.line)
			}
		case "S", "s":
			w.pend = 0
			w.paint(w.g.line)
		case "n":
			w.pend = 0
		case "Do":
			if len(args) == 1 {
				w.xobject(args[0].Name(), depth)
			}
		}
	})
}

func (w *walker) nextLine() {
	w.tlm = mat{1, 0, 0, 1, 0, -w.tl}.mul(w.tlm)
	w.tm = w.tlm
	w.moved = true
}

func (w *walker) xobject(name string, depth int) {
	x := w.res.Key("XObject").Key(name)
	switch x.Key("Subtype").Name() {
	case "Image":
		if !w.opt.NoImages {
			w.images = append(w.images, w.d.image(x, w.opt))
		}
	case "Form":
		g, res, fonts, widths, enc, gw, tfs := w.g, w.res, w.fonts, w.widths, w.enc, w.gw, w.tfs
		st := append([]gstate(nil), w.stack...)
		if m := x.Key("Matrix"); m.Len() == 6 {
			w.g.ctm = mat{m.Index(0).Float64(), m.Index(1).Float64(), m.Index(2).Float64(), m.Index(3).Float64(), m.Index(4).Float64(), m.Index(5).Float64()}.mul(w.g.ctm)
		}
		if r := x.Key("Resources"); !r.IsNull() { // a form without its own uses the page's
			w.res, w.fonts, w.widths = r, nil, nil
		}
		w.run(x, depth+1)
		w.g, w.stack, w.res, w.fonts, w.widths, w.enc, w.gw, w.tfs = g, st, res, fonts, widths, enc, gw, tfs
	}
}

// spaceKind names the kind of a colour space set with cs: "gray", "rgb", "cmyk", or "other"
// for one whose numbers do not mean light and dark the plain way (Separation, Indexed,
// Pattern, Lab, DeviceN).
func (w *walker) spaceKind(name string) (kind string) {
	defer func() {
		if recover() != nil {
			kind = "other"
		}
	}()
	switch name {
	case "DeviceGray", "G":
		return "gray"
	case "DeviceRGB", "RGB":
		return "rgb"
	case "DeviceCMYK", "CMYK":
		return "cmyk"
	}
	v := w.res.Key("ColorSpace").Key(name)
	if v.Kind() == lp.Name {
		return w.spaceKind(v.Name())
	}
	if v.Kind() != lp.Array || v.Len() == 0 {
		return "other"
	}
	switch v.Index(0).Name() {
	case "CalGray":
		return "gray"
	case "CalRGB":
		return "rgb"
	case "ICCBased":
		switch v.Index(1).Key("N").Int64() {
		case 1:
			return "gray"
		case 3:
			return "rgb"
		case 4:
			return "cmyk"
		}
	}
	return "other"
}

// isWhite says whether a fill set with sc or scn is white. Only a gray, rgb or cmyk space can
// be: a tint of 1 in a Separation space is full ink, which is dark.
func isWhite(cs string, n []float64) bool {
	if cs == "other" {
		return false
	}
	switch len(n) {
	case 1:
		return (cs == "" || cs == "gray") && n[0] >= 0.99
	case 3:
		return (cs == "" || cs == "rgb") && n[0] >= 0.99 && n[1] >= 0.99 && n[2] >= 0.99
	case 4:
		return (cs == "" || cs == "cmyk") && n[0] <= 0.01 && n[1] <= 0.01 && n[2] <= 0.01 && n[3] <= 0.01
	}
	return false
}

// paint counts one use of a colour on the page.
func (w *walker) paint(hex string) {
	if hex == "" {
		return
	}
	if w.colors == nil {
		w.colors = map[string]int{}
	}
	w.colors[hex]++
}

// hexOf gives "#rrggbb" for a colour set in a gray, rgb or cmyk space (cmyk is turned to rgb
// the plain way), or "" when the space is not one of them or the colour is black, white or grey.
func hexOf(cs string, n []float64) string {
	var r, g, b float64
	switch {
	case len(n) == 3 && (cs == "rgb" || cs == ""):
		r, g, b = n[0], n[1], n[2]
	case len(n) == 4 && (cs == "cmyk" || cs == ""):
		k := 1 - n[3]
		r, g, b = (1-n[0])*k, (1-n[1])*k, (1-n[2])*k
	default:
		return ""
	}
	to := func(v float64) int { return int(math.Round(math.Max(0, math.Min(1, v)) * 255)) }
	ri, gi, bi := to(r), to(g), to(b)
	hi, lo := max(ri, gi, bi), min(ri, gi, bi)
	if hi-lo < 24 {
		return "" // black, white or grey
	}
	return fmt.Sprintf("#%02x%02x%02x", ri, gi, bi)
}
