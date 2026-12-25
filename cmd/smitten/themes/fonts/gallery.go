// Package fonts is the themes fonts gallery command: one PDF that shows every font that is there to use.
package fonts

import (
	"io"
	"slices"
	"strings"

	"smitten/cmd/smitten/gallery"
	"smitten/cmd/smitten/install"
	"smitten/internal/cli"
	"smitten/internal/fonts"
	"smitten/internal/themeinfo"
	"smitten/internal/tools"
)

// GalleryFlags is the flag table.
var GalleryFlags = append([]cli.Flag{
	{Name: "download", Type: "bool", Default: "false", Text: "first download the fonts of the basic set and the extra fonts that are not there yet, into your own fonts folder"},
}, gallery.Flags("fonts, those of its fonts/ folder,")...)

// sample is one font, as the page reads it.
type sample struct{ Group, Name, Family, Use string }

// RunGallery makes the PDF and prints its path. It downloads fonts only with --download; when one does not
// come, the PDF shows the others and the code is 1.
func RunGallery(args []string, c cli.IO) int {
	const cmd = "themes fonts gallery"
	fs := cli.NewFlagSet(cmd, GalleryFlags)
	s, ws, dest, code := gallery.Start(cmd, "gallery-fonts.pdf", fs, args, c)
	if code != 0 {
		return code
	}
	m, err := gallery.Open(c)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	defer m.Close()
	list, missing := samples(themeinfo.NewFinder(s.Home, ws))
	if len(missing) > 0 {
		if fs.Lookup("download").Value.String() == "true" {
			get := c
			get.Stdout = io.Discard // only the PDF's path goes there
			code = install.RunFonts(append(missing, "--config", fs.Lookup("config").Value.String()), get)
			list, _ = samples(themeinfo.NewFinder(s.Home, ws))
		} else {
			c.Errf("note: %d of smitten's %d fonts are not downloaded, so they are not in it: %s. --download gets them first.", len(missing), len(fonts.Set)+len(fonts.Extra), strings.Join(missing, ", "))
		}
	}
	// without the computer's own fonts, a missing one can never be shown in another font by mistake
	a := append([]string{"--ignore-system-fonts"}, tools.FontArgs(s.Home.FontDirs(ws))...)
	if err := m.Page(galleryPage, list, dest, a...); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 1
	}
	c.Outf("%s", dest)
	return code
}

// samples are the fonts in the order of the page: the workspace's, the basic set, the extra ones, any
// other the user downloaded, and those inside Typst. missing names those of the two lists that are not there.
func samples(f *themeinfo.Finder) (out []sample, missing []string) {
	listed := map[string]bool{}
	add := func(group, name, family, use string) {
		k := strings.ToLower(family)
		if listed[k] {
			return
		}
		listed[k] = true
		if !slices.Contains([]string{themeinfo.InWorkspace, themeinfo.InSmitten, themeinfo.InTypst}, f.Where(family)) {
			missing = append(missing, name)
			return
		}
		out = append(out, sample{Group: group, Name: name, Family: family, Use: use})
	}
	for _, n := range f.Families(themeinfo.InWorkspace) {
		add("The workspace's own", n, n, "")
	}
	for _, x := range fonts.Set {
		add("The basic set", x.Name, x.Family, x.Use)
	}
	for _, x := range fonts.Extra {
		add("The extra fonts", x.Family, x.Family, x.Use)
	}
	for _, n := range f.Families(themeinfo.InSmitten) {
		add("Your other fonts", n, n, "")
	}
	for _, n := range f.Families(themeinfo.InTypst) {
		add("Always there", n, n, "")
	}
	return out, missing
}

const galleryPage = gallery.Setup + `#set document(title: "smitten fonts gallery")
#let fonts = items
= Fonts
The setting on the left goes in a settings file.
#for (i, f) in fonts.enumerate() {
  block(breakable: false, width: 100%, above: 1.6em, {
    group(i, f.Group)
    grid(columns: (1fr, 1.9fr), column-gutter: 0.3in,
      {
        heading(level: 3, f.Family)
        if f.Use != "" [For #f.Use.]
        code("\"text\": {\"font\": \"" + f.Name + "\"}", "json")
      },
      block(width: 100%, stroke: 0.6pt + gray, inset: 10pt, {
        set text(font: f.Family, size: 11pt)
        text(size: 20pt, weight: "bold")[Chili Recipe Book]
        parbreak()
        [Add the garlic and turkey. Cook for about 7 minutes, until the turkey reaches 165 degrees Fahrenheit. *Bold: Season to taste.* _Italic: Season to taste._]
        parbreak()
        text(size: 9pt)[ABCDEFGHIJKLMNOPQRSTUVWXYZ abcdefghijklmnopqrstuvwxyz 0123456789 & ? ! \$]
      }))
  })
}
`
