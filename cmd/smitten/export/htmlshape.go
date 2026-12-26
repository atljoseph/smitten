package export

import (
	"encoding/json"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"smitten/internal/assemble"
	"smitten/internal/settings"
)

// htmlShape is what the html export needs to know to turn the Pandoc JSON of a manuscript into
// one readable page: the book title, the page header and footer texts (nil for none), whether
// the cover has no bars, the contents the manuscript asks for, and whether page breaks are drawn
// as labeled dividers.
type htmlShape struct {
	title, version string
	header, footer []string // the left, (center,) right parts of the text, already {date}-filled; nil for none
	skipFirst      bool
	toc            *outline // the #outline the manuscript has, nil for none
	markBreaks     bool
	titleDropped   bool   // set by shapeHTML: the title heading is gone, so the contents depth counts from the sections
	tocTarget      string // set by shapeHTML: the id {toc} links to, empty for none
}

// tocID is the id of the Table of Contents nav the export writes; {toc} links to it.
const tocID = "TOC"

// contentsLabel is the label an author puts on the heading of a hand-made contents list; the
// smit-default theme's {toc} links to it when the document has no #outline.
const contentsLabel = "contents"

// shapeHTML edits the top-level blocks of the JSON and says whether Pandoc's title block should
// show the book title. The manuscript's own first level 1 heading is dropped when it is the book
// title, and the title shows once: in Pandoc's title block, unless the cover already prints it.
// Every heading without an id gets one, so every entry of the contents is a link; page breaks
// that touch collapse to one; and, when the manuscript sets a header or footer, each level 2
// section becomes a part with the bars.
func shapeHTML(blocks []any, o htmlShape) ([]any, bool) {
	if len(blocks) > 0 && isHeading(blocks[0], 1) && strings.TrimSpace(foldTitle(plainText(headingInlines(blocks[0])))) == strings.TrimSpace(foldTitle(o.title)) {
		blocks = blocks[1:]
		o.titleDropped = true
	}
	blocks = hoistLabels(blocks)
	labeled := false
	for _, b := range blocks {
		if isHeading(b, 2) && headingID(b) == contentsLabel {
			labeled = true
			break
		}
	}
	switch {
	case o.toc != nil:
		o.tocTarget = tocID
	case labeled:
		o.tocTarget = contentsLabel
	}
	giveIDs(blocks)
	showTitle := !coverShowsTitle(blocks, o.title)
	blocks = collapseBreaks(blocks)
	blocks = o.withTOC(blocks)
	blocks = markBreakBlocks(blocks, o.markBreaks)
	if o.header == nil && o.footer == nil {
		return blocks, showTitle
	}
	var out []any
	start := 0
	var h2s []map[string]any
	for _, b := range blocks {
		if isHeading(b, 2) {
			h2s = append(h2s, b.(map[string]any))
		}
	}
	flush := func(end int, h2 map[string]any, idx int) {
		if end <= start {
			return
		}
		part := blocks[start:end]
		if h2 == nil && o.skipFirst {
			out = append(out, part...)
			return
		}
		inner := []any{}
		if bars := o.bars(navAt(h2s, idx)); bars != "" {
			inner = append(inner, map[string]any{"t": "RawBlock", "c": []any{"html", bars}})
		}
		inner = append(inner, part...)
		out = append(out, map[string]any{"t": "Div", "c": []any{[]any{"", []any{"part"}, []any{}}, inner}})
	}
	var cur map[string]any
	idx := -1
	for i, b := range blocks {
		if isHeading(b, 2) {
			flush(i, cur, idx)
			start, cur = i, b.(map[string]any)
			idx++
		}
	}
	flush(len(blocks), cur, idx)
	return out, showTitle
}

// foldTitle folds the typographic punctuation of Pandoc's smart typography back to the plain
// characters an author types, so a heading compares equal to the book title whatever quotes the
// title holds; the settings keep the plain forms.
func foldTitle(s string) string {
	return strings.NewReplacer(
		"\u2018", "'", "\u2019", "'",
		"\u201c", "\"", "\u201d", "\"",
		"\u2013", "-", "\u2014", "-",
	).Replace(s)
}

// coverShowsTitle reports whether the cover, the blocks before the first level 2 heading, already
// prints the book title as text, alone or in consecutive pieces.
func coverShowsTitle(blocks []any, title string) bool {
	title = strings.Join(strings.Fields(foldTitle(title)), " ")
	var cover []string
	for _, b := range blocks {
		if isHeading(b, 2) {
			break
		}
		cover = append(cover, foldTitle(plainText(b)))
	}
	// the cover may set the title in pieces, one text block after another
	return title != "" && strings.Contains(strings.Join(strings.Fields(strings.Join(cover, " ")), " "), title)
}

