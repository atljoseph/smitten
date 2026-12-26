package export

import (
	"encoding/json"
	"strings"
)

// slideShape reshapes the blocks of a pptx for what Pandoc's slides can hold. A PowerPoint table holds
// no picture, so Pandoc prints the alt text in its place; a slide holds two columns, and Pandoc drops a
// third without a word; and pictures in one column land on top of each other. Pandoc also keeps a picture
// only where it is a paragraph by itself: in a box, in a list or beside words, its alt text is all that is left.
type slideShape struct {
	out   []any
	head  map[string]any // the last heading, repeated on a slide that carries on from it
	used  bool           // the slide of head already holds something
	full  bool           // the slide holds columns or a picture, so nothing else fits on it
	facts bool           // the slide holds a table, so no picture fits on it

	links map[string]string // the manuscript's links by name: a QR code's label may be the name
}

// shapeSlides also reports whether the title still needs a slide: not when the first slide is headed by it.
func shapeSlides(blocks []any, title string, links map[string]string) ([]any, bool) {
	showTitle := true
	for _, b := range blocks {
		if isBreak(b) {
			continue
		}
		showTitle = !isHeadingAny(b) || !sameText(plainText(b), title)
		break
	}
	s := slideShape{links: links}
	s.add(blocks)
	return s.out, showTitle
}

func sameText(a, b string) bool { return squeeze(foldTitle(a)) == squeeze(foldTitle(b)) }

func (s *slideShape) add(blocks []any) {
	for i := 0; i < len(blocks); i++ {
		b := blocks[i]
		m := asMap(b)
		switch {
		case isHeadingAny(b):
			s.head, s.used, s.full, s.facts = m, false, false, false
			s.out = append(s.out, b)
		case isBreak(b):
			// a heading starts a slide by itself; a rule before it would leave an empty one
			if i+1 < len(blocks) && !isHeadingAny(blocks[i+1]) && !isBreak(blocks[i+1]) && len(s.out) > 0 {
				s.out = append(s.out, map[string]any{"t": "HorizontalRule"})
				s.head, s.used, s.full, s.facts = nil, false, false, false
			}
		case isEmptyPara(b): // it would be a slide with nothing on it after a picture
		case m["t"] == "Div" && holds([]any{b}, "Image"):
			if c := asList(m["c"]); len(c) == 2 {
				s.add(asList(c[1]))
			}
		case isPictureGrid(b):
			s.columns(gridColumns(asList(m["c"])))
		case m["t"] != "Table" && holds([]any{b}, "Image"):
			text, pics, caption := takePictures(b)
			if len(pics) == 1 && i+1 < len(blocks) && s.isLabel(blocks[i+1], pics[0]) {
				i++
				caption = asList(asMap(blocks[i])["c"])
			}
			for _, t := range text {
				s.block(t)
			}
			var cols [][]any
			for _, p := range pics {
				cols = append(cols, []any{p.para(caption)})
			}
			if len(cols) == 1 && !s.full && !s.facts { // beside the text of its slide
				s.out = append(s.out, cols[0]...)
				s.used, s.full = true, true
			} else {
				s.columns(cols)
			}
		default:
			s.block(b)
		}
	}
}

func (s *slideShape) block(b any) {
	if s.full {
		s.again()
	}
	s.out, s.used = append(s.out, b), true
	s.facts = s.facts || holds([]any{b}, "Table")
}

// columns puts cols on slides of their own, two on each.
func (s *slideShape) columns(cols [][]any) {
	for len(cols) > 0 {
		n := min(2, len(cols))
		if s.used {
			s.again()
		}
		if n == 1 {
			s.out = append(s.out, cols[0]...)
		} else {
			s.out = append(s.out, div("columns", div("column", cols[0]...), div("column", cols[1]...)))
		}
		s.used, s.full = true, true
		cols = cols[n:]
	}
}

// isLabel reports whether b is the text under the QR code p: its link, or the name of it.
func (s *slideShape) isLabel(b any, p slidePicture) bool {
	m, c := asMap(b), asList(p.image["c"])
	src, _ := asList(c[2])[0].(string)
	if m == nil || m["t"] != "Para" || !strings.HasPrefix(src, "/_smitten/qr/") {
		return false
	}
	label, link := squeeze(plainText(b)), squeeze(plainText(c[1]))
	return label != "" && (label == link || s.links[label] == link)
}

