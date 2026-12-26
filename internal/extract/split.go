package extract

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"smitten/internal/names"
	"smitten/internal/site"
)

// Section is one file of extracted/sections/: a part of the source as Typst, with its own words
// and structure, for the intake to fix instead of typing it again.
type Section struct {
	File  string `json:"file"`
	Title string `json:"title,omitempty"`
}

// cutMark is the line that goes between two sections in the one Pandoc run that writes them all.
// Pandoc escapes "//" in a paragraph, so only a code block could hold such a line.
func cutMark(n int) string { return fmt.Sprintf("// smitten: cut %d", n) }

// writeSections cuts the source at its headings and writes one Typst file per part into
// sections/, numbered by tens in reading order, as intake numbers them. doc is Pandoc's JSON
// with the image names already set; it is changed here, so draft.typ and the chunks come first.
func (b *builder) writeSections(work string, doc any) error {
	root, _ := doc.(map[string]any)
	blocks, _ := root["blocks"].([]any)
	if len(blocks) == 0 {
		return nil
	}
	parts := cutPages(blocks)
	if parts == nil {
		parts = cutBlocks(liftHeadings(blocks))
	}
	liftAnchors(parts)
	keepLinkedIDs(parts)
	dropEmpty(parts)
	fitPictures(parts)
	var all []any
	for i, p := range parts {
		if i > 0 {
			all = append(all, rawTypst(cutMark(i)))
		}
		all = append(all, p.blocks...)
	}
	root["blocks"] = rules(all)
	in, err := json.Marshal(root)
	if err != nil {
		return err
	}
	if err := b.ck.tick(); err != nil {
		return err
	}
	out, err := b.runPandoc(work, in, "--from", "json", "--to", "typst", "--wrap=none")
	if err != nil {
		return err
	}
	rest := localPics(string(out))
	dir := filepath.Join(b.dst, "sections")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	digits := max(3, len(fmt.Sprint(len(parts)*10)))
	for i, p := range parts {
		text := rest
		if i < len(parts)-1 {
			var ok bool
			if text, rest, ok = strings.Cut(rest, cutMark(i+1)+"\n"); !ok {
				return fmt.Errorf("the source could not be cut into sections: part %d of %d is missing", i+2, len(parts))
			}
		}
		slug := sectionSlug(p.title)
		file := fmt.Sprintf("sections/%0*d-%s.typ", digits, (i+1)*10, slug)
		if err := os.WriteFile(filepath.Join(b.dst, filepath.FromSlash(file)), []byte(strings.TrimSpace(text)+"\n"), 0o644); err != nil {
			return err
		}
		b.m.Sections = append(b.m.Sections, Section{File: file, Title: p.title})
	}
	return nil
}

// sectionSlug is a title as the end of a file name, cut after the last whole word that fits.
func sectionSlug(title string) string {
	slug := names.SourceName(strings.ReplaceAll(title, ".", " "), nil)
	if len(slug) <= 40 {
		return slug
	}
	if i := strings.LastIndexByte(slug[:41], '-'); i > 0 {
		return slug[:i]
	}
	return slug[:40]
}

type part struct {
	title  string
	blocks []any
}

// cutPages makes one part of each page of a website, or gives nil when the source is not the file
// site.Fetch writes or holds only one page, which is then cut at its headings.
func cutPages(blocks []any) []part {
	var parts []part
	for _, e := range blocks {
		m, _ := e.(map[string]any)
		c, _ := m["c"].([]any)
		if m["t"] != "Div" || len(c) != 2 {
			return nil
		}
		attr, _ := c[0].([]any)
		if len(attr) < 2 || !slices.Contains(attr[1].([]any), any(site.PageClass)) {
			return nil
		}
		in, _ := c[1].([]any)
		p := part{blocks: unbox(in)}
		walk(p.blocks, func(m map[string]any) {
			if p.title == "" && headingLevel(m) > 0 {
				p.title = strings.Join(strings.Fields(headingText(m)), " ")
			}
		})
		parts = append(parts, p)
	}
	if len(parts) < 2 {
		return nil
	}
	return parts
}

// ownLines makes each loose line of a box a paragraph, so it does not run into the text after the
// box once the box is gone.
func ownLines(blocks []any) []any {
	for _, e := range blocks {
		if m, _ := e.(map[string]any); m["t"] == "Plain" {
			m["t"] = "Para"
		}
	}
	return blocks
}

// unbox takes the blocks out of every Div no link can point to: on a web page they are layout,
// and each would be an empty #block around the text.
func unbox(blocks []any) []any {
	var out []any
	for _, e := range blocks {
		m, _ := e.(map[string]any)
		c, _ := m["c"].([]any)
		if m["t"] == "Div" && len(c) == 2 {
			in, _ := c[1].([]any)
			attr, _ := c[0].([]any)
			if len(attr) == 0 || attr[0] == "" || holdsHeading(in) {
				out = append(out, ownLines(unbox(in))...)
				continue
			}
			c[1] = unbox(in)
		}
		out = append(out, e)
	}
	return out
}

