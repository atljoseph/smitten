// Package gallery is the themes gallery command: one PDF that shows the same text in every theme.
package gallery

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"smitten/cmd/smitten/gallery"
	"smitten/internal/cli"
	"smitten/internal/settings"
	"smitten/starters"
)

// Flags is the flag table.
var Flags = gallery.Flags("themes")

// parts are the sample, a recipe card of the examples, cut where a theme that folds or shows slides
// wants a new panel.
var parts = []string{
	`= Turkey chili
#emph[A lean chili with ground turkey and smoked paprika.]
`, `
#table(
  columns: (1fr, 1fr, 1fr),
  table.header([*Prep*], [*Cook*], [*Serves*]),
  [10 minutes], [45 minutes], [6],
)
`, `
== You need

- 1 tablespoon oil
- 1 onion, chopped
- 1 red bell pepper, chopped
- 3 cloves garlic, minced
- 1 pound ground turkey
- 2 tablespoons chili powder
`, `- 1 teaspoon smoked paprika
- 1 teaspoon ground cumin
- 1 can (28 ounces) crushed tomatoes
- 2 cans (15 ounces each) pinto beans, drained and rinsed
- 1 cup chicken stock
- salt and black pepper
`, `
== Steps

+ Heat the oil in a pot over medium heat. Cook the onion and bell pepper for 6 minutes.
+ Add the garlic and turkey. Cook for about 7 minutes, until the turkey reaches 165 degrees Fahrenheit.
+ Stir in the spices for 1 minute.
+ Add the tomatoes, beans and stock. Bring to a boil over medium-high heat.
+ Lower the heat to medium-low and simmer for 25 minutes, until thick. Season to taste.
`, `
== Tips

- Turkey is lean, so keep the oil.
- Ground turkey is done at 165 degrees Fahrenheit.
`}

// cuts are the ways to cut the sample, each a list of the parts a new page comes before. A theme says in an
// error when it wants another number of pages, so the first that exports is the one shown: whole, a cover with
// an inside and a back, a page for each part, then the four panels of a folded sheet.
var cuts = [][]int{{}, {2, 5}, {1, 2, 3, 4, 5}, {2, 4, 5}}

func sample(cut []int) string {
	var b strings.Builder
	for i, p := range parts {
		if slices.Contains(cut, i) {
			b.WriteString("\n#pagebreak()\n")
		}
		b.WriteString(p)
	}
	return b.String()
}

// tile is one theme. Problem says why it has no picture.
type tile struct {
	Group, Name, Makes, Problem string
	gallery.Picture
	dir string
}

// Run makes the PDF and prints its path.
func Run(args []string, c cli.IO) int {
	const cmd = "themes gallery"
	s, ws, dest, code := gallery.Start(cmd, "gallery-themes.pdf", cli.NewFlagSet(cmd, Flags), args, c)
	if code != 0 {
		return code
	}
	builtIn, looked := s.Home.FindItem("themes")
	if builtIn == "" {
		c.Errf("%s: the themes folder was not found. Looked in: %s", cmd, strings.Join(looked, "; "))
		return 2
	}
	var tiles []tile
	if ws != "" {
		tiles = themesIn("The workspace's own", settings.Join(ws, settings.LoadDirs(ws).Of(starters.Themes)))
	}
	own := len(tiles)
	tiles = append(tiles, themesIn("Built in", builtIn)...)
	m, err := gallery.Open(c)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	defer m.Close()
	if ws != "" { // its own themes can use its own fonts, and the user's
		err = m.Fonts(s.Home.FontDirs(ws))
	}
	if err == nil {
		err = gallery.Each(len(tiles), func(i int) error { return show(m, &tiles[i], i < own) })
	}
	if err == nil {
		err = m.Page(page, tiles, dest)
	}
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 1
	}
	c.Outf("%s", dest)
	return 0
}

// show exports the sample in one theme. A theme that does not work does not stop the others.
func show(m *gallery.Maker, t *tile, own bool) error {
	work := filepath.Join(m.Dir, "built-in", t.Name)
	if own {
		work = filepath.Join(m.Dir, "own", t.Name)
		if err := os.CopyFS(filepath.Join(work, settings.DefaultDirs.Themes, t.Name), os.DirFS(t.dir)); err != nil {
			return err
		}
	}
	for _, cut := range cuts {
		files, err := m.Export(work, gallery.Doc{Text: sample(cut), Settings: map[string]any{
			"title": "Turkey chili", "theme": t.Name, "formats": map[string]any{"pdf": map[string]any{}}}}, "pdf")
		if err == nil {
			t.Problem = ""
			t.Picture, err = m.Picture(files[0])
			return err
		}
		if t.Problem == "" {
			t.Problem = err.Error()
		}
	}
	return nil
}

// themesIn are the themes of a folder that make a PDF, by name.
func themesIn(group, dir string) []tile {
	var out []tile
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		d := filepath.Join(dir, e.Name())
		if makes := settings.ThemeFormats(d); e.IsDir() && !strings.HasPrefix(e.Name(), ".") && slices.Contains(makes, "pdf") {
			out = append(out, tile{Group: group, Name: e.Name(), Makes: strings.Join(makes, ", "), dir: d})
		}
	}
	return out
}

const page = gallery.Setup + `#set document(title: "smitten themes gallery")
= Themes
The same text in each theme. The setting goes in a settings file.
#for (i, t) in items.enumerate() {
  block(breakable: false, width: 100%, above: 1.8em, {
    group(i, t.Group)
    heading(level: 3, t.Name)
    grid(columns: (1fr, 2.4fr), column-gutter: 0.3in,
      {
        code("\"theme\": \"" + t.Name + "\"", "json")
        [Makes #t.Makes.]
      },
      if t.Problem != "" { block(width: 100%, stroke: 0.6pt + gray, inset: 10pt)[This theme did not work: #text(size: 8pt, raw(t.Problem))] } else { pages(t.File, t.Pages) })
  })
}
`
