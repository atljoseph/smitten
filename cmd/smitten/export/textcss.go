package export

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/fonts"
	"smitten/internal/themeinfo"
)

// noteFont says on stderr that the font of the text setting is not there, so another is used. It never
// stops an export.
func (j *job) noteFont() {
	font := j.res.Settings.Text.Font
	if font == nil || j.s.quiet {
		return
	}
	if find := themeinfo.NewFinder(j.s.home, j.s.ws); find.Where(*font) == themeinfo.NotFound {
		j.s.c.Errf("note: the font %q is not on this computer, so another font is used. To download it: %s", *font, fonts.GetCommand(*font))
	}
}

// textCSS is the text setting as a style sheet, and the font files it names. The files are copied to
// the work folder under plain names: for the html Pandoc puts them inside the page, and for the epub
// inside the book, in the folder beside the style sheet's. A font of Typst or of the computer has no
// file to carry, so the style sheet only names it. The values were checked when they were read.
func (j *job) textCSS(format string) (css string, files []string, err error) {
	t := j.res.Settings.Text
	var b strings.Builder
	if t.Font != nil {
		folder := "fonts/"
		if format == "epub" {
			folder = "../fonts/"
		}
		for i, f := range themeinfo.NewFinder(j.s.home, j.s.ws).Files(*t.Font) {
			ext := strings.ToLower(filepath.Ext(f.File))
			if ext != ".ttf" && ext != ".otf" { // a browser cannot read a collection
				continue
			}
			data, err := os.ReadFile(f.File)
			if err != nil {
				return "", nil, err
			}
			name := fmt.Sprintf("font-%d%s", i+1, ext)
			to := filepath.Join(j.work, "fonts", name)
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				return "", nil, err
			}
			if err := os.WriteFile(to, data, 0o644); err != nil {
				return "", nil, err
			}
			files = append(files, to)
			fmt.Fprintf(&b, "@font-face { font-family: %q; font-style: %s; font-weight: %d; src: url(%q); }\n", *t.Font, f.Style, f.Weight, folder+name)
		}
		last := "sans-serif"
		if n := strings.ToLower(*t.Font); strings.Contains(n, "serif") && !strings.Contains(n, "sans") {
			last = "serif"
		}
		fmt.Fprintf(&b, "body { font-family: %q, %s; }\n", *t.Font, last)
	}
	for _, s := range t.Sizes() {
		if s.Value == nil {
			continue
		}
		on := s.Key
		if on == "size" {
			on = "body"
		}
		fmt.Fprintf(&b, "%s { font-size: %s; }\n", on, *s.Value)
	}
	return b.String(), files, nil
}
