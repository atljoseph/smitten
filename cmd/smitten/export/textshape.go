package export

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"smitten/internal/assemble"
	"smitten/internal/rules"
	"smitten/internal/settings"
)

// textFormats is what Pandoc calls each format that is a text to read or edit, not a page: a book
// for a reader app (epub), GitHub Markdown, AsciiDoc and plain text.
var textFormats = map[string]string{"epub": "epub3", "md": "gfm", "adoc": "asciidoc", "txt": "plain"}

// textShape turns the Pandoc JSON of a manuscript into one of the textFormats. The page layout goes:
// page breaks, alignment boxes and the empty anchors the lib leaves. What is left is what a person
// would write by hand in that format.
type textShape struct {
	format string
	title  string
	toc    *outline // the #outline the manuscript has, nil for none

	linked map[string]bool // set by shape: the ids that a link in the document points at

	// set by shape for the caller
	cover    bool // something stands before the first heading
	tocDepth int  // the levels of the contents, counted from the first level of the sections
}

// adocTemplate is the header of an AsciiDoc file: the title and where the contents go. Pandoc's own
// has no depth and no heading for the contents, and puts them before the cover.
const adocTemplate = `= $title$
$if(toclevels)$
:toc: macro
:toc-title: $toc-title$
:toclevels: $toclevels$
$endif$

$body$
`

// shape edits the top-level blocks. The title comes off the page (a level 1 heading, or a line of
// the cover that is the title and nothing else), because each format has its own place for it.
func (o *textShape) shape(blocks []any) []any {
	blocks = hoistLabels(blocks)
	o.linked = map[string]bool{}
	rules.Walk(blocks, func(m map[string]any) {
		if id, ok := strings.CutPrefix(linkTarget(m), "#"); ok {
			o.linked[id] = true
		}
	})
	blocks = o.list(blocks)
	blocks, heading := o.takeTitle(blocks)
	top := topLevel(blocks)
	if o.toc != nil {
		o.tocDepth = o.toc.depth - top + 1
		if heading {
			o.tocDepth++ // the author counted the title as level 1
		}
		o.tocDepth = min(max(o.tocDepth, 1), 6)
	}
	nest(blocks)
	giveIDs(blocks)
	blocks = o.contents(blocks)
	o.cover = len(blocks) > 0 && !isHeadingAny(blocks[0])
	switch o.format { // in epub and adoc the title stands above level 1
	case "md":
		for _, b := range blocks { // the title is the one level 1 heading
			raise(b, -1)
		}
		blocks = append([]any{header(1, o.title)}, blocks...)
		githubLinks(blocks)
	case "txt":
		blocks = append([]any{header(1, o.title)}, blocks...)
	}
	switch o.format {
	case "adoc":
		return o.adocAnchors(blocks)
	case "txt":
		for _, b := range blocks {
			if attr, _ := headingParts(b); len(attr) == 3 {
				attr[0] = ""
			}
		}
	}
	return blocks
}

// adocAnchors writes the ids that links point at, and the links to them, as AsciiDoc does. Pandoc
// leaves out an id it takes for the automatic one, but Asciidoctor makes its own in another way.
func (o *textShape) adocAnchors(blocks []any) []any {
	out := make([]any, 0, len(blocks))
	for _, b := range blocks {
		if attr, _ := headingParts(b); len(attr) == 3 {
			if id := headingID(b); o.linked[id] {
				anchor := "[[" + id + "]]"
				if !anchorID.MatchString(id) {
					anchor = `[id="` + id + `"]`
				}
				out = append(out, raw("RawBlock", "asciidoc", anchor+"\n"))
			}
			attr[0] = ""
		}
		out = append(out, b)
	}
	rules.Walk(out, func(m map[string]any) {
		c := asList(m["c"])
		if id, ok := strings.CutPrefix(linkTarget(m), "#"); ok {
			text := append([]any{raw("RawInline", "asciidoc", "<<"+id+",")}, asList(c[1])...)
			m["t"], m["c"] = "Span", []any{noAttr(), append(text, raw("RawInline", "asciidoc", ">>"))}
			return
		}
		if (m["t"] == "Para" || m["t"] == "Plain") && listLike.MatchString(plainText(c)) {
			m["c"] = append([]any{raw("RawInline", "asciidoc", "{empty}")}, c...)
		}
	})
	return out
}

