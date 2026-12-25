// Package pagetext embeds the built-in header and footer templates: a template is the text of
// page.header or page.footer, named once and used by many docs. A workspace template with a
// built-in's name replaces it.
package pagetext

import (
	"embed"
	"sort"
	"strings"
)

// Kinds are the two kinds of template.
const (
	Headers = "headers"
	Footers = "footers"
)

//go:embed headers/*.json footers/*.json
var files embed.FS

// Get returns the built-in template's file (kind is Headers or Footers), or false when there is none.
func Get(kind, name string) ([]byte, bool) {
	b, err := files.ReadFile(kind + "/" + name + ".json")
	return b, err == nil
}

// Default is the built-in template of a kind that a new one is copied from: smit-header-nav or smit-footer-nav.
func Default(kind string) string { return "smit-" + strings.TrimSuffix(kind, "s") + "-nav" }

// Names lists the built-in templates of a kind, sorted, without the extension.
func Names(kind string) []string {
	ents, _ := files.ReadDir(kind)
	var out []string
	for _, e := range ents {
		if n := e.Name(); strings.HasSuffix(n, ".json") {
			out = append(out, strings.TrimSuffix(n, ".json"))
		}
	}
	sort.Strings(out)
	return out
}