// cutBlocks cuts at every heading of the highest level that has at least two headings, and at any
// heading above it. A source with one title over its chapters is cut at the chapters.
func cutBlocks(blocks []any) []part {
	var count [7]int
	for _, e := range blocks {
		count[headingLevel(e)]++
	}
	level := 0
	for l := 1; l <= 6 && level == 0; l++ {
		if count[l] >= 2 {
			level = l
		}
	}
	parts := []part{{}}
	for _, e := range blocks {
		cur := &parts[len(parts)-1]
		if l := headingLevel(e); l > 0 {
			title := strings.Join(strings.Fields(headingText(e)), " ")
			if l <= level && len(cur.blocks) > 0 {
				parts = append(parts, part{})
				cur = &parts[len(parts)-1]
			}
			if cur.title == "" {
				cur.title = title
			}
		}
		cur.blocks = append(cur.blocks, e)
	}
	if parts[0].title == "" {
		parts[0].title = "start"
	}
	return parts
}

// headingLevel is 1 to 6 for a heading and 0 for any other block.
func headingLevel(e any) int {
	m, _ := e.(map[string]any)
	c, _ := m["c"].([]any)
	if m["t"] != "Header" || len(c) < 3 {
		return 0
	}
	l, _ := c[0].(float64)
	if l < 1 || l > 6 {
		return 0
	}
	return int(l)
}

func headingText(e any) string { return inlineText(e.(map[string]any)["c"].([]any)[2]) }

// liftHeadings takes the blocks out of each Div that holds a heading, so a page built from
// <section> or <div> boxes is cut like any other.
func liftHeadings(blocks []any) []any {
	var out []any
	for _, e := range blocks {
		m, _ := e.(map[string]any)
		c, _ := m["c"].([]any)
		if m["t"] == "Div" && len(c) == 2 {
			if in, _ := c[1].([]any); holdsHeading(in) {
				out = append(out, ownLines(liftHeadings(in))...)
				continue
			}
		}
		out = append(out, e)
	}
	return out
}

func holdsHeading(blocks []any) bool {
	for _, e := range blocks {
		if headingLevel(e) > 0 {
			return true
		}
		m, _ := e.(map[string]any)
		c, _ := m["c"].([]any)
		if m["t"] == "Div" && len(c) == 2 {
			if in, _ := c[1].([]any); holdsHeading(in) {
				return true
			}
		}
	}
	return false
}

// idAt is where each kind of Pandoc node keeps its [id, classes, pairs].
var idAt = map[string]int{"Header": 1, "Div": 0, "Span": 0, "CodeBlock": 0, "Code": 0, "Table": 0, "Figure": 0, "Link": 0, "Image": 0}

// liftAnchors gives a heading the id of an anchor inside it. A label in the middle of a heading ends the
// heading there in Typst, and a heading takes one label, so links to any other id in it go to that one.
func liftAnchors(parts []part) {
	linked, seen, moved := map[string]bool{}, map[string]bool{}, map[string]string{}
	each := func(f func(map[string]any)) {
		for _, p := range parts {
			walk(p.blocks, f)
		}
	}
	each(func(m map[string]any) {
		if id, ok := innerTarget(m); ok {
			linked[id] = true
		}
	})
	each(func(m map[string]any) {
		if headingLevel(m) == 0 {
			if a := attrOf(m); a != nil {
				seen[fmt.Sprint(a[0])] = true
			}
			return
		}
		own := attrOf(m)
		if own == nil {
			return
		}
		keep := ""
		take := func(attr []any) {
			id, _ := attr[0].(string)
			attr[0] = ""
			switch {
			case id == "" || !linked[id] || seen[id]:
				return
			case keep == "":
				keep = id
			default:
				moved[id] = keep
			}
			seen[id] = true
		}
		take(own)
		walk(m["c"].([]any)[2], func(in map[string]any) {
			if a := attrOf(in); a != nil {
				take(a)
			}
		})
		own[0] = keep
	})
	each(func(m map[string]any) {
		if id, ok := innerTarget(m); ok && moved[id] != "" {
			m["c"].([]any)[2].([]any)[0] = "#" + moved[id]
		}
	})
}

// attrOf is the [id, classes, pairs] of a Pandoc node, or nil for one that has none.
func attrOf(m map[string]any) []any {
	at, ok := idAt[fmt.Sprint(m["t"])]
	c, _ := m["c"].([]any)
	if !ok || len(c) <= at {
		return nil
	}
	attr, _ := c[at].([]any)
	if len(attr) == 0 {
		return nil
	}
	return attr
}

// markup is every Pandoc node that only says how the text inside it looks.
var markup = map[string]bool{"Emph": true, "Strong": true, "Underline": true, "Strikeout": true, "Superscript": true, "Subscript": true, "SmallCaps": true}

