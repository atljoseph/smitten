package settings

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"docsmith/internal/names"
)

// Settings is the cascade's result: single values from the most local level that sets them,
// object keys replaced one by one.
type Settings struct {
	Theme   string
	OutDir  string
	Page    Page
	Colors  Colors
	QR      QR
	Image   Image
	Links   map[string]string
	Formats map[string]map[string]any
	Preview map[string]string
	// Iterator is the iterator role iterate edits as; "" when none is named.
	Iterator string
}

// Merge runs the cascade over layers given from the least local to the most local.
func Merge(layers ...*Layer) Settings {
	s := Settings{Formats: map[string]map[string]any{}, Preview: map[string]string{}}
	for _, l := range layers {
		if l == nil {
			continue
		}
		if l.Theme != nil {
			s.Theme = *l.Theme
		}
		if l.Iterator != nil {
			s.Iterator = *l.Iterator
		}
		if l.OutDir != nil {
			s.OutDir = *l.OutDir
		}
		if l.Page != nil {
			if l.Page.Header != nil {
				s.Page.Header = l.Page.Header
			}
			if l.Page.Footer != nil {
				s.Page.Footer = l.Page.Footer
			}
			if l.Page.Skip != nil {
				s.Page.Skip = l.Page.Skip
			}
		}
		if l.QR != nil && l.QR.Size != nil {
			s.QR.Size = l.QR.Size
		}
		if l.QR != nil && l.QR.CaptionSize != nil {
			s.QR.CaptionSize = l.QR.CaptionSize
		}
		if l.QR != nil && l.QR.CaptionWrap != nil {
			s.QR.CaptionWrap = l.QR.CaptionWrap
		}
		if l.QR != nil && l.QR.CaptionWidth != nil {
			s.QR.CaptionWidth = l.QR.CaptionWidth
		}
		if l.QR != nil && l.QR.CaptionAlign != nil {
			s.QR.CaptionAlign = l.QR.CaptionAlign
		}
		if l.Image != nil && l.Image.CaptionSize != nil {
			s.Image.CaptionSize = l.Image.CaptionSize
		}
		if l.Image != nil && l.Image.CaptionWrap != nil {
			s.Image.CaptionWrap = l.Image.CaptionWrap
		}
		if l.Image != nil && l.Image.CaptionWidth != nil {
			s.Image.CaptionWidth = l.Image.CaptionWidth
		}
		if l.Image != nil && l.Image.CaptionAlign != nil {
			s.Image.CaptionAlign = l.Image.CaptionAlign
		}
		if l.QR != nil && l.QR.LabelSize != nil {
			s.QR.LabelSize = l.QR.LabelSize
		}
		if l.QR != nil && l.QR.LabelWrap != nil {
			s.QR.LabelWrap = l.QR.LabelWrap
		}
		if l.QR != nil && l.QR.LabelWidth != nil {
			s.QR.LabelWidth = l.QR.LabelWidth
		}
		if l.QR != nil && l.QR.LabelAlign != nil {
			s.QR.LabelAlign = l.QR.LabelAlign
		}
		for k, v := range l.Links {
			if s.Links == nil {
				s.Links = map[string]string{}
			}
			s.Links[k] = v
		}
		if l.Image != nil && l.Image.Width != nil {
			s.Image.Width = l.Image.Width
		}
		if l.Colors != nil {
			if l.Colors.Accent != nil {
				s.Colors.Accent = l.Colors.Accent
			}
			if l.Colors.TableHeader != nil {
				s.Colors.TableHeader = l.Colors.TableHeader
			}
			if l.Colors.TableHeaderText != nil {
				s.Colors.TableHeaderText = l.Colors.TableHeaderText
			}
			if l.Colors.TableRule != nil {
				s.Colors.TableRule = l.Colors.TableRule
			}
			if l.Colors.Note != nil {
				s.Colors.Note = l.Colors.Note
			}
			if l.Colors.CodeFill != nil {
				s.Colors.CodeFill = l.Colors.CodeFill
			}
			for k, v := range l.Colors.Named {
				if s.Colors.Named == nil {
					s.Colors.Named = map[string]string{}
				}
				s.Colors.Named[k] = v
			}
		}
		for k, v := range l.Formats {
			cur := map[string]any{} // the key is replaced whole: less local keys are dropped
			for kk, vv := range v {
				cur[kk] = vv
			}
			s.Formats[k] = cur
		}
		for k, v := range l.Preview {
			s.Preview[k] = v
		}
	}
	return s
}