// anchorID matches an id that may stand in [[ ]]: one that starts with a digit may not.
var anchorID = regexp.MustCompile(`^[\pL_:][\pL\pN_:.-]*$`)

// listLike matches a paragraph that AsciiDoc would take for a list item, such as "Q. Why?".
var listLike = regexp.MustCompile(`^([0-9]+\.|[A-Za-z]\.|[ivxIVX]+\)|\.+|-|\*+)\s`)

// list edits a list of blocks or of inlines from the inside out; an element may become none, one or several.
func (o *textShape) list(in []any) []any {
	out := make([]any, 0, len(in))
	for _, v := range splitPictures(in) {
		m := asMap(v)
		if m == nil {
			if l, ok := v.([]any); ok {
				v = o.list(l)
			}
			out = append(out, v)
			continue
		}
		markTodo(m) // before the inside goes: it knows the note by an empty anchor
		if c, ok := m["c"].([]any); ok && m["t"] != "Code" && m["t"] != "CodeBlock" {
			m["c"] = o.list(c)
		}
		out = append(out, o.node(m)...)
	}
	return out
}

// splitPictures gives a picture that stands among the words of a paragraph a paragraph of its own.
// Typst sets it on a line of its own too, unless it is in a box, which is a Span here.
func splitPictures(in []any) []any {
	var out []any
	for _, v := range in {
		m := asMap(v)
		if m["t"] != "Para" && m["t"] != "Plain" {
			out = append(out, v)
			continue
		}
		c := asList(m["c"])
		start := 0
		part := func(end int) {
			words := c[start:end]
			for len(words) > 0 && isSpace(words[0]) {
				words = words[1:]
			}
			for len(words) > 0 && isSpace(words[len(words)-1]) {
				words = words[:len(words)-1]
			}
			if len(words) > 0 {
				out = append(out, map[string]any{"t": "Para", "c": words})
			}
		}
		for i, x := range c {
			if asMap(x)["t"] == "Image" && len(c) > 1 {
				part(i)
				out = append(out, map[string]any{"t": "Para", "c": []any{x}})
				start = i + 1
			}
		}
		if start == 0 {
			out = append(out, v)
		} else {
			part(len(c))
		}
	}
	return out
}

func isSpace(v any) bool {
	t := asMap(v)["t"]
	return t == "Space" || t == "SoftBreak" || t == "LineBreak"
}

// node is what one block or inline becomes, its inside already edited.
func (o *textShape) node(m map[string]any) []any {
	same := []any{m}
	c, _ := m["c"].([]any)
	switch m["t"] {
	case "Para", "Plain":
		if strings.TrimSpace(plainText(c)) == "" && !holds(c, "Image", "Math", "RawInline") && !o.holdsAnchor(c) {
			return nil
		}
	case "Div":
		if isBreak(m) || len(c) != 2 {
			return nil
		}
		attr, _ := c[0].([]any)
		inner, _ := c[1].([]any)
		id, classes := attrOf(attr)
		switch {
		case o.linked[id]:
			if o.format != "epub" {
				attr[1], attr[2] = []any{}, []any{}
			}
			return same
		case len(inner) == 0:
			return nil
		case o.format == "epub" && !holds(inner, "Header"): // a chapter starts only at a top-level heading
			return same
		case len(classes) == 1 && classes[0] == "todo":
			return []any{map[string]any{"t": "BlockQuote", "c": inner}}
		}
		return inner
	case "Span":
		if len(c) != 2 {
			return nil
		}
		attr, _ := c[0].([]any)
		inner, _ := c[1].([]any)
		id, _ := attrOf(attr)
		switch {
		case o.linked[id]:
			return same
		case o.format == "epub" && len(inner) > 0:
			return same
		}
		return inner
	case "Figure":
		return o.figure(m, c)
	case "Table":
		if cells, ok := layoutCells(c); ok {
			return cells
		}
		if o.format == "md" {
			for _, part := range c[min(3, len(c)):] {
				flatCells(part)
			}
		}
	case "Image":
		if len(c) != 3 {
			return nil
		}
		if o.format == "txt" && strings.TrimSpace(plainText(c[1])) == "" {
			return nil
		}
		if o.format == "adoc" {
			c[1] = []any{raw("RawInline", "asciidoc", adocAlt(plainText(c[1])))}
		}
		if o.format == "md" {
			c[0] = noAttr() // a size would turn the picture into raw html that GitHub then ignores
		}
		if o.format == "epub" {
			fixedSize(c[0])
		}
	case "Link":
		if url := linkTarget(m); o.format == "txt" && url != "" {
			inl, _ := c[1].([]any)
			said := plainText(inl)
			if bare := strings.TrimPrefix(url, "mailto:"); !strings.HasPrefix(url, "#") && !strings.Contains(said, bare) {
				inl = append(append([]any{}, inl...), space(), str("("+bare+")"))
			}
			return inl
		}
	}
	return same
}