// dropEmpty takes out markup with nothing in it, such as the <i></i> a web page draws an icon with. A
// space inside stays.
func dropEmpty(parts []part) {
	var clean func(v any) any
	clean = func(v any) any {
		switch v := v.(type) {
		case []any:
			out := make([]any, 0, len(v))
			for _, e := range v {
				e = clean(e)
				if m, _ := e.(map[string]any); markup[fmt.Sprint(m["t"])] {
					if in, _ := m["c"].([]any); onlySpace(in) {
						out = append(out, in...)
						continue
					}
				}
				out = append(out, e)
			}
			return out
		case map[string]any:
			if c, ok := v["c"]; ok {
				v["c"] = clean(c)
			}
		}
		return v
	}
	for i := range parts {
		parts[i].blocks = clean(parts[i].blocks).([]any)
	}
}

func onlySpace(in []any) bool {
	for _, e := range in {
		m, _ := e.(map[string]any)
		switch m["t"] {
		case "Space", "SoftBreak", "LineBreak":
		default:
			return false
		}
	}
	return true
}

// keepLinkedIDs drops every id no link points to, and every second use of one, since each would
// come out as a label. A link to an id the source does not have becomes its plain text, because
// Typst stops at a missing label.
func keepLinkedIDs(parts []part) {
	linked, found := map[string]bool{}, map[string]bool{}
	each := func(f func(map[string]any)) {
		for _, p := range parts {
			walk(p.blocks, f)
		}
	}
	each(func(m map[string]any) {
		if id, ok := innerTarget(m); ok {
			linked[id] = true
		}
	})
	each(func(m map[string]any) {
		attr := attrOf(m)
		if attr == nil {
			return
		}
		id, _ := attr[0].(string)
		if !linked[id] || found[id] {
			attr[0] = ""
			return
		}
		found[id] = true
	})
	each(func(m map[string]any) {
		if id, ok := innerTarget(m); ok && !found[id] {
			c := m["c"].([]any)
			m["t"], m["c"] = "Span", []any{[]any{"", []any{}, []any{}}, c[1]}
		}
	})
}

// innerTarget is the id a link inside the source points to.
func innerTarget(m map[string]any) (string, bool) {
	c, _ := m["c"].([]any)
	if m["t"] != "Link" || len(c) < 3 {
		return "", false
	}
	t, _ := c[2].([]any)
	if len(t) == 0 {
		return "", false
	}
	u, _ := t[0].(string)
	return strings.CutPrefix(u, "#")
}

// rules turns each horizontal rule into a Typst line: Pandoc writes a name only its own template
// defines.
func rules(blocks []any) []any {
	for i, e := range blocks {
		m, _ := e.(map[string]any)
		if m["t"] == "HorizontalRule" {
			blocks[i] = rawTypst("#line(length: 100%)")
		}
		if c, _ := m["c"].([]any); m["t"] == "Div" && len(c) == 2 {
			if in, ok := c[1].([]any); ok {
				c[1] = rules(in)
			}
		}
	}
	return blocks
}

// widest is the width in inches from which a picture is set to the width of the page.
const widest = 6

// fitPictures makes a picture wider than the page as wide as the page, and puts a To-do note where
// one could not be saved, so the sections export as they are.
func fitPictures(parts []part) {
	for _, p := range parts {
		walk(p.blocks, func(m map[string]any) {
			c, _ := m["c"].([]any)
			if m["t"] != "Image" || len(c) < 3 {
				return
			}
			t, _ := c[2].([]any)
			u := ""
			if len(t) > 0 {
				u, _ = t[0].(string)
			}
			if !strings.HasPrefix(u, "images/image-") {
				what := strings.TrimSpace(inlineText(c[1]))
				if what == "" {
					what = path.Base(shortAddr(u))
				}
				m["t"], m["c"] = "RawInline", []any{"typst", "#todo(" + strconv.Quote("A picture that could not be brought in: "+what) + ")"}
				return
			}
			attr, _ := c[0].([]any)
			if len(attr) < 3 {
				return
			}
			pairs, _ := attr[2].([]any)
			for _, e := range pairs {
				kv, _ := e.([]any)
				if len(kv) == 2 && kv[0] == "width" && inches(fmt.Sprint(kv[1])) > widest {
					attr[2] = []any{[]any{"width", "100%"}}
					return
				}
			}
		})
	}
}

// inches reads a width as Pandoc gives it; one with no unit is in pixels, 96 to the inch.
func inches(s string) float64 {
	per := 96.0
	for unit, n := range map[string]float64{"px": 96, "in": 1, "cm": 2.54, "mm": 25.4, "pt": 72} {
		if v, ok := strings.CutSuffix(s, unit); ok {
			s, per = v, n
			break
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f / per
}

func rawTypst(s string) map[string]any {
	return map[string]any{"t": "RawBlock", "c": []any{"typst", s}}
}

// localPics points the pictures at the copies in the version's assets/, in the alias local.
func localPics(typ string) string {
	return strings.ReplaceAll(strings.ReplaceAll(typ, "\r\n", "\n"), `image("images/`, `pic("local/`)
}