// secLink is a level 2 heading as the bars name it: its title and the id its link points at.
type secLink struct{ title, id string }

// nav is where one part sits among the level 2 headings: its own heading and the two next to it,
// each empty where there is none. The part before the first heading has no heading of its own and
// its next is the first.
type nav struct{ cur, prev, next secLink }

// navAt is the nav of the part holding the heading h2s[idx], or the cover when idx is -1.
func navAt(h2s []map[string]any, idx int) nav {
	link := func(i int) secLink {
		if i < 0 || i >= len(h2s) {
			return secLink{}
		}
		return secLink{plainText(headingInlines(h2s[i])), headingID(h2s[i])}
	}
	return nav{cur: link(idx), prev: link(idx - 1), next: link(idx + 1)}
}

// bars is the html of the header and footer bars of one section, or "" when neither has text.
// They sit in one box that takes no room in the page (see style.css), so no bar shows between sections.
func (o htmlShape) bars(n nav) string {
	h, f := o.bar("header", o.header, n), o.bar("footer", o.footer, n)
	if h == "" && f == "" {
		return ""
	}
	return `<div class="bars">` + h + f + `</div>`
}

// placeholder matches every name of settings.Placeholders in braces.
var placeholder = func() *regexp.Regexp {
	var names []string
	for _, p := range settings.Placeholders {
		names = append(names, p.Name)
	}
	return regexp.MustCompile(`\{(` + strings.Join(names, "|") + `)\}`)
}()

// pdfOnly reports whether a piece of text holds a placeholder the html leaves out.
func pdfOnly(piece string) bool {
	for _, p := range settings.Placeholders {
		if p.PDF && strings.Contains(piece, "{"+p.Name+"}") {
			return true
		}
	}
	return false
}

// bar is one header or footer bar as html, or "" when nothing is left of its text.
// {page} and {pages} mean nothing in html, so the " · "-separated piece that holds one is
// dropped, and so is a piece that is empty once filled (a {prev} on the first section).
func (o htmlShape) bar(kind string, parts []string, n nav) string {
	if parts == nil {
		return ""
	}
	var cells []string
	filled := false
	for _, p := range parts {
		var kept []string
		for _, piece := range strings.Split(p, " · ") {
			if pdfOnly(piece) {
				continue
			}
			if s := o.fill(piece, n); strings.TrimSpace(s) != "" {
				kept = append(kept, s)
			}
		}
		cell := strings.Join(kept, " · ")
		filled = filled || cell != ""
		cells = append(cells, "<span>"+cell+"</span>")
	}
	if !filled {
		return ""
	}
	return `<div class="bar bar-` + kind + `">` + strings.Join(cells, "") + `</div>`
}

// fill swaps the placeholders of one piece of text for html; the literal text is escaped.
func (o htmlShape) fill(t string, n nav) string {
	var b strings.Builder
	pos := 0
	for _, m := range placeholder.FindAllStringSubmatchIndex(t, -1) {
		b.WriteString(html.EscapeString(t[pos:m[0]]))
		switch t[m[2]:m[3]] {
		case "title":
			b.WriteString(html.EscapeString(o.title))
		case "version":
			b.WriteString(html.EscapeString(o.version))
		case "section":
			b.WriteString(n.cur.plain())
		case "top":
			b.WriteString(n.cur.link("Top"))
		case "prev":
			b.WriteString(n.prev.link("Previous"))
		case "next":
			b.WriteString(n.next.link("Next"))
		case "toc":
			if o.tocTarget != "" {
				b.WriteString(`<a href="#` + o.tocTarget + `">Table of Contents</a>`)
			}
		}
		pos = m[1]
	}
	b.WriteString(html.EscapeString(t[pos:]))
	return b.String()
}

// plain is the heading text with no link, or "" for no heading.
func (s secLink) plain() string {
	if s.id == "" {
		return ""
	}
	return html.EscapeString(s.title)
}

// link is an anchor to the heading with the given text, or "" for no heading.
func (s secLink) link(text string) string {
	if s.id == "" {
		return ""
	}
	return `<a href="#` + html.EscapeString(s.id) + `">` + html.EscapeString(text) + `</a>`
}

func asMap(v any) map[string]any { m, _ := v.(map[string]any); return m }

func isHeading(b any, level int) bool {
	m := asMap(b)
	if m == nil || m["t"] != "Header" {
		return false
	}
	c, _ := m["c"].([]any)
	if len(c) != 3 {
		return false
	}
	switch n := c[0].(type) {
	case json.Number:
		v, _ := n.Int64()
		return int(v) == level
	case int:
		return n == level
	}
	return false
}

// headingParts gives the attr and inlines of a Header block.
func headingParts(b any) (attr, inlines []any) {
	c, _ := asMap(b)["c"].([]any)
	if len(c) != 3 {
		return nil, nil
	}
	attr, _ = c[1].([]any)
	inlines, _ = c[2].([]any)
	return attr, inlines
}