// fixedSize turns each size of a picture in inches, centimeters, millimeters or points into pixels.
// Pandoc writes pixels as an attribute and the rest as a style, which some readers drop.
func fixedSize(attr any) {
	a := asList(attr)
	if len(a) != 3 {
		return
	}
	for _, x := range asList(a[2]) {
		kv := asList(x)
		if len(kv) != 2 || kv[0] != "width" && kv[0] != "height" {
			continue
		}
		v, _ := kv[1].(string)
		for unit, px := range map[string]float64{"in": 96, "cm": 96 / 2.54, "mm": 96 / 25.4, "pt": 96.0 / 72} {
			if n, err := strconv.ParseFloat(strings.TrimSuffix(v, unit), 64); err == nil && strings.HasSuffix(v, unit) {
				kv[1] = strconv.Itoa(int(math.Round(n*px))) + "px"
			}
		}
	}
}

// adocAlt quotes the text of a picture, which AsciiDoc else cuts at the first comma. The characters
// that it would read as markup are written as their numbers.
func adocAlt(s string) string {
	var b strings.Builder
	for _, r := range squeeze(s) {
		if strings.ContainsRune("\"[]{}*_`#^~+<>|\\", r) {
			fmt.Fprintf(&b, "&#%d;", r)
		} else {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return `"` + b.String() + `"`
}

// layoutCells are the contents of a table that only places things on the page: it has no header row,
// and it is one row, or it holds headings or rules.
func layoutCells(c []any) ([]any, bool) {
	if len(c) != 6 || len(tableRows(c[3], 1)) > 0 {
		return nil, false
	}
	var rows []any
	for _, body := range asList(c[4]) {
		rows = append(append(rows, tableRows(body, 2)...), tableRows(body, 3)...)
	}
	rows = append(rows, tableRows(c[5], 1)...)
	if len(rows) != 1 && !holds(rows, "Header", "HorizontalRule") {
		return nil, false
	}
	var out []any
	for _, row := range rows {
		for _, cell := range tableRows(row, 1) {
			if l := asList(cell); len(l) == 5 {
				for _, b := range asList(l[4]) {
					switch m := asMap(b); m["t"] {
					case "HorizontalRule":
						continue
					case "Plain":
						m["t"] = "Para"
					}
					out = append(out, b)
				}
			}
		}
	}
	return out, true
}

// tableRows is the list at place i of a part of a Pandoc table: the rows of a head, a body or a
// foot, or the cells of a row.
func tableRows(part any, i int) []any {
	if l := asList(part); len(l) > i {
		return asList(l[i])
	}
	return nil
}

// figure keeps a figure that has a caption where the format has figures. Elsewhere, the caption is a
// line of its own under what it describes; a figure with no caption is only what it holds.
func (o *textShape) figure(m map[string]any, c []any) []any {
	if len(c) != 3 {
		return nil
	}
	body, _ := c[2].([]any)
	var caption []any
	if cp, _ := c[1].([]any); len(cp) == 2 {
		caption, _ = cp[1].([]any)
	}
	id, _ := attrOf(asList(c[0]))
	if o.linked[id] || (o.format == "epub" && len(caption) > 0) {
		return []any{m}
	}
	if len(caption) == 0 {
		return body
	}
	if o.format == "adoc" && len(body) == 1 {
		switch asMap(body[0])["t"] {
		case "Para", "Plain":
			return []any{m}
		case "Table":
			if t, _ := asMap(body[0])["c"].([]any); len(t) > 1 {
				t[1] = c[1]
				return body
			}
		}
	}
	if o.format == "txt" && strings.TrimSpace(plainText(caption)) == strings.TrimSpace(plainText(body)) {
		return body // the picture's alt text already stands there in its place
	}
	for _, b := range caption {
		if p := asMap(b); p["t"] == "Para" || p["t"] == "Plain" {
			p["t"] = "Para"
			if o.format != "txt" {
				p["c"] = []any{map[string]any{"t": "Emph", "c": p["c"]}}
			}
		}
	}
	return append(append([]any{}, body...), caption...)
}

// takeTitle removes the title from the cover, the blocks before the first section. heading says it
// was the level 1 heading.
func (o *textShape) takeTitle(blocks []any) (rest []any, heading bool) {
	want := squeeze(foldTitle(o.title))
	for i, b := range blocks {
		h := isHeadingAny(b)
		if h && !isHeading(b, 1) {
			break
		}
		if t := asMap(b)["t"]; h || t == "Para" || t == "Plain" {
			if squeeze(foldTitle(plainText(blockInlines(b)))) == want {
				return append(append([]any{}, blocks[:i]...), blocks[i+1:]...), h
			}
		}
		if h {
			break
		}
	}
	return blocks, false
}

// contents puts the contents where the author wrote #outline(...), or before the first heading. In
// an epub they are the book's own navigation, in AsciiDoc a macro, in the others a list.
func (o *textShape) contents(blocks []any) []any {
	at := -1
	for i, b := range blocks {
		if isOutlineMark(b) {
			at = i
			break
		}
	}
	blocks = dropOutlineMark(blocks)
	if o.toc == nil || o.format == "epub" {
		return blocks
	}
	var entries []any
	for i, b := range blocks {
		if !isHeadingAny(b) {
			continue
		}
		if at < 0 {
			at = i
		}
		if levelOf(b) <= o.tocDepth && !unlisted(b) {
			entries = append(entries, b)
		}
	}
	if len(entries) == 0 {
		return blocks
	}
	var toc []any
	if o.format == "adoc" {
		toc = []any{raw("RawBlock", "asciidoc", "toc::[]\n\n")}
	} else {
		if o.toc.title != "" {
			toc = append(toc, header(1, o.toc.title))
		}
		toc = append(toc, o.tocList(entries))
	}
	out := append([]any{}, blocks[:at]...)
	for _, b := range append(toc, blocks[at:]...) {
		if o.format == "adoc" && isHeadingAny(b) && unlisted(b) { // AsciiDoc lists every heading that is not discrete
			out = append(out, raw("RawBlock", "asciidoc", "[discrete]\n"))
		}
		out = append(out, b)
	}
	return out
}

// tocList nests the headings under one another; in md each entry links to its heading.
func (o *textShape) tocList(hs []any) any {
	var items []any
	for i := 0; i < len(hs); {
		end := i + 1
		for end < len(hs) && levelOf(hs[end]) > levelOf(hs[i]) {
			end++
		}
		text := []any{str(squeeze(plainText(headingInlines(hs[i]))))}
		if o.format == "md" {
			text = []any{map[string]any{"t": "Link", "c": []any{noAttr(), text, []any{"#" + headingID(hs[i]), ""}}}}
		}
		item := []any{map[string]any{"t": "Plain", "c": text}}
		if end > i+1 {
			item = append(item, o.tocList(hs[i+1:end]))
		}
		items = append(items, item)
		i = end
	}
	return map[string]any{"t": "BulletList", "c": items}
}

// githubLinks points every link inside the document at the anchor GitHub makes for the heading,
// since GitHub Markdown has no way to give a heading an id of its own.
func githubLinks(blocks []any) {
	to, used := map[string]string{}, map[string]bool{}
	rules.Walk(blocks, func(m map[string]any) {
		if !isHeadingAny(m) {
			return
		}
		base := githubSlug(plainText(headingInlines(m)))
		s := base
		for n := 1; used[s]; n++ {
			s = base + "-" + strconv.Itoa(n)
		}
		used[s] = true
		if attr, _ := headingParts(m); len(attr) == 3 {
			if id := headingID(m); id != "" {
				to[id] = s
			}
			attr[0] = ""
		}
	})
	rules.Walk(blocks, func(m map[string]any) {
		if id, ok := strings.CutPrefix(linkTarget(m), "#"); ok && to[id] != "" {
			m["c"].([]any)[2].([]any)[0] = "#" + to[id]
		}
	})
}

// githubSlug is the anchor GitHub gives a heading: lower case, a hyphen for each space, and no
// character but letters, digits, hyphens and underscores.
func githubSlug(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == ' ':
			return '-'
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r):
			return r
		}
		return -1
	}, strings.ToLower(strings.TrimSpace(s)))
}

