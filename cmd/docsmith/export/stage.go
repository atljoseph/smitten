package export

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"docsmith/internal/assemble"
	"docsmith/internal/rules"
	"docsmith/internal/settings"
	"docsmith/internal/tools"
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

// docFormat writes html, docx or pptx with Pandoc from the JSON of the sandboxed vet read.
// Every Image target must be one of the staged asset paths; then each is rewritten to its
// file in the stage folder, and Pandoc runs without --sandbox, which would also block the
// images. The check is what keeps this write inside the stage folder.
func (j *job) docFormat(p *assemble.Prepared, format, dest string) error {
	stage, err := j.stage(p, format)
	if err != nil {
		return err
	}
	allowed := map[string]bool{}
	for _, im := range assemble.ImageFiles(j.res.Aliases) {
		allowed["/"+im.Alias+"/"+im.Rel] = true
	}
	qrs := assemble.QRURLs(p.Text, j.res.Settings.Links)
	for _, u := range qrs {
		allowed[assemble.QRFile(u)] = true
	}
	doc, err := assemble.Reload(p.Doc)
	if err != nil {
		return err
	}
	showTitle := true // Pandoc's title block; the html drops it when the cover prints the title
	if format == "html" {
		if m, ok := doc.(map[string]any); ok {
			if blocks, ok := m["blocks"].([]any); ok {
				m["blocks"], showTitle = shapeHTML(blocks, j.htmlShape(p.Text))
			}
		}
	}
	if m, ok := doc.(map[string]any); ok {
		if blocks, ok := m["blocks"].([]any); ok {
			m["blocks"] = dropOutlineMark(blocks)
		}
	}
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
		tgt[0] = filepath.Join(stage, filepath.FromSlash(strings.TrimPrefix(src, "/")))
	})
	if len(bad) > 0 {
		return &exitErr{code: 1, msg: "the doc has errors", findings: []rules.Finding{{Rule: rules.UnsafeCode, File: assemble.Manuscript,
			Message: fmt.Sprintf("an image target %q is not an image of a declared alias; nothing was written", bad[0])}}}
	}
	b, err := assemble.Marshal(doc)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(j.work, "doc-"+format+".json"), b, 0o644); err != nil {
		return err
	}
	args := []string{"--from", "json", "--to", format, "--standalone", "--resource-path", stage,
		"--metadata", "pagetitle=" + j.res.Layers.Manuscript.Title}
	if showTitle {
		args = append(args, "--metadata", "title="+j.res.Layers.Manuscript.Title)
	}
	if format != "html" {
		args = append(args, outlineArgs(p.Text)...)
	}
	switch format {
	case "html":
		args = append(args, "--css", filepath.Join(j.themeDir, "style.css"))
		if css := j.colorsCSS(); css != "" {
			path := filepath.Join(j.work, "colors.css")
			if err := os.WriteFile(path, []byte(css), 0o644); err != nil {
				return err
			}
			args = append(args, "--css", path)
		}
		// one column holds the whole page: the title block, the contents and the body
		before, after := filepath.Join(j.work, "doc-before.html"), filepath.Join(j.work, "doc-after.html")
		if err := os.WriteFile(before, []byte("<main id=\"doc\">\n"), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(after, []byte("</main>\n"), 0o644); err != nil {
			return err
		}
		args = append(args, "--include-before-body", before, "--include-after-body", after, "--embed-resources")
	case "docx", "pptx":
		args = append(args, "--reference-doc", filepath.Join(j.themeDir, "reference."+format))
	}
	args = append(args, "-o", dest, filepath.Join(j.work, "doc-"+format+".json"))
	if _, stderr, err := tools.Run(j.pandoc, args, stage, j.s.c.Env, nil); err != nil {
		return fmt.Errorf("pandoc failed: %v\n%s", err, strings.TrimSpace(string(stderr)))
	}
	return nil
}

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
	// only a theme whose style sheet draws the bars gets them (program and card draw none)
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
// an empty span with the id docsmith-todo) into a Div of class todo with the custom style Todo, so the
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
	if sa, _ := sc[0].([]any); len(sa) == 0 || sa[0] != "docsmith-todo" {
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
