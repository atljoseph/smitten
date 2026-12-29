package assemble

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"smitten/internal/jsonc"
	"smitten/internal/settings"
)

// LibPath is where the stage folder of a PDF run holds the generated lib, and where every
// author file imports it from.
const LibPath = "/_smitten/lib.typ"

// BookletInput is the input Typst gets for a booklet, and CoverMark the label of what #cover,
// #inner-cover and #inner-cover-opposite leave then: {mark, page}, where mark is such as "inner-cover front".
const (
	BookletInput = "smitten-booklet"
	CoverMark    = "<smitten-cover>"
)

var imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true}

// ImageFile is one image in a declared alias folder, with the text assets.smit.json gives it.
type ImageFile struct {
	Alias, Rel string // the file is <alias>/<rel>, rel with forward slashes
	Abs        string
	Alt        string
	Caption    string
}

// assetEntry is one entry of assets.smit.json.
type assetEntry struct {
	Alt     string `json:"alt"`
	Caption string `json:"caption"`
}

// ImageFiles lists every image under every declared alias folder, alias by alias in order, each
// folder's files in byte order. Alt and caption come from the assets.smit.json that sits in
// the file's own folder.
func ImageFiles(aliases []settings.AliasDecl) []ImageFile {
	var out []ImageFile
	cache := map[string]map[string]assetEntry{}
	for _, a := range aliases {
		_ = filepath.WalkDir(a.Dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") || !imageExt[strings.ToLower(filepath.Ext(d.Name()))] {
				return nil
			}
			rel, err := filepath.Rel(a.Dir, p)
			if err != nil {
				return nil
			}
			dir := filepath.Dir(p)
			m, ok := cache[dir]
			if !ok {
				m = map[string]assetEntry{}
				if b, err := os.ReadFile(filepath.Join(dir, "assets.smit.json")); err == nil {
					_ = jsonc.Unmarshal(b, &m) // vet reports a bad file; export just reads what it can
				}
				cache[dir] = m
			}
			e := m[d.Name()]
			out = append(out, ImageFile{Alias: a.Name, Rel: filepath.ToSlash(rel), Abs: p, Alt: e.Alt, Caption: e.Caption})
			return nil
		})
	}
	return out
}

// typstString escapes text for a Typst string literal.
func typstString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.ReplaceAll(s, "\n", " ")
}

// DefaultQRSize is the width of a QR code when no qr.size setting is given.
const DefaultQRSize = "2.5cm"

// imageWidthOf is the resolved image.width, empty when the manuscript sets none.
func imageWidthOf(res *settings.Resolved) string {
	if res.Settings.Image.Width == nil {
		return ""
	}
	return *res.Settings.Image.Width
}

// qrSizeOf is the resolved qr.size, empty when no level sets it.
func qrSizeOf(res *settings.Resolved) string {
	if res.Settings.QR.Size == nil {
		return ""
	}
	return *res.Settings.QR.Size
}

// Caption is how the caption of a picture is set: the text under a QR code, or the caption of an image
// figure. The zero value is the built-in. For a QR code that is a size of a ninth of the code's width,
// wrapping inside the code's width, centered on the code; for an image, Typst's own caption.
type Caption struct {
	Size   string // a Typst length; empty follows the rendered width of the code (an image keeps its text size)
	NoWrap bool   // true keeps the caption on one line, past the picture's width if it is longer
	Width  string // a Typst length the caption wraps at, wider than the picture if it likes; empty is the picture's width
	Align  string // "left" starts the caption at the picture's left edge; empty or "center" centers it on the picture
}

// Captions are the setting defaults of the caption options: QR for a QR code, Image for any other picture.
type Captions struct{ QR, Image Caption }

// firstStr is the first of p that is set, empty when none is: the one seam where a caption setting
// falls back, new name first, then the old label name, then the image setting.
func firstStr(p ...*string) string {
	for _, v := range p {
		if v != nil {
			return *v
		}
	}
	return ""
}

