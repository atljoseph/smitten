package settings

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"smitten/internal/fonts"
	"smitten/internal/names"
)

// Settings is the cascade's result: single values from the most local level that sets them,
// object keys replaced one by one.
type Settings struct {
	Theme   string
	OutDir  string
	Page    Page
	Colors  Colors
	Text    TextStyle
	QR      QR
	Image   Image
	Links   map[string]string
	Formats map[string]map[string]any
	Web     Web
	// Iterator is the iterator role iterate edits as; "" when none is named.
	Iterator string
	// ReviewerDispositionDefault is the temper of the reviewers whose own file sets none; "" when no level sets one.
	ReviewerDispositionDefault string
}

// Merge runs the cascade over layers given from the least local to the most local.
func Merge(layers ...*Layer) Settings {
	s := Settings{Formats: map[string]map[string]any{}}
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
		if l.ReviewerDispositionDefault != nil {
			s.ReviewerDispositionDefault = *l.ReviewerDispositionDefault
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
		if t := l.Text; t != nil {
			for _, k := range []struct{ to, from **string }{{&s.Text.Font, &t.Font}, {&s.Text.Size, &t.Size}, {&s.Text.H1, &t.H1}, {&s.Text.H2, &t.H2}, {&s.Text.H3, &t.H3}} {
				if *k.from != nil {
					*k.to = *k.from
				}
			}
			if t.Font != nil { // an easy name, such as smit-modern, stands for a font's own
				f := fonts.Family(*t.Font)
				s.Text.Font = &f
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
			if v == nil { // false turns off what a less local level names
				delete(s.Formats, k)
				continue
			}
			cur := map[string]any{} // the key is replaced whole: less local keys are dropped
			for kk, vv := range v {
				cur[kk] = vv
			}
			s.Formats[k] = cur
		}
		if l.Web != nil && l.Web.Robots != nil {
			s.Web.Robots = l.Web.Robots
		}
	}
	return s
}

// PageFor is the page object for one format: the format's own "page" when its entry has one,
// which replaces the top-level page whole, else the top-level page. A formats entry is itself
// replaced whole at each level, so a more local "formats.html" without a page drops the page a
// less local one had. Only the formats PageFormat names carry one (vet refuses it for the rest).
func (s Settings) PageFor(format string) Page {
	options := s.Formats[format]
	if TypstFormat(format) {
		options = s.OptionsFor(format)
	}
	if _, has := options["page"]; has {
		if p, err := FormatPage(options); err == nil {
			return p
		}
	}
	return s.Page
}

// HTMLFolder says whether the html export links to its pictures in the folder it shares with md and
// adoc, and does not hold them.
func (s Settings) HTMLFolder() bool {
	on, _ := s.Formats["html"]["folder"].(bool)
	return on
}

// A format is the kind of file and then, for a booklet, the way its pages go on the sheet: pdf-booklet.
//
// PDFBooklet prints a doc as a small book: half-size pages, two on each side of a full sheet, in the order
// the folded stack needs. PDFBookletSeq shows that book lying open: the same pages, two side by side, in the
// order a reader turns them, to look at and not to fold. PNGBooklet and PNGBookletSeq are the sheets of those
// two as pictures, one file for each side, so a person can look before printing.
const (
	PDFBooklet    = "pdf-booklet"
	PDFBookletSeq = "pdf-booklet-seq"
	PNGBooklet    = "png-booklet"
	PNGBookletSeq = "png-booklet-seq"
)

// BookletPages says whether the format is laid out on the pages of the folded booklet.
func BookletPages(format string) bool { return layout(format) != "" }

// layout is the part of a format after the kind of file: booklet, booklet-seq or "".
func layout(format string) string {
	_, l, _ := strings.Cut(format, "-")
	return l
}

// PageFiles is the ending of the files of a format that writes one for each page, in an ExportFolder: png
// or svg. It is "" for a format that is one file.
func PageFiles(format string) string {
	if kind, _, _ := strings.Cut(format, "-"); kind == "png" || kind == "svg" {
		return kind
	}
	return ""
}

// FormatOrder is every format export makes, in export order. A format's name is the extension of its
// file, but for the booklets: see ExportFile and PageFiles.
var FormatOrder = []string{"pdf", PDFBooklet, PDFBookletSeq, "png", PNGBooklet, PNGBookletSeq, "svg", "html", "pptx", "epub", "md", "adoc", "txt"}

// ValidFormat reports whether name is one of FormatOrder.
func ValidFormat(name string) bool { return slices.Contains(FormatOrder, name) }

// WhyNoFormat is what to add after saying that name is not a format, or "": a Word file can be brought
// in, so a person may expect to get one out.
func WhyNoFormat(name string) string {
	if name == "docx" {
		return ". smitten brings Word files in but does not make them"
	}
	return ""
}

// PageFormat reports whether the format draws the page header and footer: the ones Typst makes and html do.
func PageFormat(name string) bool { return typstFormats[name] || name == "html" }

// TypstFormat reports whether Typst makes the format; Pandoc makes the others.
func TypstFormat(name string) bool { return typstFormats[name] }

var typstFormats = map[string]bool{"pdf": true, PDFBooklet: true, PDFBookletSeq: true, "png": true, PNGBooklet: true, PNGBookletSeq: true, "svg": true}

// halfPaper is the paper that is half of another: two of them side by side fill the sheet with
// nothing to cut.
var halfPaper = map[string]string{"us-letter": "us-digest", "a4": "a5"}

// OptionsFor is the options a Typst format is made with. Every one starts from the pdf's, listed or
// not (see CanExport), and its own win, so the pages are the same size in each. A booklet
// lays them out on half of the pdf's paper. PDFBookletSeq takes the booklet's under its own, so it shows its pages, and the pictures
// of each take its options the same way.
func (s Settings) OptionsFor(format string) map[string]any {
	own := s.Formats[format]
	if format == "pdf" {
		return own
	}
	if !BookletPages(format) {
		out := map[string]any{}
		maps.Copy(out, s.Formats["pdf"])
		maps.Copy(out, own)
		return out
	}
	out := map[string]any{"papersize": DefaultPaper}
	maps.Copy(out, s.Formats["pdf"])
	if paper, _ := out["papersize"].(string); halfPaper[paper] != "" {
		out["papersize"] = halfPaper[paper]
	}
	maps.Copy(out, s.Formats[PDFBooklet])
	maps.Copy(out, s.Formats["pdf-"+layout(format)])
	maps.Copy(out, own)
	return out
}

// Sheets is the papers a finished pdf can be put on, with the width and height of each in points.
var Sheets = map[string][2]float64{
	"us-letter": {612, 792}, "us-legal": {612, 1008}, "us-tabloid": {792, 1224}, "us-digest": {396, 612},
	"a3": {841.89, 1190.55}, "a4": {595.28, 841.89}, "a5": {419.53, 595.28},
}

// SheetChoice is every name in Sheets as prose.
func SheetChoice() string {
	names := slices.Sorted(maps.Keys(Sheets))
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " or " + names[last]
}

// PageShape is the size of a page of paper once it has grown, in width or in height, to the shape of the
// sheet it goes on, so that made larger or smaller it fills the sheet. It is false when there is nothing
// to grow, or when the size of either is not known.
func PageShape(paper, sheet string) ([2]float64, bool) {
	p, ok := Sheets[paper]
	s, known := Sheets[sheet]
	if !ok || !known {
		return p, false
	}
	k := s[0] / s[1]
	grown := [2]float64{max(p[0], p[1]*k), max(p[1], p[0]/k)}
	return grown, grown[0]-p[0] > 2 || grown[1]-p[1] > 2 // a5 and a4 are one shape, but for rounding
}

// DefaultPaper is the paper of a Typst format when no level sets papersize.
const DefaultPaper = "us-letter"

// FormatChoice is every format as prose: "pdf, png, ... or txt".
func FormatChoice() string {
	last := len(FormatOrder) - 1
	return strings.Join(FormatOrder[:last], ", ") + " or " + FormatOrder[last]
}

// CanExport reports whether the doc can be asked for the format: it lists it, or lists pdf and the
// format is the pdf's pages in another form, png or a booklet.
func (s Settings) CanExport(format string) bool {
	_, listed := s.Formats[format]
	_, pdf := s.Formats["pdf"]
	return listed || pdf && (format == "png" || BookletPages(format))
}

// FormatNames returns the formats the cascade names, in export order.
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

// ListDocs returns the docs in a workspace: folders of srcDir holding doc.smit.json, found
// by the marker and never by name. A folder starting with a dot is never a doc.
func ListDocs(ws string) []string { return listMarked(SrcDir(ws), "doc.smit.json") }

// ListVersions returns the versions in a doc: folders holding manuscript.smit.json.
func ListVersions(docDir string) []string { return listMarked(docDir, "manuscript.smit.json") }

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

// ThemeFile is the file a theme must hold for a format: the Typst template for pdf, png, svg and
// the booklets, the reference document for pptx, the style sheet for html and epub. md, adoc and
// txt carry no look, so they need no file and it is "".
func ThemeFile(format string) string {
	return map[string]string{"pdf": "template.typ", PDFBooklet: "template.typ", PDFBookletSeq: "template.typ", "png": "template.typ", PNGBooklet: "template.typ", PNGBookletSeq: "template.typ", "svg": "template.typ",
		"pptx": "reference.pptx", "html": "style.css", "epub": "style.css"}[format]
}

// ThemeFormats lists the formats the theme folder dir can make, in export order: a format is
// there when it needs no theme file or the folder holds the one ThemeFile names for it. It is the
// one rule for "which formats does this theme make": export refuses a format the theme lacks a
// file for, and themes list, preview and the themes page all report this list.
func ThemeFormats(dir string) []string {
	out := []string{}
	for _, f := range FormatOrder {
		if BookletPages(f) {
			continue // it also needs pages that take the paper size, which no file shows
		}
		if ThemeFile(f) == "" {
			out = append(out, f)
		} else if st, err := os.Stat(filepath.Join(dir, ThemeFile(f))); err == nil && !st.IsDir() {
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
