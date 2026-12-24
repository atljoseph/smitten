// Package starters embeds the generic roles docsmith ships: reviewers, proofreaders and
// iterators, one JSON file each in roles/. They are built in: a name no workspace file
// takes is read from here (see pool.Read), and roles new copies one into a workspace,
// which then owns the copy.
package starters

import (
	"embed"
	"sort"
	"strings"
)

//go:embed roles/*.json
var files embed.FS

// Kinds are the starter folders.
const (
	// Roles holds every kind of role: reviewer, proofreader and iterator. Each file's type says which.
	Roles = "roles"
	// Themes are not embedded here (see internal/themes); the name is the folder kind catalog uses.
	Themes = "themes"
)

// Get returns the starter's file, or false when there is none.
func Get(kind, name string) ([]byte, bool) {
	b, err := files.ReadFile(kind + "/" + name + ".json")
	return b, err == nil
}

// Names lists the starters of one kind, sorted, without the extension.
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
