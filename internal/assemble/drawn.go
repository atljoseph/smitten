package assemble

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"smitten/internal/settings"
)

// WordsOnPicture is the class of the Div that an export's read holds for each box in which words are
// placed on a picture. Only a page can put one on the other, so export draws such a box with Typst
// and gives the other formats that drawing.
const WordsOnPicture = "words-on-picture"

// The marks at the start and end of such a box, each a paragraph of one private-use character. The
// number of the box follows the first one, and is the id of the Div.
const drawnStart, drawnEnd = "\uE0F8", "\uE0F9"

var (
	picCall   = regexp.MustCompile(`#pic\(`)
	placeNext = regexp.MustCompile(`^\s*#place\(`)
	boxBefore = regexp.MustCompile(`(?:^|[^\w.-])(box|block|rect)$`)
)

// wordBox is one box(...)[...] of the source: where its call starts, and its square brackets.
type wordBox struct{ start, open, end int }

// wordBoxes finds each box, block or rect in whose content a #pic(...) is followed by a #place(...)
// that holds content. One in a comment or a code sample is not a box.
func wordBoxes(src string) []wordBox {
	src = maskText(src)
	var out []wordBox
	for _, loc := range picCall.FindAllStringIndex(src, -1) {
		if n := len(out); n > 0 && loc[0] < out[n-1].end {
			continue
		}
		picEnd := closing(src, loc[1])
		if picEnd < 0 {
			continue
		}
		next := placeNext.FindStringIndex(src[picEnd:])
		if next == nil {
			continue
		}
		args := picEnd + next[1]
		stop := closing(src, args)
		if stop < 0 || !strings.Contains(src[args:min(stop+1, len(src))], "[") { // a shape alone is no words
			continue
		}
		open := opening(src[:loc[0]])
		if open < 0 || src[open] != '[' {
			continue
		}
		name := open
		if name > 0 && src[name-1] == ')' {
			if name = opening(src[:name-1]); name < 0 {
				continue
			}
		}
		call := boxBefore.FindStringSubmatchIndex(src[:name])
		end := closingSquare(src, open+1)
		if call == nil || end < 0 {
			continue
		}
		out = append(out, wordBox{call[2], open, end})
	}
	return out
}

