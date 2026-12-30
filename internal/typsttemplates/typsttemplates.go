// Package typsttemplates holds the Typst starter documents smitten carries: each one is a single
// self-contained .typ file, so an author or an agent can read it, copy it, or start a doc from it with
// no network. Two kinds: the Typst Universe templates (the package's own code, flattened, and its
// starter), of which there are none today, and the curated ones smitten wrote (a bare skeleton of #todo placeholders).
package typsttemplates

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
)

//go:embed *.typ sources.json
var files embed.FS

// Info is one template's row of sources.json. Theme is the theme a doc made from the template
// is set to (empty when the template leaves the theme alone). Bare is true when such a doc leaves
// out the header and footer its workspace prints on a page: a flyer stands alone, and a letter draws its own.
// Colors are the named colors its swatch calls read: a template holds no color itself, so they go in the new doc's settings.
type Info struct {
	Name    string            `json:"name"`
	Kind    string            `json:"kind"`
	Version string            `json:"version"`
	License string            `json:"license"`
	Source  string            `json:"source"`
	Lines   int               `json:"lines"`
	Theme   string            `json:"theme"`
	Bare    bool              `json:"bare"`
	Colors  map[string]string `json:"colors"`
}

// curatedSource is the source of a template smitten wrote itself: a bare skeleton of #todo
// placeholders, with no version or license.
const curatedSource = "smitten"

// Curated reports whether smitten wrote the template, as against one taken from Typst Universe.
func (i Info) Curated() bool { return i.Source == curatedSource }

// Settings are the manuscript.smit.json keys a doc made from the template starts with.
func (i Info) Settings() map[string]any {
	out := map[string]any{"formats": map[string]any{"pdf": map[string]any{}}} // a new doc makes a pdf until its author asks for more
	if i.Theme != "" {
		out["theme"] = i.Theme
	}
	if i.Bare {
		out["page"] = map[string]any{"header": false, "footer": false}
	}
	if len(i.Colors) > 0 {
		out["colors"] = map[string]any{"named": i.Colors}
	}
	return out
}

// List returns the templates in the order of sources.json.
func List() []Info {
	b, err := files.ReadFile("sources.json")
	if err != nil {
		panic(fmt.Sprintf("typsttemplates: %v", err))
	}
	var out []Info
	if err := json.Unmarshal(b, &out); err != nil {
		panic(fmt.Sprintf("typsttemplates: sources.json: %v", err))
	}
	return out
}

// Names returns the template names in sorted order.
func Names() []string {
	var out []string
	for _, i := range List() {
		out = append(out, i.Name)
	}
	sort.Strings(out)
	return out
}

// Get returns the file of the template named, and false when there is none.
func Get(name string) (string, bool) {
	for _, i := range List() {
		if i.Name == name {
			b, err := files.ReadFile(name + ".typ")
			return string(b), err == nil
		}
	}
	return "", false
}

// InfoOf returns the row of the template named: a zero Info when it is not there.
func InfoOf(name string) Info {
	for _, i := range List() {
		if i.Name == name {
			return i
		}
	}
	return Info{}
}