// captionsOf is the resolved caption settings. A QR code takes qr.captionX, else the old qr.labelX, else
// image.captionX; an image takes image.captionX.
func captionsOf(res *settings.Resolved) Captions {
	q, i := res.Settings.QR, res.Settings.Image
	wrap := func(p ...*bool) bool {
		for _, v := range p {
			if v != nil {
				return !*v
			}
		}
		return false
	}
	return Captions{
		QR: Caption{
			Size:   firstStr(q.CaptionSize, q.LabelSize, i.CaptionSize),
			NoWrap: wrap(q.CaptionWrap, q.LabelWrap, i.CaptionWrap),
			Width:  firstStr(q.CaptionWidth, q.LabelWidth, i.CaptionWidth),
			Align:  firstStr(q.CaptionAlign, q.LabelAlign, i.CaptionAlign),
		},
		Image: Caption{
			Size:   firstStr(i.CaptionSize),
			NoWrap: wrap(i.CaptionWrap),
			Width:  firstStr(i.CaptionWidth),
			Align:  firstStr(i.CaptionAlign),
		},
	}
}

// typst is the Typst dictionary of the caption defaults.
func (c Caption) typst() string {
	size, wrap, width, align := "auto", "true", "auto", "center"
	if c.Size != "" {
		size = c.Size
	}
	if c.NoWrap {
		wrap = "false"
	}
	if c.Width != "" {
		width = c.Width
	}
	if c.Align != "" {
		align = c.Align
	}
	return "(size: " + size + ", wrap: " + wrap + ", width: " + width + ", align: " + align + ")"
}