// flatCells makes each table cell of only paragraphs one paragraph, its line breaks written as <br>,
// so that the table is a Markdown table and not raw html.
func flatCells(v any) {
	l, ok := v.([]any)
	if !ok {
		return
	}
	if len(l) == 5 && strings.HasPrefix(fmt.Sprint(asMap(l[1])["t"]), "Align") {
		cell, _ := l[4].([]any)
		var text []any
		for _, b := range cell {
			if t := asMap(b)["t"]; t != "Para" && t != "Plain" {
				return
			}
			if text != nil {
				text = append(text, raw("RawInline", "html", "<br>"))
			}
			text = append(text, blockInlines(b)...)
		}
		rules.Walk(text, func(m map[string]any) {
			if m["t"] == "LineBreak" {
				m["t"], m["c"] = "RawInline", []any{"html", "<br>"}
			}
		})
		if len(cell) > 0 {
			l[4] = []any{map[string]any{"t": "Plain", "c": text}}
		}
		return
	}
	for _, x := range l {
		flatCells(x)
	}
}

// picturesDir ends the name of the folder of pictures beside a version's files: <doc>-<version>-assets.
const picturesDir = "assets"

// linksPictures says whether a file of the format links to its pictures instead of holding them: md
// and adoc always, html when formats.html.folder asks for it. They all share one folder.
func linksPictures(format string, st settings.Settings) bool {
	return format == "md" || format == "adoc" || format == "html" && st.HTMLFolder()
}