// again starts a slide with the heading of the one before it, without its id: an id is there once.
func (s *slideShape) again() {
	if c := asList(s.head["c"]); len(c) == 3 {
		s.out = append(s.out, map[string]any{"t": "Header", "c": []any{c[0], noAttr(), c[2]}})
	} else {
		s.out = append(s.out, map[string]any{"t": "HorizontalRule"})
	}
	s.used, s.full, s.facts = false, false, false
}

func div(class string, blocks ...any) any {
	return map[string]any{"t": "Div", "c": []any{[]any{"", []any{class}, []any{}}, blocks}}
}

// isPictureGrid reports whether b is a table that holds a picture and has no header row. One with a
// header row is a table of facts: it stays a table, with the alt text in place of the picture.
func isPictureGrid(b any) bool {
	m := asMap(b)
	if m == nil || m["t"] != "Table" {
		return false
	}
	c := asList(m["c"])
	return len(c) == 6 && len(tableRows(c[3], 1)) == 0 && holds(c, "Image")
}

// slidePicture is an Image and the Link it stands in, if any.
type slidePicture struct{ image, link map[string]any }

// para is the picture as Pandoc keeps it. Pandoc prints the text of an Image under it and writes its
// title as the alt text.
func (p slidePicture) para(caption []any) any {
	c := asList(p.image["c"])
	if caption == nil {
		caption = []any{}
	}
	in := map[string]any{"t": "Image", "c": []any{c[0], caption, []any{asList(c[2])[0], squeeze(plainText(c[1]))}}}
	if p.link != nil {
		l := asList(p.link["c"])
		in = map[string]any{"t": "Link", "c": []any{l[0], []any{in}, l[2]}}
	}
	return map[string]any{"t": "Para", "c": []any{in}}
}

// slidePictures are the pictures in v, in order.
func slidePictures(v any, link map[string]any) (out []slidePicture) {
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			out = append(out, slidePictures(x, link)...)
		}
	case map[string]any:
		if v["t"] == "Image" {
			for _, im := range images(v) {
				out = append(out, slidePicture{im, link})
			}
			return out
		}
		if v["t"] == "Link" && len(asList(v["c"])) == 3 {
			link = v
		}
		return slidePictures(v["c"], link)
	}
	return out
}

// takePictures parts a block into its text, its pictures and the caption of the one picture of a figure.
// A list or a quote keeps the alt text where the picture was.
func takePictures(b any) (text []any, pics []slidePicture, caption []any) {
	m := asMap(b)
	c := asList(m["c"])
	pics = slidePictures(b, nil)
	switch m["t"] {
	case "Para", "Plain":
		text = paras(withoutImages([]any{b}))
	case "Figure":
		text = paras(withoutImages([]any{b}))
		if len(pics) == 1 && len(c) == 3 && len(withoutImages(asList(c[2]))) == 0 {
			if words, ok := oneCaption(text); ok {
				return nil, pics, words
			}
		}
	default:
		text = []any{b}
	}
	return text, pics, nil
}

// oneCaption is the text of the blocks as one, a line each; ok is false when one is more than a paragraph.
func oneCaption(blocks []any) (caption []any, ok bool) {
	for _, b := range blocks {
		m := asMap(b)
		if m["t"] != "Para" && m["t"] != "Plain" {
			return nil, false
		}
		if len(caption) > 0 {
			caption = append(caption, map[string]any{"t": "LineBreak"})
		}
		caption = append(caption, asList(m["c"])...)
	}
	return caption, true
}

// isEmptyPara reports whether b is a paragraph of spaces and the empty mark #pic leaves.
func isEmptyPara(b any) bool {
	m := asMap(b)
	if m == nil || m["t"] != "Para" && m["t"] != "Plain" {
		return false
	}
	for _, x := range asList(m["c"]) {
		if !isSpace(x) && !isPicMark(x) {
			return false
		}
	}
	return true
}

// isPicMark reports whether x is the empty span the lib's pic() puts after a picture.
func isPicMark(x any) bool {
	m := asMap(x)
	c := asList(m["c"])
	return m["t"] == "Span" && len(c) == 2 && len(asList(c[0])) == 3 && asList(c[0])[0] == "smitten-pic" && len(asList(c[1])) == 0
}

