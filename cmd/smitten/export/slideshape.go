package export

import (
	"encoding/json"
	"strings"
)

// slideShape reshapes the blocks of a pptx for what Pandoc's slides can hold. A PowerPoint table holds
// no picture, so Pandoc prints the alt text in its place; a slide holds two columns, and Pandoc drops a
// third without a word; and pictures in one column land on top of each other.
type slideShape struct {
	out  []any
	head map[string]any // the last heading, repeated on a slide that carries on from it
	used bool           // the slide of head already holds something
	full bool           // the slide holds columns, so nothing else fits on it
}

// shapeSlides also reports whether the title still needs a slide: not when the first slide is headed by it.
func shapeSlides(blocks []any, title string) ([]any, bool) {
	showTitle := true
	for _, b := range blocks {
		if isBreak(b) {
			continue
		}
		showTitle = !isHeadingAny(b) || !sameText(plainText(b), title)
		break
	}
	var s slideShape
	s.add(blocks)
	return s.out, showTitle
}

func sameText(a, b string) bool { return squeeze(foldTitle(a)) == squeeze(foldTitle(b)) }

func (s *slideShape) add(blocks []any) {
	for i, b := range blocks {
		m := asMap(b)
		switch {
		case isHeadingAny(b):
			s.head, s.used, s.full = m, false, false
			s.out = append(s.out, b)
		case isBreak(b):
			// a heading starts a slide by itself; a rule before it would leave an empty one
			if i+1 < len(blocks) && !isHeadingAny(blocks[i+1]) && !isBreak(blocks[i+1]) && len(s.out) > 0 {
				s.out = append(s.out, map[string]any{"t": "HorizontalRule"})
				s.head, s.used, s.full = nil, false, false
			}
		case m["t"] == "Div" && holdsPictureGrid(b):
			if c := asList(m["c"]); len(c) == 2 {
				s.add(asList(c[1]))
			}
		case isPictureGrid(b):
			cols := gridColumns(asList(m["c"]))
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
		default:
			if s.full {
				s.again()
			}
			s.out, s.used = append(s.out, b), true
		}
	}
}

// again starts a slide with the heading of the one before it, without its id: an id is there once.
func (s *slideShape) again() {
	if c := asList(s.head["c"]); len(c) == 3 {
		s.out = append(s.out, map[string]any{"t": "Header", "c": []any{c[0], noAttr(), c[2]}})
	} else {
		s.out = append(s.out, map[string]any{"t": "HorizontalRule"})
	}
	s.used, s.full = false, false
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

func holdsPictureGrid(b any) bool {
	m := asMap(b)
	if m == nil || m["t"] != "Div" {
		return isPictureGrid(b)
	}
	if c := asList(m["c"]); len(c) == 2 {
		for _, in := range asList(c[1]) {
			if holdsPictureGrid(in) {
				return true
			}
		}
	}
	return false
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
	pics := images(blocks)
	if len(pics) == 0 {
		if len(blocks) == 0 {
			return nil
		}
		return [][]any{paras(blocks)}
	}
	rest := withoutImages(blocks)
	var caption []any
	plain := len(pics) == 1
	for _, b := range rest {
		m := asMap(b)
		if m["t"] != "Para" && m["t"] != "Plain" {
			plain = false
			break
		}
		if len(caption) > 0 {
			caption = append(caption, map[string]any{"t": "LineBreak"})
		}
		caption = append(caption, asList(m["c"])...)
	}
	var out [][]any
	if !plain {
		caption = nil
		if len(rest) > 0 {
			out = append(out, paras(rest))
		}
	}
	for _, p := range pics {
		c := asList(p["c"])
		if caption == nil {
			caption = []any{}
		}
		// Pandoc prints the text of an Image under it and writes its title as the alt text
		target := asList(c[2])
		pic := map[string]any{"t": "Image", "c": []any{c[0], caption, []any{target[0], squeeze(plainText(c[1]))}}}
		out = append(out, []any{map[string]any{"t": "Para", "c": []any{pic}}})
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

func dropImages(in []any) []any {
	out := []any{}
	for _, x := range in {
		if m := asMap(x); m == nil || m["t"] != "Image" {
			out = append(out, x)
		}
	}
	return out
}