func headingInlines(b any) []any { _, in := headingParts(b); return in }

func headingID(b any) string {
	attr, _ := headingParts(b)
	if len(attr) == 0 {
		return ""
	}
	s, _ := attr[0].(string)
	return s
}

// plainText is the text of Pandoc inlines, nested emphasis, links and spans included.
func plainText(v any) string {
	var b strings.Builder
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case []any:
			for _, x := range t {
				walk(x)
			}
		case map[string]any:
			switch t["t"] {
			case "Str":
				s, _ := t["c"].(string)
				b.WriteString(s)
			case "Space", "SoftBreak", "LineBreak":
				b.WriteByte(' ')
			case "Code":
				if c, _ := t["c"].([]any); len(c) == 2 {
					s, _ := c[1].(string)
					b.WriteString(s)
				}
			case "Link", "Span", "Image":
				if c, _ := t["c"].([]any); len(c) >= 2 {
					walk(c[1])
				}
			default:
				walk(t["c"])
			}
		}
	}
	walk(v)
	return b.String()
}

// giveIDs sets an id on every heading that has none, from its text, unique among every id the
// document already uses. Pandoc links a contents entry only when its heading has an id.
func giveIDs(blocks []any) {
	used := map[string]bool{tocID: true, "toc-title": true, "title-block-header": true, "doc": true}
	var headers []any
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case []any:
			for _, x := range t {
				walk(x)
			}
		case map[string]any:
			switch t["t"] {
			case "Header":
				if headingID(t) == "" {
					headers = append(headers, t)
				}
			case "Div", "Span", "Code", "CodeBlock", "Link", "Image":
				if c, _ := t["c"].([]any); len(c) > 0 {
					if attr, _ := c[0].([]any); len(attr) == 3 {
						if id, _ := attr[0].(string); id != "" {
							used[id] = true
						}
					}
				}
			}
			if t["t"] == "Header" {
				if id := headingID(t); id != "" {
					used[id] = true
				}
			}
			walk(t["c"])
		}
	}
	walk(blocks)
	for _, h := range headers {
		base := slug(plainText(headingInlines(h)))
		id := base
		for n := 2; used[id]; n++ {
			id = base + "-" + strconv.Itoa(n)
		}
		used[id] = true
		attr, _ := headingParts(h)
		attr[0] = id
	}
}

// slug is the text as a lower-case id: letters and digits, one - between runs of anything else.
func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	if b.Len() == 0 {
		return "section"
	}
	return b.String()
}

// isBreak reports whether a block is the Div the Typst reader makes of #pagebreak().
func isBreak(b any) bool {
	m := asMap(b)
	if m == nil || m["t"] != "Div" {
		return false
	}
	c, _ := m["c"].([]any)
	if len(c) != 2 {
		return false
	}
	attr, _ := c[0].([]any)
	if len(attr) != 3 {
		return false
	}
	classes, _ := attr[1].([]any)
	return len(classes) == 1 && classes[0] == "page-break"
}

// collapseBreaks keeps one of any run of page breaks.
func collapseBreaks(blocks []any) []any {
	out := make([]any, 0, len(blocks))
	for i, b := range blocks {
		if i > 0 && isBreak(b) && isBreak(blocks[i-1]) {
			continue
		}
		out = append(out, b)
	}
	return out
}

// markBreakBlocks draws each page break as a labeled divider when asked: a Div of class
// page-break-mark that holds the rule and the words "Page break". Otherwise the break stays the quiet rule.
func markBreakBlocks(blocks []any, mark bool) []any {
	if !mark {
		return blocks
	}
	for i, b := range blocks {
		if isBreak(b) {
			blocks[i] = map[string]any{"t": "Div", "c": []any{[]any{"", []any{"page-break-mark"}, []any{}}, []any{
				map[string]any{"t": "HorizontalRule"},
				map[string]any{"t": "Para", "c": []any{map[string]any{"t": "Str", "c": "Page"}, map[string]any{"t": "Space"}, map[string]any{"t": "Str", "c": "break"}}},
			}}}
		}
	}
	return blocks
}

// isOutlineMark reports whether a block is the paragraph that stands for the author's #outline(...) call.
func isOutlineMark(b any) bool {
	m := asMap(b)
	return m != nil && (m["t"] == "Para" || m["t"] == "Plain") && plainText(m["c"]) == assemble.OutlineMark
}