// gridColumns are the slide columns of a grid, each with one picture at most. They follow the columns of
// the grid, so a label under a picture stays with it; a grid with pictures one above the other goes row
// by row.
func gridColumns(c []any) [][]any {
	var rows []any
	for _, body := range asList(c[4]) {
		rows = append(append(rows, tableRows(body, 2)...), tableRows(body, 3)...)
	}
	rows = append(rows, tableRows(c[5], 1)...)
	var byRow, byCol [][]any
	below := map[int]int{} // for each column, the rows a tall cell above still fills
	for _, row := range rows {
		at := 0
		for _, cell := range tableRows(row, 1) {
			l := asList(cell)
			if len(l) != 5 {
				continue
			}
			for below[at] > 0 {
				below[at]--
				at++
			}
			for len(byCol) <= at {
				byCol = append(byCol, nil)
			}
			blocks := asList(l[4])
			byRow = append(byRow, blocks)
			byCol[at] = append(byCol[at], blocks...)
			for range max(1, whole(l[3])) {
				below[at] = max(1, whole(l[2])) - 1
				at++
			}
		}
		for ; below[at] > 0; at++ {
			below[at]--
		}
	}
	groups := byCol
	for _, col := range byCol {
		if len(images(col)) > 1 {
			groups = byRow
			break
		}
	}
	var out [][]any
	for _, g := range groups {
		out = append(out, slideColumns(g)...)
	}
	return out
}

func whole(v any) int {
	n, _ := v.(json.Number)
	i, _ := n.Int64()
	return int(i)
}

// slideColumns are the blocks of one cell or column as slide columns: a picture with the text beside it
// as its caption, or, where that text is more than paragraphs, the text and then the picture.
func slideColumns(blocks []any) [][]any {
	pics := slidePictures(blocks, nil)
	if len(pics) == 0 {
		if len(blocks) == 0 {
			return nil
		}
		return [][]any{paras(blocks)}
	}
	rest := withoutImages(blocks)
	caption, ok := oneCaption(rest)
	var out [][]any
	if !ok || len(pics) > 1 {
		caption = nil
		if len(rest) > 0 {
			out = append(out, paras(rest))
		}
	}
	for _, p := range pics {
		out = append(out, []any{p.para(caption)})
	}
	return out
}

func paras(blocks []any) []any {
	for _, b := range blocks {
		if m := asMap(b); m != nil && m["t"] == "Plain" {
			m["t"] = "Para"
		}
	}
	return blocks
}

// images are the well-formed Image nodes in v, in order.
func images(v any) []map[string]any {
	var out []map[string]any
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			out = append(out, images(x)...)
		}
	case map[string]any:
		if c := asList(v["c"]); v["t"] == "Image" && len(c) == 3 && len(asList(c[2])) == 2 {
			return []map[string]any{v}
		}
		out = images(v["c"])
	}
	return out
}

// withoutImages is blocks with the pictures taken out: a figure leaves its caption and a paragraph with
// nothing else in it goes.
func withoutImages(blocks []any) []any {
	var out []any
	for _, b := range blocks {
		m := asMap(b)
		c := asList(m["c"])
		switch {
		case !holds([]any{b}, "Image"):
			out = append(out, b)
		case m["t"] == "Para" || m["t"] == "Plain":
			in := dropImages(c)
			if strings.TrimSpace(plainText(in)) != "" {
				out = append(out, map[string]any{"t": m["t"], "c": in})
			}
		case m["t"] == "Div" && len(c) == 2:
			out = append(out, withoutImages(asList(c[1]))...)
		case m["t"] == "Figure" && len(c) == 3:
			out = append(out, withoutImages(asList(c[2]))...)
			if cp := asList(c[1]); len(cp) == 2 {
				out = append(out, asList(cp[1])...)
			}
		default:
			out = append(out, b)
		}
	}
	return out
}

// dropImages is in with no pictures, and one space where one was. What held nothing else goes too.
func dropImages(in []any) []any {
	out := []any{}
	for _, x := range in {
		m := asMap(x)
		switch {
		case m["t"] == "Image" || isPicMark(x):
			continue
		case isSpace(x) && (len(out) == 0 || isSpace(out[len(out)-1])):
			continue
		case m["t"] != "Note" && holds([]any{x}, "Image"):
			c := asList(m["c"])
			if t := m["t"]; t == "Link" || t == "Span" || t == "Quoted" {
				c = append([]any{}, c...)
				c[1] = dropImages(asList(c[1]))
			} else {
				c = dropImages(c)
			}
			if x = map[string]any{"t": m["t"], "c": c}; strings.TrimSpace(plainText([]any{x})) == "" {
				continue
			}
		}
		out = append(out, x)
	}
	for len(out) > 0 && isSpace(out[len(out)-1]) {
		out = out[:len(out)-1]
	}
	return out
}
