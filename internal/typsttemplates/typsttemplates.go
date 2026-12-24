// Package typsttemplates holds the Typst starter documents docsmith carries: each one is a single
// self-contained .typ file, so an author or an agent can read it, copy it, or start a doc from it with
// no network. Two kinds: the Typst Universe templates (the package's own code, flattened, and its
// starter) and the curated ones docsmith wrote (a bare skeleton of #todo placeholders).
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
// is set to (empty when the template leaves the theme alone).
type Info struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Version string `json:"version"`
	License string `json:"license"`
	Source  string `json:"source"`
	Lines   int    `json:"lines"`
	Theme   string `json:"theme"`
}

// curatedSource is the source of a template docsmith wrote itself: a bare skeleton of #todo
// placeholders, with no version or license.
const curatedSource = "docsmith"

// Curated reports whether docsmith wrote the template, as against one taken from Typst Universe.
func (i Info) Curated() bool { return i.Source == curatedSource }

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

// ThemeOf returns the theme of the template named: empty when it has none, or is not there.
func ThemeOf(name string) string {
	for _, i := range List() {
		if i.Name == name {
			return i.Theme
		}
	}
	return ""
}
