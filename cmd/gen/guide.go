package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"smitten/internal/jsonc"
)

const (
	guideDoc = "smitten-guide"
	repoURL  = "https://github.com/atljoseph/smitten/blob/main/"
	perRow   = 4   // pictures in a row of the table
	picHigh  = 190 // pixels
)

// guideFiles is the file each main section of the guide is written to.
var guideFiles = map[string]string{"smitten": "README.md", "Setting up your computer": "internal/manual/setup.md"}

// pictureFolders is where the guide's pictures are in the repo.
var pictureFolders = []string{"art", "examples/covers"}

// guide writes README.md and the set-up page from guides/smitten-guide, and makes its PDF.
func guide() error {
	files, err := guideTexts()
	if err != nil {
		return err
	}
	out, err := export("guides", guideDoc, "pdf")
	if err != nil {
		return err
	}
	fmt.Print(out)
	for name, text := range files {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			return err
		}
		fmt.Println(name)
	}
	return nil
}

// guideTexts is the text of each file the guide gives. smitten exports the doc as Markdown; this
// cuts that at its main sections, one file each, and fits the links and pictures to where each
// file sits.
func guideTexts() (map[string]string, error) {
	version, err := current("guides", guideDoc)
	if err != nil {
		return nil, err
	}
	if err := setDate(filepath.Join("guides", guideDoc, version, "manuscript.smit.json")); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "guide-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if _, err := export("guides", guideDoc, "md", "--out", tmp); err != nil {
		return nil, err
	}
	md, err := os.ReadFile(filepath.Join(tmp, guideDoc, guideDoc+"-"+version+".md"))
	if err != nil {
		return nil, err
	}
	return cut(string(md))
}

// setDate gives the PDF the doc's own date, or it would change on every run.
func setDate(manuscript string) error {
	b, err := os.ReadFile(manuscript)
	if err != nil {
		return err
	}
	var m struct {
		Date string `json:"date"`
	}
	if err := json.Unmarshal(jsonc.Clean(b), &m); err != nil {
		return fmt.Errorf("%s: %v", manuscript, err)
	}
	day, err := time.Parse(time.DateOnly, m.Date)
	if err != nil {
		return fmt.Errorf("%s: %v", manuscript, err)
	}
	return os.Setenv("SOURCE_DATE_EPOCH", strconv.FormatInt(day.Add(12*time.Hour).Unix(), 10))
}

// place is where a heading of the guide ends up.
type place struct {
	file string
	top  bool // the heading starts the file
}

var (
	notInAnchor = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)
	wideNumber  = regexp.MustCompile(`(?m)^(\d\.)  (\S)`)
)

// anchor is the anchor GitHub gives a heading.
func anchor(text string) string {
	return "#" + strings.ReplaceAll(notInAnchor.ReplaceAllString(strings.ToLower(text), ""), " ", "-")
}

// cut makes the text of each file from the guide's Markdown.
func cut(md string) (map[string]string, error) {
	js, err := run(md, "pandoc", "--from", "gfm", "--to", "json")
	if err != nil {
		return nil, err
	}
	var doc map[string]any
	d := json.NewDecoder(strings.NewReader(js))
	d.UseNumber()
	if err := d.Decode(&doc); err != nil {
		return nil, err
	}
	parts, anchors, file := map[string][]any{}, map[string]place{}, ""
	for _, b := range doc["blocks"].([]any) {
		if kind, c := node(b); kind == "Header" {
			head := c.([]any)
			text, main := plain(head[2]), level(head) == 2
			if main {
				file = guideFiles[text]
				if file == "" && text != "Table of Contents" {
					return nil, fmt.Errorf("the main section %q of the guide has no file in guideFiles", text)
				}
			}
			if file != "" {
				anchors[anchor(text)] = place{file, main}
			}
		}
		if file != "" {
			parts[file] = append(parts[file], b)
		}
	}
	out := map[string]string{}
	for section, name := range guideFiles {
		if parts[name] == nil {
			return nil, fmt.Errorf("the guide has no main section %q", section)
		}
		f := &fitter{file: name, anchors: anchors}
		doc["blocks"] = f.fit(parts[name])
		if err := errors.Join(f.errs...); err != nil {
			return nil, err
		}
		b, err := json.Marshal(doc)
		if err != nil {
			return nil, err
		}
		text, err := run(string(b), "pandoc", "--from", "json", "--to", "gfm", "--wrap=none")
		if err != nil {
			return nil, err
		}
		out[name] = wideNumber.ReplaceAllString(text, "$1 $2")
	}
	return out, nil
}

// node is the kind and the content of a Pandoc element; the kind is empty for anything else.
func node(x any) (string, any) {
	m, _ := x.(map[string]any)
	kind, _ := m["t"].(string)
	return kind, m["c"]
}

func element(kind string, content ...any) map[string]any {
	if len(content) == 1 {
		return map[string]any{"t": kind, "c": content[0]}
	}
	return map[string]any{"t": kind, "c": content}
}

func level(head []any) int {
	n, _ := head[0].(json.Number).Int64()
	return int(n)
}

// plain is the words of an inline element or a list of them.
func plain(x any) string {
	if list, ok := x.([]any); ok {
		var b strings.Builder
		for _, y := range list {
			b.WriteString(plain(y))
		}
		return b.String()
	}
	kind, c := node(x)
	list, isList := c.([]any)
	switch {
	case kind == "Str":
		return c.(string)
	case kind == "Space" || kind == "SoftBreak" || kind == "LineBreak":
		return " "
	case kind == "Code":
		return list[1].(string)
	case kind == "Link":
		return plain(list[1])
	case isList && len(list) > 0 && isInline(list[0]):
		return plain(list)
	case isList && len(list) > 0:
		return plain(list[len(list)-1])
	}
	return ""
}

