package syntax

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"smitten/cmd/smitten/gallery"
	"smitten/internal/cli"
	"smitten/internal/reference"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/snippets"
)

// GalleryFlags is the flag table of syntax gallery.
var GalleryFlags = []cli.Flag{{Name: "out", Type: "string", Default: "", Text: session.GalleryOut}}

// renderer makes files from entries: a plain Typst snippet with Typst alone, and an example of what
// smitten adds with smitten's own export.
type renderer struct {
	*gallery.Maker
	c cli.IO
}

func newRenderer(c cli.IO) (*renderer, error) {
	m, err := gallery.Open(c)
	return &renderer{m, c}, err
}

// render makes one entry as a pdf, or as png files, one a page, and gives their paths in page order.
func (r *renderer) render(e entry, format string) ([]string, error) {
	dir := filepath.Join(r.Dir, e.Branch+"-"+e.Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	if e.Branch == snippets.Smitten {
		return r.example(e.Name, dir, format)
	}
	s, _ := snippets.Get(e.Name)
	page := "#set page(width: 4.4in, height: auto, margin: 10pt)\n"
	if s.FullPage {
		page = "#set page(paper: \"a5\")\n"
	}
	in := filepath.Join(dir, "in.typ")
	// a page break at the end is for the text that follows, and here none does
	if err := os.WriteFile(in, []byte(page+strings.TrimSuffix(snippets.Text(e.Name), "#pagebreak()\n")), 0o644); err != nil {
		return nil, err
	}
	if err := r.Compile(in, filepath.Join(dir, "page"+map[string]string{"pdf": ".pdf", "png": "-{0p}.png"}[format])); err != nil {
		return nil, fmt.Errorf("%s: %w", e.Name, err)
	}
	return gallery.Made(dir, format)
}

// example exports one use of a thing smitten adds from a workspace of its own.
func (r *renderer) example(name, dir, format string) ([]string, error) {
	i := slices.IndexFunc(snippets.Examples, func(x snippets.Example) bool { return x.Name == name })
	if i < 0 {
		return nil, fmt.Errorf("%s has no example", name)
	}
	x := snippets.Examples[i]
	paper := "a6"
	if x.Landscape || x.Booklet {
		paper = "a5"
	}
	ms := map[string]any{"title": "Example", "assets": []any{map[string]string{"alias": "local", "path": "assets"}},
		"page": map[string]any{"header": false, "footer": false}, "formats": map[string]any{"pdf": map[string]string{"papersize": paper}, "png": map[string]string{"papersize": paper}}}
	if x.SettingsFile == "manuscript.smit.json" {
		if err := json.Unmarshal([]byte("{"+x.Settings+"}"), &ms); err != nil {
			return nil, err
		}
	}
	picture, data := snippets.Picture()
	as := format
	if x.Booklet { // two pages share the picture, so the words are larger
		as = settings.Booklet
		ms["text"] = map[string]string{"size": "30pt", "h1": "40pt"}
	}
	files, err := r.Export(dir, gallery.Doc{Text: snippets.ExampleText(name), Settings: ms, Files: map[string][]byte{
		"documents/example/v1/assets/" + picture:       data,
		"documents/example/v1/assets/assets.smit.json": []byte(snippets.PictureEntry()),
	}}, as)
	if err == nil && x.Booklet && format == "png" {
		files, err = r.sides(dir, files[0])
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return files, nil
}

// sides makes a png of each side of the booklet's sheet, since a booklet is only ever a PDF.
func (r *renderer) sides(dir, booklet string) ([]string, error) {
	b, err := os.ReadFile(booklet)
	if err != nil {
		return nil, err
	}
	const page = "#set page(width: auto, height: auto, margin: 0pt)\n#image(\"booklet.pdf\", page: 1)\n#pagebreak()\n#image(\"booklet.pdf\", page: 2)\n"
	dir = filepath.Join(dir, "sides")
	in := filepath.Join(dir, "in.typ")
	if err := gallery.Write(dir, map[string][]byte{"booklet.pdf": b, "in.typ": []byte(page)}); err != nil {
		return nil, err
	}
	if err := r.Compile(in, filepath.Join(dir, "side-{0p}.png")); err != nil {
		return nil, err
	}
	return gallery.Made(dir, "png")
}

// outDir is where the files go that no --out names.
func outDir(c cli.IO) (string, error) {
	dir := filepath.Join(session.TmpParent(c), session.GalleryDir)
	return dir, os.MkdirAll(dir, 0o755)
}

// RunTry renders one entry to PNG and prints the path of each page.
func RunTry(args []string, c cli.IO) int {
	const cmd = "syntax try"
	pos, err := cli.Parse(cli.NewFlagSet(cmd, nil), args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 1 {
		c.Errf("%s: name one entry; use %s <name> (see syntax list all)", cmd, cmd)
		return 2
	}
	all := reference.SyntaxEntries()
	i := slices.IndexFunc(all, func(e entry) bool { return e.Name == pos[0] })
	if i < 0 {
		c.Errf("%s: there is no %q; smitten syntax list all shows every name, and syntax find <words> searches", cmd, pos[0])
		return 2
	}
	r, err := newRenderer(c)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	defer r.Close()
	files, err := r.render(all[i], "png")
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 1
	}
	dir, err := outDir(c)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	for n, f := range files {
		name := all[i].Name
		if len(files) > 1 {
			name += "-" + strconv.Itoa(n+1)
		}
		b, err := os.ReadFile(f)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name+".png"), b, 0o644)
		}
		if err != nil {
			c.Errf("%s: %v", cmd, err)
			return 2
		}
		c.Outf("%s", filepath.Join(dir, name+".png"))
	}
	return 0
}