// dropOutlineMark removes every paragraph that stands for an #outline(...) call, in Divs too.
func dropOutlineMark(blocks []any) []any {
	out := make([]any, 0, len(blocks))
	for _, b := range blocks {
		if isOutlineMark(b) {
			continue
		}
		if m := asMap(b); m != nil && m["t"] == "Div" {
			if c, _ := m["c"].([]any); len(c) == 2 {
				inner, _ := c[1].([]any)
				c[1] = dropOutlineMark(inner)
			}
		}
		out = append(out, b)
	}
	return out
}

// withTOC puts the contents list where the author wrote #outline(...), which the read left as a
// paragraph of assemble.OutlineMark; with no such paragraph, where the first section starts, after
// the cover. It is a nav whose every entry links to its heading (giveIDs gave each one an id). The book title is no entry, being
// dropped above, and a heading deeper than the outline's depth, or one with outlined: false, is left out.
func (o htmlShape) withTOC(blocks []any) []any {
	if o.toc == nil {
		return blocks
	}
	var b strings.Builder
	var stack []int
	drop := 0
	if o.titleDropped {
		drop = 1
	}
	at, marked := len(blocks), -1
	for i, blk := range blocks {
		if marked < 0 && isOutlineMark(blk) {
			marked = i
		}
	}
	for i, blk := range blocks {
		level := 0
		for l := 1; l <= 6 && level == 0; l++ {
			if isHeading(blk, l) {
				level = l
			}
		}
		if level == 0 {
			continue
		}
		if level == 2 && at == len(blocks) {
			at = i
		}
		if level > o.toc.depth+drop || unlisted(blk) {
			continue
		}
		for len(stack) > 0 && stack[len(stack)-1] > level {
			b.WriteString("</li></ul>")
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 && stack[len(stack)-1] == level {
			b.WriteString("</li>")
		} else {
			b.WriteString("<ul>")
			stack = append(stack, level)
		}
		b.WriteString("\n<li><a href=\"#" + html.EscapeString(headingID(blk)) + "\">" + html.EscapeString(plainText(headingInlines(blk))) + `</a>`)
	}
	if len(stack) == 0 {
		return blocks
	}
	for range stack {
		b.WriteString("</li></ul>")
	}
	nav := `<nav id="` + tocID + `" role="doc-toc">`
	if o.toc.title != "" {
		nav += `<h2 id="toc-title">` + html.EscapeString(o.toc.title) + `</h2>`
	}
	nav += "\n" + b.String() + "</nav>"
	rest := blocks[at:]
	if marked >= 0 {
		at, rest = marked, blocks[marked+1:]
	}
	out := append([]any{}, blocks[:at]...)
	out = append(out, map[string]any{"t": "RawBlock", "c": []any{"html", nav}})
	return append(out, rest...)
}

// hoistLabels gives a heading the label written on its own line. When a label follows the heading
// text on the same line, Pandoc's Typst reader leaves the heading without an id and puts the label,
// as an empty Span, at the start of the paragraph after it; the label is moved back onto the heading.
func hoistLabels(blocks []any) []any {
	var gone map[int]bool
	for i := 0; i+1 < len(blocks); i++ {
		if !isHeadingAny(blocks[i]) || headingID(blocks[i]) != "" {
			continue
		}
		next := asMap(blocks[i+1])
		if next == nil || (next["t"] != "Para" && next["t"] != "Plain") {
			continue
		}
		inl, _ := next["c"].([]any)
		if len(inl) == 0 {
			continue
		}
		span := asMap(inl[0])
		if span == nil || span["t"] != "Span" {
			continue
		}
		c, _ := span["c"].([]any)
		if len(c) != 2 {
			continue
		}
		attr, _ := c[0].([]any)
		if content, _ := c[1].([]any); len(attr) != 3 || len(content) != 0 {
			continue
		}
		id, _ := attr[0].(string)
		if classes, _ := attr[1].([]any); id == "" || len(classes) != 0 {
			continue
		}
		hattr, _ := headingParts(blocks[i])
		hattr[0] = id
		rest := inl[1:]
		if len(rest) > 0 {
			if t := asMap(rest[0]); t != nil && (t["t"] == "SoftBreak" || t["t"] == "Space") {
				rest = rest[1:]
			}
		}
		if len(rest) == 0 {
			if gone == nil {
				gone = map[int]bool{}
			}
			gone[i+1] = true
		} else {
			next["c"] = rest
		}
	}
	if gone == nil {
		return blocks
	}
	out := make([]any, 0, len(blocks))
	for i, b := range blocks {
		if !gone[i] {
			out = append(out, b)
		}
	}
	return out
}

// unlisted reports whether the author keeps the heading out of the contents, with outlined: false.
func unlisted(b any) bool {
	attr, _ := headingParts(b)
	if len(attr) != 3 {
		return false
	}
	classes, _ := attr[1].([]any)
	return slices.Contains(classes, any("unlisted"))
}

func isHeadingAny(b any) bool { m := asMap(b); return m != nil && m["t"] == "Header" }
