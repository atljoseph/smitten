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

// WordsOnPicture is the class of the Div that an export's read holds for each box or page in which words
// are placed on a picture. Only a page can put one on the other, so export draws such a box with Typst
// and gives the other formats that drawing.
const WordsOnPicture = "words-on-picture"

// The marks at the start and end of such a box, each a paragraph of one private-use character. The
// number of the box follows the first one, and is the id of the Div.
const drawnStart, drawnEnd = "\uE0F8", "\uE0F9"

var (
	picCall   = regexp.MustCompile(`#pic\(`)
	placeNext = regexp.MustCompile(`^\s*#place\(`)
	boxBefore = regexp.MustCompile(`(?:^|[^\w.-])(box|block|rect)$`)
	pageCall  = regexp.MustCompile(`#page[(\[]`)
	picInside = regexp.MustCompile(`[^\w.-]pic\(`)
	letName   = regexp.MustCompile(`\blet\s+([\p{L}_][\p{L}\p{N}_-]*)`)
	codeCall  = regexp.MustCompile(`#(?:(?:let|for|while|if|show|context)\b|\{)`)
	showAll   = regexp.MustCompile(`^show\s*:`)
)

// wordBox is one box(...)[...] or page(...)[...] of the source: where its call starts, and its square
// brackets.
type wordBox struct {
	start, open, end int
	page             bool
}