// Lib writes _smitten/lib.typ: a dictionary that maps every source form pic() takes to the
// image's path in the stage folder, its alt text and its caption, and the pic function. The
// source forms are `alias/rel` for every image and the bare `rel` of a file that sits at the top
// of an alias folder, the first alias that holds it winning, as settings.FindImage resolves
// them. With strict, an unknown source panics with "smitten: no image <src>"; without it the
// call gives nothing, which the vet read uses so that one unknown source does not stop Pandoc
// (vet reports it from the pic scan). todo and swatch are in both: strict, todo is the note the theme
// draws and swatch reads colors.named from settings.json and panics on an unknown name; lenient, they
// are what Pandoc and the vet read can evaluate. qrs are the URLs of the doc's qr() calls: each maps to
// its PNG, QRFile, and an unknown one panics with "smitten: no qr <url>" under strict. links are
// the manuscript's named links, name to URL: go(name)[text] links to the URL, and a qr: source that is a name
// is looked up there first (qrs holds the resolved URLs); an unknown name panics under strict. imageWidth, when not empty, is the width of a picture that names no width or height (the image.width setting). qrSize is
// the Typst length of a QR code that names no size, the qr.size setting; empty is DefaultQRSize. caps are the
// defaults of the caption-size:, caption-wrap:, caption-width: and caption-align: arguments (see Captions), which
// label-size: and the other old label- names also give; the new name wins when a call has both. The text under a QR code is
// what the author wrote after qr: unless caption: is none or "". Strict, it is under the code, in a block that does not split across pages, sized from the
// code's measured width (a ninth of it) and wrapped inside it, or at caption-width: when that is given, clamped to the
// room on the page; centered on the code, or starting at its left edge with caption-align: left. The caption of an image
// figure takes the same four options, laid out against the picture's width. Lenient, Pandoc cannot measure, so the
// QR text is a plain paragraph after the image and the options have no effect.
func Lib(files []ImageFile, qrs []string, links map[string]string, qrSize, imageWidth string, caps Captions, strict bool) string {
	if qrSize == "" {
		qrSize = DefaultQRSize
	}
	type entry struct{ key, path, alt, caption string }
	var ents []entry
	seen := map[string]bool{}
	add := func(key string, f ImageFile) {
		if seen[key] {
			return
		}
		seen[key] = true
		ents = append(ents, entry{key, "/" + f.Alias + "/" + f.Rel, f.Alt, f.Caption})
	}
	for _, f := range files {
		add(f.Alias+"/"+f.Rel, f)
	}
	for _, f := range files {
		if !strings.Contains(f.Rel, "/") {
			add(path.Clean(f.Rel), f)
		}
	}
	sort.SliceStable(ents, func(i, j int) bool { return ents[i].key < ents[j].key })
	var b strings.Builder
	b.WriteString("// Generated by smitten. Do not edit.\n")
	if len(ents) == 0 {
		b.WriteString("#let smitten-pics = (:)\n")
	} else {
		b.WriteString("#let smitten-pics = (\n")
		for _, e := range ents {
			b.WriteString("  \"" + typstString(e.key) + "\": (path: \"" + typstString(e.path) + "\", alt: \"" + typstString(e.alt) + "\", caption: \"" + typstString(e.caption) + "\"),\n")
		}
		b.WriteString(")\n")
	}
	qrs = append([]string(nil), qrs...)
	sort.Strings(qrs)
	if len(qrs) == 0 {
		b.WriteString("#let smitten-qrs = (:)\n")
	} else {
		b.WriteString("#let smitten-qrs = (\n")
		for i, u := range qrs {
			if i > 0 && qrs[i-1] == u {
				continue
			}
			b.WriteString("  \"" + typstString(u) + "\": \"" + QRFile(u) + "\",\n")
		}
		b.WriteString(")\n")
	}
	names := make([]string, 0, len(links))
	for k := range links {
		names = append(names, k)
	}
	sort.Strings(names)
	if len(names) == 0 {
		b.WriteString("#let smitten-links = (:)\n")
	} else {
		b.WriteString("#let smitten-links = (\n")
		for _, k := range names {
			b.WriteString("  \"" + typstString(k) + "\": \"" + typstString(links[k]) + "\",\n")
		}
		b.WriteString(")\n")
	}
	b.WriteString("// The plain text of content, nested emphasis and links included.\n")
	b.WriteString("#let smitten-plain(c) = {\n")
	b.WriteString("  if type(c) == str { c }\n")
	b.WriteString("  else if c.func() == [ ].func() { \" \" }\n")
	b.WriteString("  else if c.has(\"text\") { c.text }\n")
	b.WriteString("  else if c.has(\"children\") { c.children.map(smitten-plain).join(\"\") }\n")
	b.WriteString("  else if c.has(\"body\") { smitten-plain(c.body) }\n")
	b.WriteString("  else { \"\" }\n")
	b.WriteString("}\n")
	// The setting defaults of the caption options. In pic every option is none until a call gives it, so a call
	// (caption-x, else the old label-x) beats the setting, and the setting beats the built-in.
	b.WriteString("#let smitten-caption = (qr: " + caps.QR.typst() + ", image: " + caps.Image.typst() + ")\n")
	// margin is Typst only. Pandoc passes over it, and the lenient text is in Prepared.Hash: a change there
	// would make every saved review look old.
	margin := ""
	if strict {
		margin = "margin: auto, "
	}
	b.WriteString("#let pic(src, alt: auto, caption: auto, caption-size: none, caption-wrap: none, caption-width: none, caption-align: none, label-size: none, label-wrap: none, label-width: none, label-align: none, " + margin + "..args) = {\n")
	b.WriteString("  let is-qr = src.starts-with(\"qr:\")\n")
	b.WriteString("  let a = if is-qr {\n")
	b.WriteString("    let url = smitten-links.at(src.slice(3), default: src.slice(3))\n")
	b.WriteString("    let p = smitten-qrs.at(url, default: none)\n")
	b.WriteString("    if p == none { none } else { (path: p, alt: url, caption: \"\") }\n")
	b.WriteString("  } else { smitten-pics.at(src, default: none) }\n")
	if strict {
		b.WriteString("  if a == none { panic(if is-qr { \"smitten: no qr \" + src.slice(3) } else { \"smitten: no image \" + src }) }\n")
	} else {
		b.WriteString("  if a == none { return [] }\n")
	}
	b.WriteString("  let alt-text = if alt != auto { alt } else if a.alt != \"\" { a.alt } else { none }\n")
	// A caption of none or "" shows nothing: no figure, and no link text under a QR code.
	b.WriteString("  let no-caption = caption != auto and (caption == none or caption == \"\")\n")
	b.WriteString("  let cap = if no-caption { none } else if caption != auto { caption } else if a.caption != \"\" { a.caption } else { none }\n")
	b.WriteString("  let dflt = smitten-caption.at(if is-qr { \"qr\" } else { \"image\" })\n")
	b.WriteString("  let c-size = if caption-size != none { caption-size } else if label-size != none { label-size } else { dflt.size }\n")
	b.WriteString("  let c-wrap = if caption-wrap != none { caption-wrap } else if label-wrap != none { label-wrap } else { dflt.wrap }\n")
	b.WriteString("  let c-width = if caption-width != none { caption-width } else if label-width != none { label-width } else { dflt.width }\n")
	b.WriteString("  let c-align = if caption-align != none { caption-align } else if label-align != none { label-align } else { dflt.align }\n")
	b.WriteString("  let sizing = if is-qr and args.named().at(\"width\", default: none) == none and args.named().at(\"height\", default: none) == none { (width: " + qrSize + ") } else { (:) }\n")
	if imageWidth != "" {
		b.WriteString("  let sizing = if not is-qr and args.named().at(\"width\", default: none) == none and args.named().at(\"height\", default: none) == none { (width: " + imageWidth + ") } else { sizing }\n")
	}
	// margin: 0 draws the code with no border, so its width is the size written. The border is otherwise in the picture.
	file := "a.path"
	if strict {
		file = "file"
		b.WriteString("  if margin != auto and (margin != 0 or is-qr == false) { panic(\"smitten: margin takes 0, on a QR code; for a border, put the code in a box with an inset\") }\n")
		b.WriteString("  let file = if margin == 0 { a.path.replace(\".png\", \"-bare.png\") } else { a.path }\n")
	}
	b.WriteString("  let img = image(" + file + ", alt: alt-text, ..sizing, ..args)\n")
	// The text under a QR code is what the author wrote after qr: (a link name, or the URL), not the resolved
	// URL. The caption options are parameters of pic, so they never reach image() through ..args.
	b.WriteString("  let qr-label = if is-qr and not no-caption { src.slice(3) } else { none }\n")
	if strict {
		// The code's width is measured as drawn (a width: 40% or a height: alone included). Wrap on: the
		// text sits in a block as wide as the code, or as caption-width when given (clamped to the room on the
		// page), and text that does not fit has a zero-width break between its characters (a URL has no
		// spaces). Wrap off: one line. Centered, the text is centered on the code and may run past both
		// sides; left, it starts at the code's left edge.
		b.WriteString("  let body = if qr-label != none {\n")
		b.WriteString("    block(breakable: false, layout(sz => {\n")
		b.WriteString("      set par(justify: false)\n")
		b.WriteString("      let w = measure(img, width: sz.width).width\n")
		b.WriteString("      let fs = if c-size == auto { w / 9 } else { c-size }\n")
		b.WriteString("      let one = text(size: fs, qr-label)\n")
		b.WriteString("      let x0 = (sz.width - w) / 2\n")
		b.WriteString("      let room = if c-align == left { sz.width - x0 } else { sz.width }\n")
		b.WriteString("      let lw = if c-width == auto { w } else { calc.min(measure(box(width: c-width)).width, room) }\n")
		b.WriteString("      let shown = if not c-wrap { box(width: measure(one).width, one) } else {\n")
		b.WriteString("        let t = if measure(one).width <= lw { one } else { text(size: fs, qr-label.clusters().join(sym.zws)) }\n")
		b.WriteString("        block(width: lw, align(if c-align == left { left } else { center }, t))\n")
		b.WriteString("      }\n")
		b.WriteString("      let row = if c-align == left { align(left, pad(left: x0, shown)) } else { align(center, shown) }\n")
		b.WriteString("      block(width: sz.width, stack(dir: ttb, spacing: fs * 0.5, align(center, img), row))\n")
		b.WriteString("    }))\n")
		b.WriteString("  } else if is-qr { block(width: 100%, align(center, img)) } else { img }\n")
		// The caption of a figure takes the same options against the picture's width. With none of them set
		// Typst's own caption stays; a size alone only sets the text size.
		b.WriteString("  let out = if cap == none { body } else {\n")
		b.WriteString("    show figure.caption: it => {\n")
		b.WriteString("      let it = if c-size == auto { it } else { text(size: c-size, it) }\n")
		b.WriteString("      if c-width == auto and c-align != left and c-wrap { it } else { layout(sz => {\n")
		b.WriteString("        set par(justify: false)\n")
		b.WriteString("        let w = measure(img, width: sz.width).width\n")
		b.WriteString("        let x0 = (sz.width - w) / 2\n")
		b.WriteString("        let room = if c-align == left { sz.width - x0 } else { sz.width }\n")
		b.WriteString("        let lw = if c-width == auto { w } else { calc.min(measure(box(width: c-width)).width, room) }\n")
		b.WriteString("        let shown = if not c-wrap { box(width: measure(it).width, it) } else { block(width: lw, align(if c-align == left { left } else { center }, it)) }\n")
		b.WriteString("        if c-align == left { align(left, pad(left: x0, shown)) } else { align(center, shown) }\n")
		b.WriteString("      }) }\n")
		b.WriteString("    }\n")
		b.WriteString("    figure(body, caption: cap)\n")
		b.WriteString("  }\n")
		b.WriteString("  [#out #metadata((src: src, alt: if alt-text == none { \"\" } else { alt-text }, caption: cap != none)) <smitten-pic>]\n")
	} else {
		b.WriteString("  let out = if cap != none { figure(img, caption: cap) } else { img }\n")
		b.WriteString("  [#out #metadata((src: src, alt: if alt-text == none { \"\" } else { alt-text }, caption: cap != none)) <smitten-pic>#if qr-label != none [\n\n#qr-label]]\n")
	}
	b.WriteString("}\n")
	b.WriteString("#let go(name, ..body) = {\n")
	b.WriteString("  let url = smitten-links.at(name, default: none)\n")
	if strict {
		b.WriteString("  if url == none { panic(\"smitten: no link \" + name) }\n")
	} else {
		b.WriteString("  if url == none { return [] }\n")
	}
	b.WriteString("  if body.pos().len() == 0 { link(url) } else { link(url, body.pos().first()) }\n")
	b.WriteString("}\n")
	b.WriteString("#let qr(url, size: " + qrSize + ", ..args) = pic(\"qr:\" + url, width: size, ..args)\n")
	if strict {
		// The theme draws the note: it shows a block labeled <smitten-todo> with the bar.
		b.WriteString("#let todo(body) = [#block[*To do:* #body] <smitten-todo>]\n")
		b.WriteString("#let landscape(body) = page(flipped: true, body)\n")
		// Only the booklet gets the marks. The break puts a mark on the page it is written for: after running
		// text it would else be on the page before. The other formats have none, since a theme that folds its
		// own pages counts the breaks.
		b.WriteString("#let smitten-mark(call, side) = {\n")
		b.WriteString("  if side not in (\"front\", \"back\") { panic(\"smitten: #\" + call + \" takes \\\"front\\\" or \\\"back\\\", not \" + repr(side)) }\n")
		b.WriteString("  if \"" + BookletInput + "\" in sys.inputs { pagebreak(weak: true); context [#metadata((mark: call + \" \" + side, page: here().page())) " + CoverMark + "] }\n")
		b.WriteString("}\n")
		b.WriteString("#let cover(side) = smitten-mark(\"cover\", side)\n")
		b.WriteString("#let inner-cover(side) = smitten-mark(\"inner-cover\", side)\n")
		b.WriteString("#let inner-cover-opposite(side) = smitten-mark(\"inner-cover-opposite\", side)\n")
		b.WriteString("#let smitten-named = json(\"/_smitten/settings.json\").at(\"colors\", default: (:)).at(\"named\", default: (:))\n")
		b.WriteString("#let swatch(name) = {\n")
		b.WriteString("  let v = smitten-named.at(name, default: none)\n")
		b.WriteString("  if v == none { panic(\"smitten: unknown swatch \" + name) }\n")
		b.WriteString("  rgb(v)\n")
		b.WriteString("}\n")
	} else {
		// Pandoc cannot read settings.json and keeps no #block; its rect becomes a Div, and the
		// empty labeled span first in it marks that Div as the note (export turns it into class todo).
		b.WriteString("#let todo(body) = rect[#[] <smitten-todo>*To do:* #body]\n")
		b.WriteString("#let swatch(name) = black\n")
		b.WriteString("#let landscape(body) = body\n")
		// Pandoc drops the text of a #page(...)[ ] call; this keeps it, as blocks of its own.
		b.WriteString("#show page: it => { parbreak(); it.body; parbreak() }\n")
	}
	return b.String()
}