// opening is the index of the last bracket of the text that is still open, -1 for none.
func opening(s string) int {
	depth := 0
	for i := len(s) - 1; i >= 0; i-- {
		switch s[i] {
		case ')', ']', '}':
			depth++
		case '(', '[', '{':
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

// closingSquare is the index of the ] that ends the content starting at i, -1 for none.
func closingSquare(src string, i int) int {
	depth := 0
	for ; i < len(src); i++ {
		switch src[i] {
		case '[':
			depth++
		case ']':
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

// markDrawn puts the marks in every wordBox, for the read of an export.
func markDrawn(src string) string {
	var b strings.Builder
	at := 0
	for i, w := range wordBoxes(src) {
		b.WriteString(src[at:w.open+1] + "\n\n" + drawnStart + strconv.Itoa(i+1) + "\n\n" + src[w.open+1:w.end] + "\n\n" + drawnEnd + "\n\n")
		at = w.end
	}
	return b.String() + src[at:]
}

// takeDrawn gathers the blocks between the marks into a Div of class WordsOnPicture.
func takeDrawn(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k := range t {
			t[k] = takeDrawn(t[k])
		}
	case []any:
		out, from, id := make([]any, 0, len(t)), -1, ""
		for _, x := range t {
			mark := markOf(x)
			switch {
			case strings.HasPrefix(mark, drawnStart):
				from, id = len(out), strings.TrimPrefix(mark, drawnStart)
			case mark == drawnEnd && from >= 0:
				inner := append([]any{}, out[from:]...)
				attr := []any{id, []any{WordsOnPicture}, []any{}}
				out, from = append(out[:from], map[string]any{"t": "Div", "c": []any{attr, inner}}), -1
			default:
				out = append(out, takeDrawn(x))
			}
		}
		return out
	}
	return v
}

// markOf is the text of a paragraph that holds one word and nothing else, as a mark does.
func markOf(v any) string {
	m, _ := v.(map[string]any)
	if m["t"] != "Para" && m["t"] != "Plain" {
		return ""
	}
	c, _ := m["c"].([]any)
	if len(c) != 1 {
		return ""
	}
	s, _ := c[0].(map[string]any)
	text, _ := s["c"].(string)
	return text
}

// drawnLib wraps a box: it stays where it is, and is kept with its width, the room it was set in, and
// the look and the side of the text around it. drawnPages then gives each one a page of its own size:
// the box is set in the same room, since its width may be a part of it, and moved to the edge of the
// page. They go at the end of the manuscript, where its own rules reach them, or after the theme when
// the theme puts the manuscript in a container, as a folded sheet does: no page can start in there.
const (
	drawnPath = "/_smitten/drawn.typ"
	drawnLib  = `#let smitten-drawn(n, body) = context {
  let look = (size: text.size, font: text.font, fill: text.fill, weight: text.weight, style: text.style)
  let lines = (leading: par.leading, spacing: par.spacing, justify: par.justify)
  let x = align.alignment.x
  let side = if x == center { "center" } else if x == right or x == end { "right" } else { "left" }
  layout(room => {
    let width = calc.min(measure(body, width: room.width).width, room.width)
    [#metadata((n: n, body: body, room: room.width, width: width, side: side, look: look, lines: lines)) <smitten-drawn>#body]
  })
}
`
	// DrawnPage labels the page number of each drawing and the side its box is on, for typst query.
	DrawnPage  = "<smitten-drawn-page>"
	drawnPages = `

#context for m in query(<smitten-drawn>).sorted(key: m => m.value.n) { // a booklet prints its pages out of order
  let v = m.value
  page(width: v.width, height: auto, margin: 0pt, columns: 1, header: none, footer: none, background: none, foreground: none, fill: none, { set text(..v.look); set par(..v.lines); context [#metadata((page: here().page(), side: v.side)) <smitten-drawn-page>]; move(dx: (v.width - v.room) * (left: 0%, center: 50%, right: 100%).at(v.side), block(width: v.room, align(eval(v.side), v.body))) })
}
#counter(page).update(1) // a card counts its pages and stops at two
`
)

// StageDrawn is Stage for the drawings alone: the last pages of the result are the boxes that hold
// words on a picture, by their number in text, the whole doc in one. outside puts them after the
// theme. It returns how many the source has.
func StageDrawn(dir string, res *settings.Resolved, text string, files []string, themeDir string, themeSettings any, outside bool) (int, error) {
	if err := Stage(dir, res, files, themeDir, themeSettings); err != nil {
		return 0, err
	}
	var boxes []string
	for _, w := range wordBoxes(text) {
		boxes = append(boxes, text[w.start:w.end+1])
	}
	n := 0
	for _, f := range files {
		rel, err := filepath.Rel(res.VersionDir, f)
		if err != nil {
			return 0, err
		}
		file := filepath.Join(dir, rel)
		src, err := ReadText(file)
		if err != nil {
			return 0, err
		}
		var b strings.Builder
		b.WriteString("#import \"" + drawnPath + "\": smitten-drawn\n")
		at := 0
		for _, w := range wordBoxes(src) {
			box := src[w.start : w.end+1]
			i := slices.Index(boxes, box)
			if i < 0 {
				return 0, fmt.Errorf("%s has a box that is not in the joined text", filepath.ToSlash(rel))
			}
			boxes[i] = "" // two boxes that say the same each have a number
			b.WriteString(src[at:w.start] + "smitten-drawn(" + strconv.Itoa(i+1) + ", " + box + ")")
			at = w.end + 1
			n++
		}
		b.WriteString(src[at:])
		if filepath.ToSlash(rel) == Manuscript && !outside {
			b.WriteString(drawnPages)
		}
		if err := writeFile(file, b.String()); err != nil {
			return 0, err
		}
	}
	if outside {
		main := "#[\n" + MainTyp(res.Settings.Text) + "]\n" + drawnPages
		if err := writeFile(filepath.Join(dir, "_main.typ"), main); err != nil {
			return 0, err
		}
	}
	return n, writeFile(filepath.Join(dir, filepath.FromSlash(drawnPath)), drawnLib)
}
