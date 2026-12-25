// Package pagetext is themes headers gallery and themes footers gallery: they differ only in the kind.
package pagetext

import (
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"

	"smitten/cmd/smitten/gallery"
	"smitten/internal/cli"
	"smitten/internal/pagetext"
	"smitten/internal/settings"
)

// Flags is the flag table of both commands.
var Flags = gallery.Flags("headers or footers")

// sample has a contents page and a section before and after the one on its middle page, so every
// placeholder has something to become there.
const (
	sample = `= Turkey chili
#outline(title: [Table of Contents])
#pagebreak()
== You need
- 1 pound ground turkey
#pagebreak()
== Steps
+ Heat the oil in a pot over medium heat. Cook the onion and bell pepper for 6 minutes.
+ Add the garlic and turkey. Cook for about 7 minutes, until the turkey reaches 165 degrees Fahrenheit.
#pagebreak()
== Tips
- Turkey is lean, so keep the oil.
`
	middle = 3
	date   = "2026-12-24"
)

// tile is one header or footer. Code is the setting that uses it and Text what it holds.
type tile struct {
	Group, Name, Code, Text string
	gallery.Picture
}

// word is a placeholder, as the last table of the page reads it.
type word struct{ Name, Text string }

// Run makes the PDF of a kind and prints its path.
func Run(kind string, args []string, c cli.IO) int {
	cmd := "themes " + kind + " gallery"
	_, ws, dest, code := gallery.Start(cmd, "gallery-"+kind+".pdf", cli.NewFlagSet(cmd, Flags), args, c)
	if code != 0 {
		return code
	}
	var layer *settings.Layer
	if ws != "" {
		layer, _ = settings.Read(filepath.Join(ws, "work.smit.json"), settings.Workspace, "work.smit.json")
	}
	builtIn, own := settings.Templates(layer, kind)
	key := strings.TrimSuffix(kind, "s")
	all := append(own, builtIn...)
	tiles := make([]tile, len(all))
	m, err := gallery.Open(c)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	defer m.Close()
	err = gallery.Each(len(all), func(i int) error {
		t := all[i]
		tiles[i] = tile{Group: "Built in", Name: t.Name, Code: `"page": {"` + key + `": "` + t.Name + `"}`, Text: t.Compact()}
		if i < len(own) {
			tiles[i].Group = "The workspace's own"
		}
		// under a name of its own, so a workspace's cannot stand in for the built-in it replaces
		page := map[string]any{"header": false, "footer": false, key: "sample"}
		files, err := m.Export(filepath.Join(m.Dir, strconv.Itoa(i)), gallery.Doc{Text: sample,
			Settings: map[string]any{"title": "Turkey chili", "date": date, "page": page, "formats": map[string]any{"pdf": map[string]string{"papersize": "us-letter"}}},
			Work:     map[string]any{kind: map[string]json.RawMessage{"sample": json.RawMessage(t.Compact())}}}, "pdf")
		if err == nil {
			tiles[i].Picture, err = m.Picture(files[0])
		}
		return err
	})
	if err == nil {
		var words []word
		for _, p := range settings.Placeholders {
			words = append(words, word{"{" + p.Name + "}", p.Text})
		}
		err = m.Page(page, map[string]any{"kind": kind, "page": middle, "foot": kind == pagetext.Footers, "tiles": tiles, "words": words}, dest)
	}
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 1
	}
	c.Outf("%s", dest)
	return 0
}

const page = gallery.Setup + `#set document(title: "smitten " + items.kind + " gallery")
#let data = items
#let items = data.tiles
#let group(i, name) = if i == 0 or items.at(i - 1).Group != name { heading(level: 2, name) }
= #upper(data.kind.first())#data.kind.slice(1)
Each is the #if data.foot [bottom] else [top] of page #data.page of a sample, at full size. The setting goes in a settings file.
#for (i, t) in items.enumerate() {
  block(breakable: false, width: 100%, above: 1.8em, {
    group(i, t.Group)
    heading(level: 3, t.Name)
    grid(columns: (1fr, 1fr), column-gutter: 0.3in, code(t.Code, "json"), code(t.Text, "json"))
    // an image needs its height too, or the part outside the box is not cut off but scaled
    let at = if data.foot { bottom } else { top }
    box(stroke: 0.6pt + gray, width: 8.5in, height: 0.9in, clip: true, place(at + left, image(t.File, page: data.page, width: 8.5in, height: 11in)))
  })
}
#block(breakable: false, above: 2em)[
  == What one can hold
  A text at the left, or a list of 2 (left, right) or 3 (left, center, right). These words become:
  #set text(size: 9pt)
  #table(columns: (auto, 1fr), stroke: 0.4pt + luma(200), ..data.words.map(w => (raw(w.Name), w.Text)).flatten())
]
`
