package export

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/tools"
)

// drawnDir is the folder of the stage that holds the drawings of words on a picture.
const drawnDir = "smitten-drawn"

// drawnPPI is the dots an inch of a drawing that is a PNG.
const drawnPPI = 200

// drawing is the picture of a box: its file, and the side of the page the box is on, "left", "center"
// or "right". A page that runs on to a second one has no file.
type drawing struct{ file, side string }

// drawnAt is where Typst put the drawing of box N. A Whole one is a page of the doc itself.
type drawnAt struct {
	N, Page int
	Side    string
	Whole   bool
}

// drawWords gives a format that cannot put words on a picture one picture of both, as the PDF shows
// them. Its description is the picture's own and then the words. The words stay as text when they
// hold a link or a heading something links to, in txt, and when the drawing cannot be made.
func (j *job) drawWords(doc any, p *assemble.Prepared, format, stage string, allowed map[string]bool) any {
	var boxes []map[string]any
	seen := map[string]bool{}
	each(doc, func(m map[string]any) {
		boxes = append(boxes, m)
		seen[fmt.Sprint(asList(asList(m["c"])[0])[0])] = true
	})
	var drawn []drawing
	if len(boxes) > 0 && format != "txt" {
		ext := "svg"
		if format == "docx" || format == "pptx" || format == "epub" { // an epub reader may drop the letters of an svg
			ext = "png"
		}
		err := fmt.Errorf("one of them is used more than once")
		if len(seen) == len(boxes) {
			drawn, err = j.drawings(p, ext, len(boxes))
		}
		if err != nil {
			j.s.c.Errf("warning: %s: the words on a picture could not be drawn on it, so they are under it: %v", format, err)
		}
	}
	for i, box := range boxes {
		c := box["c"].([]any)
		blocks, _ := c[1].([]any)
		n, _ := strconv.Atoi(fmt.Sprint(asList(c[0])[0]))
		box["t"], box["c"] = "Div", []any{noAttr(), blocks}
		image := firstImage(blocks)
		if n < 1 || n > len(drawn) || image == nil || holdsLink(blocks) {
			continue
		}
		if drawn[n-1].file == "" {
			j.s.c.Errf("warning: %s: a page with words on a picture runs on to a second page, so its words are under the picture", format)
			continue
		}
		parts := asList(image["c"])
		target := asList(parts[2])
		src, _ := target[0].(string)
		name := strings.TrimSuffix(path.Base(src), path.Ext(src)) + "-with-words" + filepath.Ext(drawn[n-1].file)
		to := "/" + drawnDir + "/" + strconv.Itoa(i+1) + "/" + name
		b, err := os.ReadFile(drawn[n-1].file)
		if err == nil {
			file := filepath.Join(stage, filepath.FromSlash(to[1:]))
			if err = os.MkdirAll(filepath.Dir(file), 0o755); err == nil {
				err = os.WriteFile(file, b, 0o644)
			}
		}
		if err != nil {
			j.s.c.Errf("warning: %s: %v", format, err)
			continue
		}
		allowed[to] = true
		alt := []any{str(strings.TrimSpace(squeeze(strings.Join(wordsOf(blocks), " "))))}
		attr := noAttr()
		if ext := path.Ext(name); ext == ".png" { // its own size: a program may take the dots for bigger ones
			if size, err := png.DecodeConfig(bytes.NewReader(b)); err == nil {
				attr = []any{"", []any{}, []any{[]any{"width", strconv.Itoa(size.Width*96/drawnPPI) + "px"}}}
			}
		}
		box["c"] = []any{sideAttr(format, drawn[n-1].side), []any{map[string]any{"t": "Para", "c": []any{
			map[string]any{"t": "Image", "c": []any{attr, alt, []any{to, ""}}}}}}}
	}
	return doc
}

// sideAttr puts a drawing on its side of the page: a style in html and epub, and in docx a style of
// reference.docx. The other formats have no way to say it.
func sideAttr(format, side string) []any {
	style := map[string]string{"center": "Centered Picture", "right": "Right Picture"}[side]
	switch {
	case style == "":
	case format == "html" || format == "epub":
		return []any{"", []any{}, []any{[]any{"style", "text-align: " + side}}}
	case format == "docx":
		return []any{"", []any{}, []any{[]any{"custom-style", style}}}
	}
	return noAttr()
}

// each calls fn with every Div of class assemble.WordsOnPicture, in the doc's order.
func each(v any, fn func(map[string]any)) {
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			each(x, fn)
		}
	case map[string]any:
		if c := asList(t["c"]); t["t"] == "Div" && len(c) == 2 {
			if attr := asList(c[0]); len(attr) == 3 && slices.Contains(asList(attr[1]), any(assemble.WordsOnPicture)) {
				fn(t)
				return
			}
		}
		if b, ok := t["blocks"]; ok {
			each(b, fn)
			return
		}
		each(t["c"], fn)
	}
}