func isInline(x any) bool { kind, _ := node(x); return kind != "" }

// fitter fits the blocks of one main section to the file it goes to.
type fitter struct {
	file    string
	anchors map[string]place
	errs    []error
}

func (f *fitter) errorf(format string, args ...any) {
	f.errs = append(f.errs, fmt.Errorf(format, args...))
}

// rel is a file of the repo, seen from the file being written.
func (f *fitter) rel(target string) string {
	r, err := filepath.Rel(filepath.Dir(f.file), target)
	if err != nil {
		f.errorf("%v", err)
	}
	return filepath.ToSlash(r)
}

func (f *fitter) link(url string) string {
	if file, ok := strings.CutPrefix(url, repoURL); ok {
		return f.rel(file)
	}
	if !strings.HasPrefix(url, "#") {
		return url
	}
	at, ok := f.anchors[url]
	switch {
	case !ok:
		f.errorf("%s links to %s, which is no heading of the guide", f.file, url)
	case at.file != f.file && at.top:
		return f.rel(at.file)
	case at.file != f.file:
		return f.rel(at.file) + url
	}
	return url
}

func (f *fitter) picture(src string) string {
	for _, d := range pictureFolders {
		p := path.Join(d, path.Base(src))
		if _, err := os.Stat(p); err == nil {
			return f.rel(p)
		}
	}
	f.errorf("%s is in none of: %s", path.Base(src), strings.Join(pictureFolders, ", "))
	return src
}

var straight = strings.NewReplacer("“", `"`, "”", `"`, "‘", "'", "’", "'")

// fit changes links, pictures, code, quotes and lists, all the way down.
func (f *fitter) fit(x any) any {
	if list, ok := x.([]any); ok {
		out := make([]any, len(list))
		for i, y := range list {
			out[i] = f.fit(y)
		}
		return out
	}
	m, ok := x.(map[string]any)
	if !ok {
		return x
	}
	kind, content := node(x)
	c, _ := content.([]any)
	switch kind {
	case "Str":
		return element(kind, straight.Replace(content.(string)))
	case "Header":
		return element(kind, level(c)-1, c[1], f.fit(c[2]))
	case "Link":
		to := c[2].([]any)
		if plain(c[1]) == to[0] { // an address shows as itself, with no brackets
			return element("RawInline", "markdown", to[0])
		}
		return element(kind, c[0], f.fit(c[1]), []any{f.link(to[0].(string)), to[1]})
	case "Image":
		to := c[2].([]any)
		return element(kind, c[0], c[1], []any{f.picture(to[0].(string)), to[1]})
	case "CodeBlock":
		return element("RawBlock", "markdown", "```\n"+c[1].(string)+"\n```")
	case "Table":
		if t := f.pictures(c); t != "" {
			return element("RawBlock", "html", t)
		}
	case "BulletList":
		if tight := f.tight(c); tight != nil {
			return map[string]any{"t": kind, "c": tight}
		}
	}
	out := map[string]any{}
	for k, v := range m {
		out[k] = f.fit(v)
	}
	return out
}

// tight is a list with no empty lines between its items, when each item is one paragraph.
func (f *fitter) tight(items []any) []any {
	var out []any
	for _, item := range items {
		blocks := item.([]any)
		if len(blocks) != 1 {
			return nil
		}
		kind, c := node(blocks[0])
		if kind != "Para" {
			return nil
		}
		out = append(out, []any{map[string]any{"t": "Plain", "c": f.fit(c)}})
	}
	return out
}

// pictures is a table of linked pictures as HTML, for Markdown has no picture size; empty for any other table.
func (f *fitter) pictures(table []any) string {
	var cells [][]any
	other := false
	var walk func(any)
	walk = func(x any) {
		if list, ok := x.([]any); ok {
			for _, y := range list {
				walk(y)
			}
			return
		}
		switch kind, c := node(x); kind {
		case "": // a number or a word of the table's layout
		case "Link":
			cells = append(cells, c.([]any))
			first, _ := node(c.([]any)[1].([]any)[0])
			other = other || first != "Image"
		case "Str", "Code":
			other = true
		default:
			walk(c)
		}
	}
	walk(table)
	if len(cells) == 0 || other {
		return ""
	}
	out := []string{"<table>"}
	for at := 0; at < len(cells); at += perRow {
		row := cells[at:min(at+perRow, len(cells))]
		out = append(out, "<tr>")
		for i, cell := range row {
			span := ""
			if i == len(row)-1 && len(row) < perRow {
				span = fmt.Sprintf(` colspan="%d"`, perRow-len(row)+1)
			}
			text := cell[1].([]any)
			_, c := node(text[0])
			img := c.([]any)
			out = append(out, fmt.Sprintf(`<td%s align="center" valign="bottom">`, span),
				fmt.Sprintf(`<a href="%s"><img src="%s" height="%d" alt="%s"><br>%s</a>`,
					escape(f.link(cell[2].([]any)[0].(string))), escape(f.picture(img[2].([]any)[0].(string))), picHigh,
					escape(plain(img[1])), escape(strings.TrimSpace(plain(f.fit(text[1:]))))), "</td>")
		}
		out = append(out, "</tr>")
	}
	return strings.Join(append(out, "</table>"), "\n")
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;")

// escape makes text safe between tags and inside double quotes.
func escape(s string) string { return escaper.Replace(s) }
