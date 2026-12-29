package export

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// stage builds the stage folder for a format (see assemble.Stage) and gives its path.
func (j *job) stage(p *assemble.Prepared, format string) (string, error) {
	dir := filepath.Join(j.work, "stage-"+format)
	return dir, assemble.Stage(dir, j.res, p.Files, j.themeDir, j.themeSettings(format))
}

// typstError turns Typst's error text back into what the author wrote.
func (j *job) typstError(stage string, p *assemble.Prepared, text string) string {
	return assemble.TypstError(stage, j.res.VersionDir, p.Files, text)
}

// docFormat writes a format Pandoc makes from the JSON of the sandboxed vet read. For a format with a
// folder of its own (see ownFolder), pics names the pictures the file links to; it is empty for the rest.
// Every Image target must be one of the staged asset paths; then each is rewritten to its
// file in the stage folder, and Pandoc runs without --sandbox, which would also block the
// images. The check is what keeps this write inside the stage folder.
func (j *job) docFormat(p *assemble.Prepared, format, dest string) (pics map[string]string, err error) {
	stage, err := j.stage(p, format)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	for _, im := range assemble.ImageFiles(j.res.Aliases) {
		allowed["/"+im.Alias+"/"+im.Rel] = true
	}
	qrs := assemble.QRURLs(p.Text, j.res.Settings.Links)
	for _, u := range qrs {
		allowed[assemble.QRFile(u)], allowed[assemble.QRBareFile(u)] = true, true
	}
	doc, err := assemble.Reload(p.Doc)
	if err != nil {
		return nil, err
	}
	doc = j.drawWords(doc, p, format, stage, allowed)
	var text *textShape
	if textFormats[format] != "" {
		text = &textShape{format: format, title: j.res.Layers.Manuscript.Title}
		if ol, ok := outlineOf(p.Text); ok {
			text.toc = &ol
		}
	}
	var beside *pictures
	if j.linksPictures(format) {
		beside = j.newPictures(qrs)
		rules.Walk(doc, func(m map[string]any) { // named in the doc's own order, so every format gives a picture the same name
			if c, _ := m["c"].([]any); m["t"] == "Image" && len(c) == 3 {
				if tgt, _ := c[2].([]any); len(tgt) > 0 {
					if src, _ := tgt[0].(string); allowed[src] {
						beside.add(src)
					}
				}
			}
		})
	}
	showTitle := true // Pandoc's title block; the html drops it when the cover prints the title, the pptx when the first slide does
	if format == "html" {
		if m, ok := doc.(map[string]any); ok {
			if blocks, ok := m["blocks"].([]any); ok {
				m["blocks"], showTitle = shapeHTML(blocks, j.htmlShape(p.Text))
			}
		}
	}
	if m, ok := doc.(map[string]any); ok {
		if blocks, ok := m["blocks"].([]any); ok {
			if text != nil {
				blocks = text.shape(blocks)
			}
			if format == "pptx" {
				blocks, showTitle = shapeSlides(blocks, j.res.Layers.Manuscript.Title, j.res.Settings.Links)
			}
			m["blocks"] = dropOutlineMark(blocks)
		}
	}
	pics = map[string]string{}
	var bad []string
	rules.Walk(doc, func(m map[string]any) {
		markTodo(m)
		if m["t"] != "Image" {
			return
		}
		c, _ := m["c"].([]any)
		if len(c) != 3 {
			return
		}
		tgt, _ := c[2].([]any)
		if len(tgt) == 0 {
			return
		}
		src, _ := tgt[0].(string)
		if !allowed[src] {
			bad = append(bad, src)
			return
		}
		file := filepath.Join(stage, filepath.FromSlash(strings.TrimPrefix(src, "/")))
		tgt[0] = file
		if format == "pptx" { // Pandoc writes the path into the alt text, so not the temp folder's
			tgt[0] = strings.TrimPrefix(src, "/")
		}
		if beside != nil {
			link := beside.add(src)
			tgt[0], pics[path.Base(link)] = link, file
			if format == "html" {
				keepOut(c)
			}
		}
	})
	if len(bad) > 0 {
		return nil, &exitErr{code: 1, msg: "the doc has errors", findings: []rules.Finding{{Rule: rules.UnsafeCode, File: assemble.Manuscript,
			Message: fmt.Sprintf("an image target %q is not an image of a declared alias; nothing was written", bad[0])}}}
	}
	b, err := assemble.Marshal(doc)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(j.work, "doc-"+format+".json"), b, 0o644); err != nil {
		return nil, err
	}
	to := format
	if text != nil {
		to = textFormats[format]
	}
	args := []string{"--from", "json", "--to", to, "--standalone", "--resource-path", stage}
	if text == nil {
		args = append(args, "--metadata", "pagetitle="+j.res.Layers.Manuscript.Title)
		if showTitle {
			args = append(args, "--metadata", "title="+j.res.Layers.Manuscript.Title)
		}
	}
	switch format {
	case "html":
		css, err := j.cssArgs("html")
		if err != nil {
			return nil, err
		}
		args = append(args, css...)
		// one column holds the whole page: the title block, the contents and the body
		before, after := filepath.Join(j.work, "doc-before.html"), filepath.Join(j.work, "doc-after.html")
		if err := os.WriteFile(before, []byte("<main id=\"doc\">\n"), 0o644); err != nil {
			return nil, err
		}
		if err := os.WriteFile(after, []byte("</main>\n"), 0o644); err != nil {
			return nil, err
		}
		args = append(args, "--include-before-body", before, "--include-after-body", after, "--embed-resources")
	case "docx", "pptx":
		args = append(args, outlineArgs(p.Text)...)
		args = append(args, "--reference-doc", filepath.Join(j.themeDir, "reference."+format))
	default:
		more, err := j.textArgs(text)
		if err != nil {
			return nil, err
		}
		args = append(args, more...)
	}
	args = append(args, "-o", dest, filepath.Join(j.work, "doc-"+format+".json"))
	if _, stderr, err := tools.Run(j.pandoc, args, stage, j.s.c.Env, nil); err != nil {
		return nil, fmt.Errorf("pandoc failed: %v\n%s", err, strings.TrimSpace(string(stderr)))
	}
	if format == "pptx" {
		return pics, fixSlides(dest)
	}
	return pics, nil
}