func firstImage(v any) (image map[string]any) {
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			if image = firstImage(x); image != nil {
				return image
			}
		}
	case map[string]any:
		if t["t"] == "Image" && len(asList(t["c"])) == 3 {
			return t
		}
		return firstImage(t["c"])
	}
	return nil
}

// holdsLink reports whether the blocks hold a link, or a heading with a label a link may name.
func holdsLink(v any) bool {
	switch t := v.(type) {
	case []any:
		return slices.ContainsFunc(t, holdsLink)
	case map[string]any:
		return t["t"] == "Link" || isHeadingAny(t) && headingID(t) != "" || holdsLink(t["c"])
	}
	return false
}

// wordsOf lists the text of the blocks, a picture's description included, one entry a paragraph.
func wordsOf(v any) (out []string) {
	switch t := v.(type) {
	case []any:
		for _, x := range t {
			out = append(out, wordsOf(x)...)
		}
	case map[string]any:
		switch t["t"] {
		case "Para", "Plain":
			return []string{plainText(t["c"])}
		case "Header":
			return []string{strings.TrimSpace(plainText(headingInlines(t))) + ":"}
		case "OrderedList":
			if c := asList(t["c"]); len(c) == 2 {
				for i, item := range asList(c[1]) {
					out = append(out, strconv.Itoa(i+1)+". "+strings.Join(wordsOf(item), " "))
				}
			}
		default:
			return wordsOf(t["c"])
		}
	}
	return out
}

// drawings makes the pictures, once for each kind of file: want of them, by the number of the box.
func (j *job) drawings(p *assemble.Prepared, ext string, want int) ([]drawing, error) {
	if drawn, ok := j.drawn[ext]; ok {
		return drawn, nil
	}
	typst := j.typst
	if typst == "" {
		ti := tools.Inspect(j.s.home, "typst")
		if msg := ti.Problem(); msg != "" {
			return nil, fmt.Errorf("%s", msg)
		}
		typst = absPath(ti.Path)
	}
	args := append([]string{"compile", "--root", "."}, tools.FontArgs(j.fontDirs)...)
	args = append(args, "--format", ext)
	if ext == "png" {
		args = append(args, "--ppi", strconv.Itoa(drawnPPI))
	}
	args = append(args, "_main.typ", "out-{0p}."+ext)
	query := append([]string{"query", "--root", "."}, tools.FontArgs(j.fontDirs)...)
	query = append(query, "_main.typ", assemble.DrawnPage, "--field", "value")
	var found []drawing
	var failed error
	for _, outside := range []bool{false, true} {
		dir := filepath.Join(j.work, fmt.Sprintf("drawn-%s-%t", ext, outside))
		n, err := assemble.StageDrawn(dir, j.res, p.Text, p.Files, j.themeDir, j.themeSettings("pdf"), outside)
		if err != nil {
			return nil, err
		}
		if n != want {
			return nil, fmt.Errorf("the source has %d such boxes and the document shows %d", n, want)
		}
		failed = nil
		_, stderr, err := tools.Run(typst, args, dir, j.s.c.Env, nil)
		if err != nil {
			failed = fmt.Errorf("typst failed: %v: %s", err, strings.TrimSpace(string(stderr)))
			continue
		}
		pages, _ := filepath.Glob(filepath.Join(dir, "out-*."+ext))
		sort.Strings(pages)
		out, _, err := tools.Run(typst, query, dir, j.s.c.Env, nil)
		var at []drawnAt
		if err == nil {
			err = json.Unmarshal(out, &at)
		}
		if found = pick(at, pages, want); err == nil && found != nil {
			break
		}
		failed = fmt.Errorf("the drawings are not on the pages they should be on")
	}
	if failed != nil {
		return nil, failed
	}
	if j.drawn == nil {
		j.drawn = map[string][]drawing{}
	}
	j.drawn[ext] = found
	return found, nil
}

// pick gives each box its drawing. The boxes are the last pages, in order. A theme may put the pages in
// an order of its own, as a booklet does: then the last ones are not the drawings, and it returns nil.
func pick(at []drawnAt, pages []string, want int) []drawing {
	out := make([]drawing, want)
	next := len(pages) + 1
	for _, a := range at {
		if !a.Whole {
			next--
		}
	}
	for _, a := range at {
		if a.N < 1 || a.N > want || a.Page < 1 || a.Page > len(pages) || !a.Whole && a.Page != next {
			return nil
		}
		if !a.Whole {
			next++
		}
		file := pages[a.Page-1]
		if out[a.N-1].side != "" { // the page runs on
			file = ""
		}
		out[a.N-1] = drawing{file, a.Side}
	}
	if slices.ContainsFunc(out, func(d drawing) bool { return d.side == "" }) {
		return nil
	}
	return out
}
