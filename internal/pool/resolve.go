package pool

import (
	"errors"
	"os"
	"path/filepath"
	"sort"

	"docsmith/internal/names"
	"docsmith/internal/settings"
	"docsmith/starters"
)

// Where an item of the pool came from.
const (
	FromDoc       = "doc"
	FromWorkspace = "workspace"
	FromBuiltIn   = "built-in"
	// FromManuscript is where a proofreader the manuscript names comes from.
	FromManuscript = "manuscript"
)

// ErrNotFound is what Read returns for a name that is no file in the doc or the workspace
// and no built-in.
var ErrNotFound = errors.New("pool: no such item in the doc, the workspace or the built-ins")

// Item is the file of one role (or theme).
type Item struct {
	Name string
	Data []byte
	Path string // the doc or workspace file; "" for a built-in
	From string // FromDoc, FromWorkspace or FromBuiltIn
	Kind string // starters.Roles or starters.Themes
}

// Label is the name findings print for the item: label(path) for a file, else
// "built-in <kind>/<name>.json".
func (it Item) Label(label func(string) string) string {
	if it.Path != "" {
		return label(it.Path)
	}
	return FromBuiltIn + " " + it.Kind + "/" + it.Name + ".json"
}

// ownFiles is where a name of the kind can have a file, the nearest first: the doc's own roles/
// folder (roles only, and only when doc is given), then the workspace's folder for the kind.
func ownFiles(ws, doc, kind, name string) []Item {
	var out []Item
	if doc != "" && kind == starters.Roles {
		out = append(out, Item{Name: name, Path: filepath.Join(settings.DocRolesDir(ws, doc), name+".json"), From: FromDoc, Kind: kind})
	}
	return append(out, Item{Name: name, Path: filepath.Join(settings.Join(ws, settings.LoadDirs(ws).Of(kind)), name+".json"), From: FromWorkspace, Kind: kind})
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// Read finds one item of a kind, the closest first: the doc's own file (roles only; doc is ""
// when no doc is meant), the workspace's file, then the built-in of that name. A name that is not
// a valid name, or is in no place, is ErrNotFound; a file that cannot be read is that read error,
// and the item then still says which file it is.
func Read(ws, doc, kind, name string) (Item, error) {
	if !names.ValidName(name) {
		return Item{}, ErrNotFound
	}
	for _, it := range ownFiles(ws, doc, kind, name) {
		if !isFile(it.Path) {
			continue
		}
		b, err := os.ReadFile(it.Path)
		it.Data = b
		return it, err
	}
	if b, ok := starters.Get(kind, names.Current(kind, name)); ok {
		return Item{Name: name, Data: b, From: FromBuiltIn, Kind: kind}, nil
	}
	return Item{}, ErrNotFound
}

// HasOwn reports whether the doc (when one is given) or the workspace has a file of that name for
// the kind.
func HasOwn(ws, doc, kind, name string) bool {
	if !names.ValidName(name) {
		return false
	}
	for _, it := range ownFiles(ws, doc, kind, name) {
		if isFile(it.Path) {
			return true
		}
	}
	return false
}

// DocHas reports whether the doc's own roles/ folder holds the role.
func DocHas(ws, doc, name string) bool {
	return names.ValidName(name) && isFile(filepath.Join(settings.DocRolesDir(ws, doc), name+".json"))
}

// DocsWith lists the docs whose own roles/ folder holds the role.
func DocsWith(ws, name string) []string {
	var out []string
	for _, d := range settings.ListDocs(ws) {
		if DocHas(ws, d, name) {
			out = append(out, d)
		}
	}
	return out
}

// Has reports whether Read finds the name.
func Has(ws, doc, kind, name string) bool {
	_, err := Read(ws, doc, kind, name)
	return err == nil || !errors.Is(err, ErrNotFound)
}

// Names lists every name of a kind, the doc's files (when a doc is given), the workspace's and the
// built-ins, sorted, once each.
func Names(ws, doc, kind string) []string {
	groups := [][]string{ListNames(settings.Join(ws, settings.LoadDirs(ws).Of(kind))), starters.Names(kind)}
	if doc != "" && kind == starters.Roles {
		groups = append(groups, ListNames(settings.DocRolesDir(ws, doc)))
	}
	seen := map[string]bool{}
	var out []string
	for _, group := range groups {
		for _, n := range group {
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	sort.Strings(out)
	return out
}

// ReviewerLookup is the Lookup of reviewers in a workspace: the doc's file of that name (when a
// doc is given), else the workspace's,
// else the built-in (an old built-in name stands for its new one). With no workspace only the
// built-ins are found. A file that does not read is found, as nil.
func ReviewerLookup(ws, doc string) Lookup {
	return func(name string) (*Reviewer, bool) {
		var data []byte
		if ws == "" {
			b, ok := starters.Get(starters.Roles, names.Current(names.KindRoles, name))
			if !ok {
				return nil, false
			}
			data = b
		} else {
			it, err := Read(ws, doc, starters.Roles, name)
			if err != nil {
				return nil, !errors.Is(err, ErrNotFound)
			}
			data = it.Data
		}
		r, _ := ParseReviewer(data, name, name)
		return r, true
	}
}