// PageFor is the page object for one format: the format's own "page" when its entry has one,
// which replaces the top-level page whole, else the top-level page. A formats entry is itself
// replaced whole at each level, so a more local "formats.html" without a page drops the page a
// less local one had. docx and pptx never carry one (vet refuses it).
func (s Settings) PageFor(format string) Page {
	if _, has := s.Formats[format]["page"]; has {
		if p, err := FormatPage(s.Formats[format]); err == nil {
			return p
		}
	}
	return s.Page
}

// FormatOrder is every format export makes, in export order.
var FormatOrder = []string{"pdf", "png", "svg", "html", "docx", "pptx"}

// FormatNames returns the formats the cascade names, in the order pdf, png, svg, html, docx, pptx.
func (s Settings) FormatNames() []string {
	var out []string
	for _, f := range FormatOrder {
		if _, ok := s.Formats[f]; ok {
			out = append(out, f)
		}
	}
	return out
}

// ExpandHome turns a leading ~ into the user's home folder, on every system.
func ExpandHome(home, p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		if home != "" {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// AbsFrom makes p absolute: ~ is expanded, and a relative path is read from dir.
func AbsFrom(home, dir, p string) string {
	p = ExpandHome(home, filepath.FromSlash(p))
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	return filepath.Clean(p)
}

// ListDocs returns the docs in a workspace: folders of srcDir holding doc.smith.json, found
// by the marker and never by name. A folder starting with a dot is never a doc.
func ListDocs(ws string) []string { return listMarked(SrcDir(ws), "doc.smith.json") }

// ListVersions returns the versions in a doc: folders holding manuscript.smith.json.
func ListVersions(docDir string) []string { return listMarked(docDir, "manuscript.smith.json") }

func listMarked(dir, marker string) []string {
	ents, _ := os.ReadDir(dir)
	var out []string
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if st, err := os.Stat(filepath.Join(dir, e.Name(), marker)); err == nil && !st.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// ThemeFile is the file a theme must hold for a format: the Typst template for pdf, png and
// svg, the reference document for docx and pptx, the style sheet for html.
func ThemeFile(format string) string {
	return map[string]string{"pdf": "template.typ", "png": "template.typ", "svg": "template.typ",
		"docx": "reference.docx", "pptx": "reference.pptx", "html": "style.css"}[format]
}

// ThemeFormats lists the formats the theme folder dir can make, in the order pdf, png, svg, html,
// docx, pptx: a format is there when the folder holds the file ThemeFile names for it. It is the
// one rule for "which formats does this theme make": export refuses a format the theme lacks a
// file for, and themes list, preview and the themes page all report this list.
func ThemeFormats(dir string) []string {
	out := []string{}
	for _, f := range FormatOrder {
		if st, err := os.Stat(filepath.Join(dir, ThemeFile(f))); err == nil && !st.IsDir() {
			out = append(out, f)
		}
	}
	return out
}

// ThemeDir finds the folder of a theme: the workspace's own (themesDir) first, else the built-in
// themes folder, so a workspace theme with a built-in's name replaces it. from is "workspace" or
// "built-in". The returned folder need not exist: a caller reports unknown-theme.
func ThemeDir(ws, builtIn, name string) (dir, from string) {
	if ws != "" && name != "" && filepath.IsLocal(name) && filepath.Base(name) == name {
		own := filepath.Join(Join(ws, LoadDirs(ws).Themes), name)
		if st, err := os.Stat(own); err == nil && st.IsDir() {
			return own, "workspace"
		}
	}
	return filepath.Join(builtIn, names.Current(names.KindThemes, name)), "built-in"
}

// WorkspaceThemeFile is the label findings use for a file of a workspace theme.
func WorkspaceThemeFile(ws, name, file string) string {
	return filepath.ToSlash(filepath.Join(LoadDirs(ws).Themes, name, file))
}