// wordBoxes finds each box, block or rect in whose content a #pic(...) is followed by a #place(...)
// that holds content, and each wordPages page, in the order of the source. A box on such a page is a
// part of it. One in a comment or a code sample is not a box.
func wordBoxes(src string) []wordBox {
	src = maskText(src)
	out := wordPages(src)
	for _, loc := range picCall.FindAllStringIndex(src, -1) {
		if slices.ContainsFunc(out, func(w wordBox) bool { return w.start < loc[0] && loc[0] < w.end }) {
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
		out = append(out, wordBox{start: call[2], open: open, end: end})
	}
	slices.SortFunc(out, func(a, b wordBox) int { return a.start - b.start })
	return out
}

// wordPages finds each #page(...)[...] of masked text that is a picture with words placed on it and
// holds nothing else. A page with text of its own around a picture is not one: its text stays text. Nor
// is one inside code, such as a #let or a #for: the doc may show it many times, or never.
func wordPages(src string) []wordBox {
	var out []wordBox
	var code [][2]int
	for _, loc := range codeCall.FindAllStringIndex(src, -1) {
		code = append(code, [2]int{loc[0], lineEnd(src, loc[0], len(src))})
	}
	for _, loc := range pageCall.FindAllStringIndex(src, -1) {
		if slices.ContainsFunc(code, func(c [2]int) bool { return c[0] < loc[0] && loc[0] < c[1] }) {
			continue
		}
		open := loc[1] - 1
		if src[open] == '(' {
			open = closing(src, loc[1])
		}
		if open < 0 || open >= len(src) || src[open] != '[' {
			continue
		}
		end := closingSquare(src, open+1)
		l := layers{src: src, let: len(src)}
		if end >= 0 && l.read(open+1, end, false) && l.words {
			out = append(out, wordBox{start: loc[0] + 1, open: open, end: end, page: true})
		}
	}
	return out
}

// layers is what a part of masked text lays on a page: a picture, and then words on it.
type layers struct {
	src        string
	let        int // only a #let before this index is looked up
	pic, words bool
}

// read takes in src[at:end], in code or in markup. It is false when that holds anything but rules,
// pictures, #place(...) and calls of the source's own functions that only place, as a speech bubble does.
func (l *layers) read(at, end int, code bool) bool {
	for {
		for at < end && strings.IndexByte(" \t\r\n;", l.src[at]) >= 0 {
			at++
		}
		if at >= end {
			return true
		}
		if !code {
			if l.src[at] != '#' {
				return false
			}
			at++
		}
		name := typstName.FindString(l.src[at:end])
		if name == "set" || name == "let" || name == "show" {
			if showAll.MatchString(l.src[at:end]) { // it takes in the rest of the page, the end mark too
				return false
			}
			at = lineEnd(l.src, at, end)
			continue
		}
		stop := callEnd(l.src, at+len(name))
		if name == "" || stop < 0 || stop > end {
			return false
		}
		holds := strings.Contains(l.src[at:stop], "[")
		switch {
		case name == "pic":
			l.pic = true
		case name == "place":
			if !l.pic && l.onlyPic(at, stop) {
				l.pic = true
			} else if l.pic && holds { // a shape alone is no words
				l.words = true
			}
		default:
			let, from, to, inCode := function(l.src[:min(at, l.let)], name)
			if let < 0 {
				return false
			}
			was := l.let
			l.let = let // so one that calls itself comes to an end
			ok := l.read(from, to, inCode)
			l.let = was
			if !ok {
				return false
			}
			l.words = l.words || l.pic && holds
		}
		at = stop
	}
}

// onlyPic reports whether the #place(...) at src[at:stop] holds a picture and no words.
func (l *layers) onlyPic(at, stop int) bool {
	open := strings.IndexByte(l.src[at:stop], '[')
	if open < 0 {
		return picInside.MatchString(l.src[at:stop])
	}
	in := layers{src: l.src, let: l.let}
	open += at + 1
	return in.read(open, closingSquare(l.src, open), false) && in.pic && !in.words
}

// function finds the last #let of the name in src: where the name is, its body, and whether that is code.
// let is -1 for none. A part of a doc cannot use a #let of another, so each file alone gives the same one.
func function(src, name string) (let, from, to int, code bool) {
	let = -1
	for _, m := range letName.FindAllStringSubmatchIndex(src, -1) {
		if src[m[2]:m[3]] == name {
			let, from = m[2], m[3]
		}
	}
	if let < 0 {
		return -1, 0, 0, false
	}
	if strings.HasPrefix(src[from:], "(") {
		if from = closing(src, from+1); from < 0 {
			return -1, 0, 0, false
		}
	}
	rest, ok := strings.CutPrefix(strings.TrimLeft(src[from:], " \t"), "=")
	if rest = strings.TrimLeft(rest, " \t\r\n"); !ok || rest == "" {
		return -1, 0, 0, false
	}
	from = len(src) - len(rest)
	to = from + len(strings.TrimRight(src[from:lineEnd(src, from, len(src))], " \t\r"))
	if c := src[from]; c == '{' || c == '[' {
		return let, from + 1, to - 1, c == '{'
	}
	return let, from, to, true
}

// lineEnd is the index of the ; or the line end, outside all brackets, that ends the code at i.
func lineEnd(src string, i, end int) int {
	for depth := 0; i < end; i++ {
		switch src[i] {
		case '[': // a stray ( or a ; in its text is no code
			if i = closingSquare(src, i+1); i < 0 {
				return end
			}
		case '(', '{':
			depth++
		case ')', '}':
			depth--
		case '\n', ';':
			if depth <= 0 {
				return i
			}
		}
	}
	return end
}

// callEnd is the index after the arguments and the content that touch a name ending at i, -1 when one
// of them never closes.
func callEnd(src string, i int) int {
	for i >= 0 && i < len(src) {
		switch src[i] {
		case '(':
			i = closing(src, i+1)
		case '[':
			if i = closingSquare(src, i+1); i >= 0 {
				i++
			}
		default:
			return i
		}
	}
	return i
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
// drawnLib also marks a page that is drawn whole. It is its own drawing, where it stands in the doc, so
// its size, its fill and every rule that reaches it are those of the PDF. The mark is in its header.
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
#let smitten-drawn-page(n, ..args) = page(..(args.named() + (header: context [#metadata((n: n, page: here().page(), side: "left", whole: true)) <smitten-drawn-page>], footer: none)), ..args.pos())
`
	// DrawnPage labels the number and the page number of each drawing, the side its box is on, and
	// whether it is a whole page of the doc, for typst query.
	DrawnPage  = "<smitten-drawn-page>"
	drawnPages = `

#context for m in query(<smitten-drawn>).sorted(key: m => m.value.n) { // a booklet prints its pages out of order
  let v = m.value
  page(width: v.width, height: auto, margin: 0pt, columns: 1, header: none, footer: none, background: none, foreground: none, fill: none, { set text(..v.look); set par(..v.lines); context [#metadata((n: v.n, page: here().page(), side: v.side, whole: false)) <smitten-drawn-page>]; move(dx: (v.width - v.room) * (left: 0%, center: 50%, right: 100%).at(v.side), block(width: v.room, align(eval(v.side), v.body))) })
}
#counter(page).update(1) // a card counts its pages and stops at two
`
)

// StageDrawn is Stage for the drawings alone: the last pages of the result are the boxes that hold
// words on a picture, by their number in text, the whole doc in one. A page of the doc that is one
// stays in its place. outside puts them after the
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
		b.WriteString("#import \"" + drawnPath + "\": smitten-drawn, smitten-drawn-page\n")
		at := 0
		for _, w := range wordBoxes(src) {
			box := src[w.start : w.end+1]
			i := slices.Index(boxes, box)
			if i < 0 {
				return 0, fmt.Errorf("%s has a box that is not in the joined text", filepath.ToSlash(rel))
			}
			boxes[i] = "" // two boxes that say the same each have a number
			b.WriteString(src[at:w.start])
			switch args, ok := strings.CutPrefix(box, "page("); {
			case !w.page:
				b.WriteString("smitten-drawn(" + strconv.Itoa(i+1) + ", " + box + ")")
			case ok:
				b.WriteString("smitten-drawn-page(" + strconv.Itoa(i+1) + ", " + args)
			default:
				b.WriteString("smitten-drawn-page(" + strconv.Itoa(i+1) + ")" + strings.TrimPrefix(box, "page"))
			}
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