// keepOut marks an Image so --embed-resources leaves it a link; the style sheet and its fonts still go in.
func keepOut(image []any) {
	attr, _ := image[0].([]any)
	if len(attr) != 3 {
		return
	}
	pairs, _ := attr[2].([]any)
	attr[2] = append(pairs, []any{"external", "1"})
}

// cssArgs are the theme's style sheet and one more for each of the colors and text settings that is set.
func (j *job) cssArgs(format string) ([]string, error) {
	args := []string{"--css", filepath.Join(j.themeDir, "style.css")}
	if css := j.colorsCSS(); css != "" {
		file := filepath.Join(j.work, "colors.css")
		if err := writeText(file, css); err != nil {
			return nil, err
		}
		args = append(args, "--css", file)
	}
	css, fonts, err := j.textCSS(format)
	if err != nil {
		return nil, err
	}
	if css != "" {
		file := filepath.Join(j.work, "text-"+format+".css")
		if err := writeText(file, css); err != nil {
			return nil, err
		}
		args = append(args, "--css", file)
	}
	if format == "epub" {
		for _, f := range fonts {
			args = append(args, "--epub-embed-font", f)
		}
	}
	return args, nil
}

func writeText(file, text string) error { return os.WriteFile(file, []byte(text), 0o644) }

// htmlShape is what shapeHTML needs from the settings: the page header and footer as the parts
// of their text, the skip list and the internal markBreaks option.
func (j *job) htmlShape(src string) htmlShape {
	st := j.res.Settings
	o := htmlShape{title: j.res.Layers.Manuscript.Title, version: j.res.Version, markBreaks: j.s.o.markBreaks}
	parts := func(t *settings.Text) []string {
		if t == nil || t.Off {
			return nil
		}
		switch v := j.pageValue(t).(type) {
		case string:
			return []string{v}
		case []any:
			out := make([]string, 0, len(v))
			for _, p := range v {
				out = append(out, p.(string))
			}
			return out
		}
		return nil
	}
	if ol, ok := outlineOf(src); ok {
		o.toc = &ol
	}
	page := st.PageFor("html")
	// only a theme whose style sheet draws the bars gets them (of the built-in themes, only the default)
	if css, err := os.ReadFile(filepath.Join(j.themeDir, "style.css")); err == nil && strings.Contains(string(css), ".bars") {
		o.header, o.footer = parts(page.Header), parts(page.Footer)
	}
	if page.Skip != nil {
		for _, s := range *page.Skip {
			o.skipFirst = o.skipFirst || s == "first"
		}
	}
	return o
}