// RunGallery makes one PDF of a branch, or of both: the code at the left, what it gives at the right.
func RunGallery(args []string, c cli.IO) int {
	const cmd = "syntax gallery"
	fs := cli.NewFlagSet(cmd, GalleryFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	which := "all"
	if len(pos) == 1 {
		which = pos[0]
	}
	if len(pos) > 1 || which != "all" && branchSays[which] == "" {
		c.Errf("%s: use %s [typst|smitten|all] [--out <file.pdf>]", cmd, cmd)
		return 2
	}
	dest, code := session.GalleryFile(c, cmd, fs.Lookup("out").Value.String(), "gallery-"+which+".pdf")
	if code != 0 {
		return code
	}
	branch := which
	if which == "all" {
		branch = ""
	}
	r, err := newRenderer(c)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	defer r.Close()
	if err := r.gallery(pick(reference.SyntaxEntries(), branch, ""), dest); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 1
	}
	c.Outf("%s", dest)
	return 0
}

// tile is one entry of the gallery, as its page reads it.
type tile struct {
	Branch, Type, Name, Summary, Code, Settings, SettingsFile, Note string
	gallery.Picture
	Full    bool
	Booklet bool
	Options []snippets.Option
}

// gallery renders every entry on its own, since a set rule or a label of one would reach the next, and
// puts the results on the pages as pictures.
func (r *renderer) gallery(es []entry, dest string) error {
	tiles := make([]tile, len(es))
	if err := gallery.Each(len(es), func(i int) (err error) {
		tiles[i], err = r.tile(es[i])
		return err
	}); err != nil {
		return err
	}
	return r.Page(galleryPage, tiles, dest)
}

func (r *renderer) tile(e entry) (tile, error) {
	t := tile{Branch: e.Branch, Type: e.Type, Name: e.Name, Summary: e.Summary}
	if s, ok := snippets.Get(e.Name); ok {
		t.Code, t.Note, t.Full = snippets.Text(e.Name), s.Note, s.FullPage
	}
	for _, x := range snippets.Examples {
		if e.Branch == snippets.Smitten && x.Name == e.Name {
			t.Code, t.Settings, t.SettingsFile, t.Options = snippets.ExampleText(x.Name), x.Settings, x.SettingsFile, x.Options
			t.Booklet, t.Note = x.Booklet, x.Note
		}
	}
	files, err := r.render(e, "pdf")
	if err != nil {
		return t, err
	}
	t.Picture, err = r.Picture(files[0])
	return t, err
}

const galleryPage = `#set page(paper: "us-letter", flipped: true, margin: 0.55in, numbering: "1")
#set text(size: 10pt)
#set document(title: "smitten syntax gallery")
#show heading.where(level: 1): set text(size: 20pt)
#show heading.where(level: 2): set text(size: 14pt)
#let code(body, lang) = block(width: 100%, fill: luma(245), inset: 8pt, raw(body, lang: lang, block: true))
#show raw: set text(size: 7.5pt)
#let titles = (smitten: [What smitten adds], typst: [Plain Typst])
#let branch = state("branch", "")
#let tiles = json("data.json")
#for (i, t) in tiles.enumerate() {
  let last = if i == 0 { (Branch: "", Type: "") } else { tiles.at(i - 1) }
  if t.Branch != last.Branch {
    if i > 0 { pagebreak() }
    heading(level: 1, titles.at(t.Branch))
    [Code on the left, result on the right.]
  }
  // a smitten example has a page's margins around it: only the part with the example is shown
  // a booklet is shown as its whole printed sheet, one side under the other, with the fold drawn in
  let shot(p) = if t.Booklet {
    [#if p == 1 [Outside of the sheet] else [Inside of the sheet], with the fold in the middle]
    v(-0.6em)
    box(stroke: 0.6pt + gray, width: 72%, clip: true, {
      image(t.File, page: p, width: 100%)
      place(top + center, line(angle: 90deg, length: 100%, stroke: (paint: gray, thickness: 0.6pt, dash: "dashed")))
    })
  } else if t.Branch == "smitten" {
    box(stroke: 0.6pt + gray, width: 100%, height: 2.3in, clip: true, place(top + left, dy: if t.Name == "landscape" { -0.2in } else { -0.75in }, image(t.File, page: p, width: 4.8in, height: 4.8in * if t.Name == "landscape" { 148 / 210 } else { 148 / 105 })))
  } else { box(stroke: 0.6pt + gray, image(t.File, page: p, width: 100%, ..if t.Full { (height: 4in, fit: "contain") })) }
  block(breakable: false, width: 100%, above: 1.8em, {
    if t.Type != last.Type and t.Type != "" { heading(level: 2, upper(t.Type.first()) + t.Type.slice(1)) }
    heading(level: 3, t.Name)
    text(t.Summary)
    v(0.2em)
    grid(columns: (1fr, 1fr), column-gutter: 0.3in,
      {
        code(t.Code, "typst")
        if t.Settings != "" { [In #raw(t.SettingsFile):]; code(t.Settings, "json") }
        if t.Note != "" { text(size: 9pt, t.Note) }
        if t.Options != none {
          set text(size: 9pt)
          for o in t.Options { block(above: 0.6em, par(hanging-indent: 1em)[#raw(o.Name) #o.Text]) }
        }
      },
      grid(columns: (1fr,) * if t.Booklet { 1 } else { calc.min(t.Pages, 3) }, gutter: 6pt, ..range(1, t.Pages + 1).map(shot)))
  })
}
`
