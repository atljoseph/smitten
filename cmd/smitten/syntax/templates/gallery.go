package templates

import (
	"path/filepath"

	"smitten/cmd/smitten/gallery"
	"smitten/internal/cli"
	"smitten/internal/session"
	"smitten/internal/typsttemplates"
)

// GalleryFlags is the flag table of syntax templates gallery.
var GalleryFlags = []cli.Flag{{Name: "out", Type: "string", Default: "", Text: session.GalleryOut}}

// tile is one template.
type tile struct {
	Name, Kind, Source string
	gallery.Picture
}

// RunGallery makes a PDF with every page of every template and prints its path.
func RunGallery(args []string, c cli.IO) int {
	const cmd = "syntax templates gallery"
	fs := cli.NewFlagSet(cmd, GalleryFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) > 0 {
		c.Errf("%s: takes no arguments, got %q", cmd, pos)
		return 2
	}
	dest, code := session.GalleryFile(c, cmd, fs.Lookup("out").Value.String(), "gallery-templates.pdf")
	if code != 0 {
		return code
	}
	m, err := gallery.Open(c)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	defer m.Close()
	all := typsttemplates.List()
	tiles := make([]tile, len(all))
	err = gallery.Each(len(all), func(i int) error {
		t := all[i]
		tiles[i] = tile{Name: t.Name, Kind: t.Kind, Source: t.Source}
		text, _ := typsttemplates.Get(t.Name)
		set := t.Settings()
		set["title"] = t.Name
		files, err := m.Export(filepath.Join(m.Dir, t.Name), gallery.Doc{Text: text, Settings: set}, "pdf")
		if err == nil {
			tiles[i].Picture, err = m.Picture(files[0])
		}
		return err
	})
	if err == nil {
		err = m.Page(galleryPage, tiles, dest)
	}
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 1
	}
	c.Outf("%s", dest)
	return 0
}

const galleryPage = gallery.Setup + `#set document(title: "smitten templates gallery")
= Templates
Every page of each template, as it is before you fill it in.
#for t in items {
  block(breakable: false, width: 100%, above: 1.8em, {
    heading(level: 3, t.Name)
    grid(columns: (1fr, 2.4fr), column-gutter: 0.3in,
      {
        code("smitten docs new <doc> --as v1 --template " + t.Name, "sh")
        if t.Source != "smitten" [From #link(t.Source)[Typst Universe].]
      },
      pages(t.File, t.Pages))
  })
}
`