// colorsCSS is the style sheet for the manuscript's colors: the accent colors the bar rules (never a heading), a table
// header cell the header fill and text, and tableRule, note and codeFill set table borders, the To-do bar and code blocks. It is empty when no colors are set. The values were checked
// as #rrggbb when the settings were read, so they are safe to write into a style sheet.
func (j *job) colorsCSS() string {
	c := j.res.Settings.Colors
	var b strings.Builder
	if c.Accent != nil {
		fmt.Fprintf(&b, ".bar { border-color: %s; }\n", *c.Accent)
	}
	if c.TableHeader != nil || c.TableHeaderText != nil {
		b.WriteString("thead th {")
		if c.TableHeader != nil {
			fmt.Fprintf(&b, " background: %s;", *c.TableHeader)
		}
		if c.TableHeaderText != nil {
			fmt.Fprintf(&b, " color: %s;", *c.TableHeaderText)
		}
		b.WriteString(" }\n")
	}
	if c.TableRule != nil {
		fmt.Fprintf(&b, "th, td { border-color: %s; }\n", *c.TableRule)
	}
	if c.Note != nil {
		fmt.Fprintf(&b, ".todo { border-left-color: %s; }\n", *c.Note)
	}
	if c.CodeFill != nil {
		fmt.Fprintf(&b, "pre { background: %s; }\n", *c.CodeFill)
	}
	return b.String()
}

// markTodo turns what the lib's todo() gave Pandoc (a Div of class rect whose first block starts with
// an empty span with the id smitten-todo) into a Div of class todo with the custom style Todo, so the
// note keeps its bar in html (style.css) and in docx (the Todo style of reference.docx). Any other Div is left as it is.
func markTodo(m map[string]any) {
	if m["t"] != "Div" {
		return
	}
	c, _ := m["c"].([]any)
	if len(c) != 2 {
		return
	}
	attr, _ := c[0].([]any)
	blocks, _ := c[1].([]any)
	if len(attr) != 3 || len(blocks) == 0 {
		return
	}
	if classes, _ := attr[1].([]any); len(classes) != 1 || classes[0] != "rect" {
		return
	}
	para, _ := blocks[0].(map[string]any)
	if para == nil || para["t"] != "Para" {
		return
	}
	inl, _ := para["c"].([]any)
	if len(inl) == 0 {
		return
	}
	span, _ := inl[0].(map[string]any)
	if span == nil || span["t"] != "Span" {
		return
	}
	sc, _ := span["c"].([]any)
	if len(sc) == 0 {
		return
	}
	if sa, _ := sc[0].([]any); len(sa) == 0 || sa[0] != "smitten-todo" {
		return
	}
	para["c"] = inl[1:]
	attr[1] = []any{"todo"}
	attr[2] = []any{[]any{"custom-style", "Todo"}}
}

var (
	outlineDepth = regexp.MustCompile(`\bdepth:\s*(\d+)`)
	outlineTitle = regexp.MustCompile(`\btitle:\s*(?:\[([^\]]*)\]|"((?:\\.|[^"\\])*)"|none\b)`)
)

// outline is the contents the author's #outline(...) call asks for.
type outline struct {
	depth int
	title string // Table of Contents when the call has none, empty for title: none
}

// outlineOf reads the first #outline( call of the source: its depth (3 when the call has none)
// and its title. ok is false for a source without #outline(.
func outlineOf(src string) (o outline, ok bool) {
	_, args, end, ok := assemble.OutlineCall(src)
	if !ok {
		return o, false
	}
	call := src[args:]
	if end >= 0 {
		call = src[args : end-1]
	}
	o = outline{depth: 3, title: "Table of Contents"}
	if m := outlineDepth.FindStringSubmatch(call); m != nil {
		o.depth, _ = strconv.Atoi(m[1])
	}
	if m := outlineTitle.FindStringSubmatch(call); m != nil {
		o.title = strings.TrimSpace(m[1] + m[2])
	}
	return o, true
}

// outlineArgs gives Pandoc the contents the author's #outline(...) call asks for: --toc with
// its depth and its title. A source without #outline( gets no contents. html does not use it:
// Pandoc lists only the headings at the top of the document, and html wraps each section, so
// shapeHTML writes its own contents list.
func outlineArgs(src string) []string {
	o, ok := outlineOf(src)
	if !ok {
		return nil
	}
	return []string{"--toc", "--toc-depth", strconv.Itoa(o.depth), "--metadata", "toc-title=" + o.title}
}