// linksPictures is the same for this job. The preview command always makes one file.
func (j *job) linksPictures(format string) bool {
	return !j.s.o.live && linksPictures(format, j.res.Settings)
}

// pictures names the files of that folder: the name each one gets, by its path in the stage
// folder ("/alias/file.png").
type pictures struct {
	dir   string            // the folder, as a file links to it
	names map[string]string // by stage path
	links map[string]string // the name of a link, by its URL, which names its QR code
	qrs   map[string]string // the URL of a QR code, by its stage path
}

func (j *job) newPictures(qrs []string) *pictures {
	p := &pictures{dir: settings.ExportName(j.res.Doc, j.res.Version) + "-" + picturesDir, names: map[string]string{}, links: map[string]string{}, qrs: map[string]string{}}
	var names []string
	for n := range j.res.Settings.Links {
		names = append(names, n)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names))) // the first name in order wins
	for _, n := range names {
		p.links[j.res.Settings.Links[n]] = n
	}
	for _, u := range qrs {
		p.qrs[assemble.QRFile(u)], p.qrs[assemble.QRBareFile(u)] = u, u
	}
	return p
}

// add gives the picture its name and returns the link to it.
func (p *pictures) add(src string) string {
	if n := p.names[src]; n != "" {
		return p.dir + "/" + n
	}
	name := path.Base(src)
	if u, ok := p.qrs[src]; ok {
		if name = "qr-" + p.links[u] + ".png"; p.links[u] == "" {
			name = "qr-" + assemble.Hash(u)[:8] + ".png"
		}
	}
	name = strings.Map(func(r rune) rune {
		if r == '-' || r == '_' || r == '.' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '-' // a space or a bracket would break the link
	}, name)
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for n := 2; p.taken(name); n++ {
		name = base + "-" + strconv.Itoa(n) + ext
	}
	p.names[src] = name
	return p.dir + "/" + name
}

// taken ignores case, as the file systems of macOS and Windows do.
func (p *pictures) taken(name string) bool {
	for _, n := range p.names {
		if strings.EqualFold(n, name) {
			return true
		}
	}
	return false
}

// textArgs are Pandoc's arguments for one of the textFormats, after the ones every format gets.
func (j *job) textArgs(o *textShape) ([]string, error) {
	title := []string{"--metadata", "title=" + o.title}
	switch o.format {
	case "md":
		return []string{"--wrap", "none"}, nil
	case "adoc":
		tpl := filepath.Join(j.work, "adoc.template")
		if err := writeText(tpl, adocTemplate); err != nil {
			return nil, err
		}
		args := append([]string{"--wrap", "none", "--template", tpl}, title...)
		if o.toc != nil {
			args = append(args, "--variable", "toclevels="+strconv.Itoa(o.tocDepth), "--variable", "toc-title="+o.toc.title)
		}
		return args, nil
	case "epub":
		css, err := j.cssArgs("epub")
		if err != nil {
			return nil, err
		}
		args := append(css, title...)
		lang, _ := j.themeSettings("epub")["lang"].(string)
		// the same doc and version keep one identifier, so a reader app replaces its copy of the book
		sum := sha256.Sum256([]byte(j.res.Doc + "\x00" + j.res.Version + "\x00" + o.title))
		args = append(args, "--metadata", "lang="+lang, "--metadata", "date="+j.date(),
			"--metadata", fmt.Sprintf("identifier=urn:smitten:%x", sum[:16]), "--split-level", "1")
		for _, a := range j.res.Layers.Manuscript.Authors {
			args = append(args, "--metadata", "author="+a)
		}
		if o.cover { // Pandoc puts the title over the cover, so a page for the title would repeat it
			args = append(args, "--epub-title-page=false")
		}
		if o.toc != nil {
			args = append(args, "--toc", "--toc-depth", strconv.Itoa(o.tocDepth))
			if o.toc.title != "" {
				args = append(args, "--metadata", "toc-title="+o.toc.title)
			}
		}
		return args, nil
	}
	return nil, nil
}

