package export

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// exportDate is the export date as YYYY-MM-DD, in UTC when SOURCE_DATE_EPOCH is set and in
// the machine's local time otherwise.
func (s *session) exportDate() string {
	d, ok := s.c.Today()
	if !ok && !s.warnedEpoch {
		s.warnedEpoch = true
		s.c.Errf("warning: SOURCE_DATE_EPOCH %q is not a whole number of seconds; {date} uses the local date", s.c.Getenv("SOURCE_DATE_EPOCH"))
	}
	return d
}

// date is {date}: the manuscript's "date" when it sets one, else the export date.
func (j *job) date() string {
	if d := j.res.Layers.Manuscript.Date; d != nil {
		return *d
	}
	return j.s.exportDate()
}

// pageText fills {date} as plain text, leaving {title}, {version}, {section}, {page},
// {pages}, {top}, {prev}, {next} and {toc} for the template.
func (j *job) pageText(t string) string {
	return strings.NewReplacer("{date}", j.date()).Replace(t)
}

// pageValue is a header or footer for the theme: a string, or a list of strings for the
// left, center and right parts.
func (j *job) pageValue(t *settings.Text) any {
	if t.Parts == nil {
		return j.pageText(t.Value)
	}
	parts := make([]any, 0, len(t.Parts))
	for _, p := range t.Parts {
		parts = append(parts, j.pageText(p))
	}
	return parts
}

// themeSettings is _smitten/settings.json, the one argument of the theme's conf function.
func (j *job) themeSettings(format string) map[string]any {
	st := j.res.Settings
	options, page := st.OptionsFor(format), st.PageFor(format)
	m := map[string]any{
		"title":   j.res.Layers.Manuscript.Title,
		"version": j.res.Version,
		"date":    j.date(),
		"lang":    "en",
		"paper":   settings.DefaultPaper,
		"skip":    []any{},
	}
	if v, ok := options["lang"].(string); ok && v != "" {
		m["lang"] = v
	}
	if v, ok := options["papersize"].(string); ok && v != "" {
		m["paper"] = v
	}
	if !settings.BookletPages(format) {
		if size, ok := settings.PageShape(m["paper"].(string), j.sheet()); ok {
			m["width"], m["height"] = size[0], size[1]
		}
	}
	if page.Header != nil && !page.Header.Off {
		m["header"] = j.pageValue(page.Header)
	}
	if page.Footer != nil && !page.Footer.Off {
		m["footer"] = j.pageValue(page.Footer)
	}
	if page.Skip != nil {
		skip := make([]any, 0, len(*page.Skip))
		for _, s := range *page.Skip {
			skip = append(skip, s)
		}
		m["skip"] = skip
	}
	colors := map[string]any{}
	for k, v := range map[string]*string{"accent": st.Colors.Accent, "tableHeader": st.Colors.TableHeader, "tableHeaderText": st.Colors.TableHeaderText,
		"tableRule": st.Colors.TableRule, "note": st.Colors.Note, "codeFill": st.Colors.CodeFill} {
		if v != nil {
			colors[k] = *v
		}
	}
	if len(st.Colors.Named) > 0 {
		named := map[string]any{}
		for k, v := range st.Colors.Named {
			named[k] = v
		}
		colors["named"] = named
	}
	if len(colors) > 0 {
		m["colors"] = colors
	}
	text := map[string]any{}
	if st.Text.Font != nil {
		text["font"] = *st.Text.Font
	}
	for _, s := range st.Text.Sizes() {
		if s.Value != nil {
			text[s.Key] = *s.Value
		}
	}
	if len(text) > 0 {
		m["text"] = text
	}
	authors := make([]any, 0)
	for _, a := range j.res.Layers.Manuscript.Authors {
		authors = append(authors, a)
	}
	m["authors"] = authors
	return m
}

// pagePPI is how many pixels an inch of a page has in a png export, unless --ppi says another number.
const pagePPI = 144

// makeTypst compiles the stage folder for a format Typst makes. For pdf, booklet and booklet-seq, dest is the file;
// for png and svg it is a folder that gets one file per page, named <doc>-<version>-<page>.<ext>.
func (j *job) makeTypst(p *assemble.Prepared, format, dest string) ([]string, error) {
	stage, err := j.stage(p, format)
	if err != nil {
		return nil, err
	}
	args := []string{"compile", "--root", "."}
	args = append(args, tools.FontArgs(j.fontDirs)...)
	switch format {
	case "pdf", settings.Booklet, settings.BookletSeq:
		if settings.BookletPages(format) {
			args = append(args, bookletArgs...)
		}
		args = append(args, "_main.typ", "out.pdf")
	case "png":
		args = append(args, "--format", "png", "--ppi", strconv.Itoa(cmp.Or(j.s.o.ppi, pagePPI)), "_main.typ", "out-{0p}.png")
	default:
		args = append(args, "--format", "svg", "_main.typ", "out-{0p}.svg")
	}
	if _, stderr, err := tools.Run(j.typst, args, stage, j.s.c.Env, nil); err != nil {
		return nil, fmt.Errorf("typst failed: %v\n%s", err, j.typstError(stage, p, string(stderr)))
	}
	switch format {
	case "pdf":
		return nil, j.finishPDF(stage, "out.pdf", dest)
	case settings.Booklet:
		return nil, j.fold(stage, "out.pdf", dest, format, bookletSides)
	case settings.BookletSeq:
		return nil, j.fold(stage, "out.pdf", dest, format, bookletPairs)
	}
	pages, _ := filepath.Glob(filepath.Join(stage, "out-*."+format))
	sort.Strings(pages) // {0p} pads the page numbers to one width, so byte order is page order
	var moved []string
	for i, pg := range pages {
		to := filepath.Join(dest, fmt.Sprintf("%s-%d.%s", settings.ExportName(j.res.Doc, j.res.Version), i+1, format))
		if err := moveFile(pg, to); err != nil {
			return moved, err
		}
		moved = append(moved, to)
	}
	return moved, nil
}

// moveFile renames from to to, and copies when they sit on different volumes.
func moveFile(from, to string) error {
	if err := os.Rename(from, to); err == nil {
		return nil
	}
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, b, 0o644)
}

// envWithPath returns env with dir put first on PATH.
func envWithPath(env []string, dir string) []string {
	out := make([]string, 0, len(env)+1)
	found := false
	for _, e := range env {
		k, v, ok := strings.Cut(e, "=")
		if ok && !found && (k == "PATH" || (runtime.GOOS == "windows" && strings.EqualFold(k, "PATH"))) {
			out = append(out, k+"="+dir+string(os.PathListSeparator)+v)
			found = true
			continue
		}
		out = append(out, e)
	}
	if !found {
		out = append(out, "PATH="+dir)
	}
	return out
}