func asList(v any) []any { l, _ := v.([]any); return l }

func noAttr() []any { return []any{"", []any{}, []any{}} }

func str(s string) any { return map[string]any{"t": "Str", "c": s} }

// raw is a RawBlock or a RawInline: text that goes into the format as it is.
func raw(kind, format, text string) any {
	return map[string]any{"t": kind, "c": []any{format, text}}
}

func space() any { return map[string]any{"t": "Space"} }

func header(level int, text string) any {
	return map[string]any{"t": "Header", "c": []any{level, noAttr(), []any{str(text)}}}
}

func squeeze(s string) string { return strings.Join(strings.Fields(s), " ") }

// attrOf is the id and the classes of a Pandoc attr.
func attrOf(attr []any) (id string, classes []any) {
	if len(attr) != 3 {
		return "", nil
	}
	id, _ = attr[0].(string)
	return id, asList(attr[1])
}

// linkTarget is where a Link points, "" for anything else.
func linkTarget(m map[string]any) string {
	if m["t"] != "Link" {
		return ""
	}
	if c := asList(m["c"]); len(c) == 3 {
		if t := asList(c[2]); len(t) > 0 {
			s, _ := t[0].(string)
			return s
		}
	}
	return ""
}

// blockInlines are the inlines of a paragraph or a heading.
func blockInlines(b any) []any {
	if isHeadingAny(b) {
		return headingInlines(b)
	}
	return asList(asMap(b)["c"])
}

// holds reports whether v has a node of one of the kinds anywhere inside.
func holds(v []any, kinds ...string) bool {
	found := false
	rules.Walk(v, func(m map[string]any) {
		for _, k := range kinds {
			found = found || m["t"] == k
		}
	})
	return found
}

// holdsAnchor reports whether v has a span that a link points at.
func (o *textShape) holdsAnchor(v []any) bool {
	found := false
	rules.Walk(v, func(m map[string]any) {
		if c := asList(m["c"]); m["t"] == "Span" && len(c) == 2 {
			id, _ := attrOf(asList(c[0]))
			found = found || o.linked[id]
		}
	})
	return found
}

// levelOf is the level of a heading, 0 for any other block.
func levelOf(b any) int {
	if !isHeadingAny(b) {
		return 0
	}
	switch n := asList(asMap(b)["c"])[0].(type) {
	case json.Number:
		v, _ := n.Int64()
		return int(v)
	case int:
		return n
	}
	return 0
}

// topLevel is the smallest heading level among the blocks, 1 when there is no heading.
func topLevel(blocks []any) int {
	top := 0
	for _, b := range blocks {
		if l := levelOf(b); l > 0 && (top == 0 || l < top) {
			top = l
		}
	}
	return max(top, 1)
}

// nest gives each heading the level of its place: 1 plus the number of headings it stands under. So
// the first is at level 1, none is more than one level below the one before it, and chapters under a
// title that is gone stand level with one the author wrote at the title's own level.
func nest(blocks []any) {
	var open []int // the levels, as the author wrote them, of the headings this one stands under
	for _, b := range blocks {
		level := levelOf(b)
		if level == 0 {
			continue
		}
		for len(open) > 0 && open[len(open)-1] >= level {
			open = open[:len(open)-1]
		}
		open = append(open, level)
		raise(b, level-len(open))
	}
}

// raise takes by off the level of a heading; a negative by lowers it, to level 6 at most.
func raise(b any, by int) {
	if l := levelOf(b); l > 0 {
		asList(asMap(b)["c"])[0] = min(max(l-by, 1), 6)
	}
}
