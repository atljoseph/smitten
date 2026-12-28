// Package catalog is roles list and themes list: the built-in items of one kind, and the
// ones a workspace adds.
package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/pool"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/starters"
)

// Flags is the flag table of the three commands.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder: after the built-ins, a blank line, ---, a blank line and that workspace's own, each with the docs that use it; with no --workspace and no --all-workspaces only the built-ins are listed (the current folder is never read)"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "all-workspaces", Type: "bool", Default: "false", Text: "after the built-ins, every workspace the user's user.smit.json registers, in name order, each headed \"== workspace <name>\", blocks split by a blank line, --- and a blank line; cannot be used with --workspace"},
	{Name: "doc", Type: "string", Default: "", Text: "list only what this doc's version uses, by tier (built-in, global, workspace, doc, manuscript), each item with the file it comes from and what it replaced: <doc> (its current version) or <doc>/<version>; needs a workspace (--workspace or the current one) and cannot be used with --all-workspaces"},
	{Name: "type", Type: "string", Default: "", Text: "list only roles of this type: reviewer, proofreader or iterator; roles list only"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {builtIn: [items], workspaces: [{name, items}]}; an item is {name, type, source, description, composite, extends, kind, doc, replacesBuiltIn, usedBy} with the keys that do not apply left out (doc is set for a role in a doc's own roles/ folder; type is set for roles only; composite is set for reviewers only: true for a file with members; extends is the built-in a reviewer inherits from; with --doc: {doc, version, items: [{name, tier, from, value, replaces, via, kind}]}); usedBy is left out when no doc uses the item, and kind is set for proofreaders only"},
}

// Item is one role or theme in a listing.
type Item struct {
	Name string `json:"name"`
	// Type is the role's type (reviewer, proofreader or iterator); set for roles only.
	Type string `json:"type,omitempty"`
	// Source is "built-in" or the item's path in the workspace.
	Source      string `json:"source,omitempty"`
	Description string `json:"description,omitempty"`
	// Kind is the kind of iterate run a proofreader is for.
	Kind string `json:"kind,omitempty"`
	// Composite is set for reviewers only: true when the file has members.
	Composite *bool `json:"composite,omitempty"`
	// Extends is the built-in a reviewer inherits from.
	Extends string `json:"extends,omitempty"`
	// Doc is the doc whose own roles/ folder holds the role.
	Doc string `json:"doc,omitempty"`
	// ReplacesBuiltIn is set for a file that has a built-in's name.
	ReplacesBuiltIn bool `json:"replacesBuiltIn,omitempty"`
	// Formats and Files describe a theme: what it can make, and the files in its folder.
	Formats []string `json:"formats,omitempty"`
	Files   []string `json:"files,omitempty"`
	// UsedBy lists the docs that use a workspace item, as <doc>/<version>.
	UsedBy []string `json:"usedBy,omitempty"`
}

type block struct {
	Name  string `json:"name"`
	Items []Item `json:"items"`
}

type listing struct {
	BuiltIn    []Item  `json:"builtIn"`
	Workspaces []block `json:"workspaces"`
}

// Run is the command cmd for one kind of item (starters.Roles or starters.Themes).
func Run(cmd, kind string, args []string, c cli.IO) int {
	fs := cli.NewFlagSet(cmd, Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	if len(pos) > 0 {
		c.Errf("%s: takes no arguments, got %q", cmd, pos)
		return 2
	}
	all := str("all-workspaces") == "true"
	if all && str("workspace") != "" {
		c.Errf("%s: --all-workspaces and --workspace cannot be used together", cmd)
		return 2
	}
	if str("doc") != "" && all {
		c.Errf("%s: --doc and --all-workspaces cannot be used together", cmd)
		return 2
	}
	typ := str("type")
	if typ != "" {
		if kind != starters.Roles {
			c.Errf("%s: --type is for roles list only", cmd)
			return 2
		}
		if !pool.ValidType(typ) {
			c.Errf("%s: --type must be reviewer, proofreader or iterator, not %q", cmd, typ)
			return 2
		}
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: str("workspace") != "" || str("doc") != ""})
	if err != nil {
		return session.Fail(c, err)
	}
	if str("doc") != "" {
		return runDoc(c, cmd, kind, s, str("doc"), str("json") == "true")
	}
	built, err := builtIns(s, kind)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	built = ofType(built, typ)
	out := listing{BuiltIn: built, Workspaces: []block{}}
	code := 0
	switch {
	case all:
		if len(s.User.Workspaces) == 0 {
			c.Errf("%s: no workspaces are registered in %s", cmd, s.UserPath)
			return 1
		}
		for _, n := range s.RegisteredNames() {
			ws := settings.AbsFrom(c.HomeDir, c.WorkDir, s.User.Workspaces[n])
			if _, err := os.Stat(filepath.Join(ws, "work.smit.json")); err != nil {
				c.Errf("%s: workspace %q at %s holds no work.smit.json", cmd, n, ws)
				code = 1
				continue
			}
			out.Workspaces = append(out.Workspaces, block{n, ofType(workspaceItems(s, ws, kind, out.BuiltIn), typ)})
		}
	case str("workspace") != "":
		out.Workspaces = append(out.Workspaces, block{s.WorkspaceName(), ofType(workspaceItems(s, s.Workspace, kind, out.BuiltIn), typ)})
	}
	if str("json") == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(out); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return code
	}
	noun := strings.TrimSuffix(kind, "s")
	printItems(c, out.BuiltIn, "no built-in "+kind)
	for _, w := range out.Workspaces {
		c.Outf("")
		c.Outf("---")
		c.Outf("")
		c.Outf("== workspace %s", w.Name)
		printItems(c, w.Items, "no "+noun+" files in this workspace")
	}
	some := len(out.BuiltIn) > 0
	for _, w := range out.Workspaces {
		some = some || len(w.Items) > 0
	}
	hint(c, kind, some)
	return code
}

// ofType keeps only the items of one role type; an empty typ keeps every item.
func ofType(items []Item, typ string) []Item {
	if typ == "" {
		return items
	}
	var out []Item
	for _, it := range items {
		if it.Type == typ {
			out = append(out, it)
		}
	}
	return out
}

func printItems(c cli.IO, items []Item, none string) {
	if len(items) == 0 {
		c.Outf("%s", none)
		return
	}
	t := cli.Table{Head: []string{"NAME", "TYPE", "FROM", "USED BY", "WHAT IT DOES"}, Cut: true}
	if items[0].Files != nil {
		t = cli.Table{Head: []string{"NAME", "FROM", "USED BY", "MAKES"}}
	}
	for _, it := range items {
		typ, from := it.Type, strings.TrimSuffix(it.Source, it.Name+".json") // the folder: the file has the role's name
		if it.Kind != "" {
			typ += " (" + it.Kind + ")"
		}
		if it.Composite != nil && *it.Composite {
			typ += " (composite)"
		}
		if it.Extends != "" {
			typ += " (extends " + it.Extends + ")"
		}
		if it.ReplacesBuiltIn {
			from += " (replaces the built-in)"
		}
		if it.Files != nil {
			t.Rows = append(t.Rows, []string{it.Name, from, usedBy(c, it.UsedBy), formatText(it.Formats)})
			continue
		}
		t.Rows = append(t.Rows, []string{it.Name, typ, from, usedBy(c, it.UsedBy), it.Description})
	}
	c.Table(t)
}

// usedBy is the cell of the docs that use an item; nil is an item no one counts the docs of.
func usedBy(c cli.IO, docs []string) string {
	if docs != nil && len(docs) == 0 {
		return "no doc"
	}
	return c.Several(docs)
}

// described reads the type, description and (for a proofreader) the kind of one role file's
// bytes, and the files and formats of a theme. A file that does not read is described as such;
// vet says why.
func described(kind, name string, data []byte) Item {
	it := Item{Name: name}
	switch kind {
	case starters.Roles:
		if m, fs := pool.ParseMeta(data, name); len(fs) == 0 {
			it.Type, it.Description, it.Kind = m.Type, m.Description, m.Kind
			if m.Type == pool.TypeReviewer {
				comp := m.Composite
				it.Composite = &comp
				it.Extends = m.Extends
			}
		} else {
			it.Description = unreadable
		}
	}
	return it
}

func formatText(f []string) string {
	if len(f) == 0 {
		return "no format"
	}
	return strings.Join(f, ", ")
}

const unreadable = "(does not read; run vet)"

func builtIns(s *session.Session, kind string) ([]Item, error) {
	items := []Item{}
	if kind == starters.Themes {
		dir, looked := s.Home.FindItem("themes")
		if dir == "" {
			return nil, fmt.Errorf("the themes folder was not found. Looked in: %s", strings.Join(looked, "; "))
		}
		its := themeItems(dir)
		for i := range its {
			its[i].Source = "built-in"
		}
		return its, nil
	}
	for _, n := range starters.Names(kind) {
		b, _ := starters.Get(kind, n)
		it := described(kind, n, b)
		it.Source = "built-in"
		items = append(items, it)
	}
	return items, nil
}

// themeKnownFiles are the files a theme may hold for a format, in the order they are listed.
var themeKnownFiles = []string{"template.typ", "style.css", "reference.docx", "reference.pptx"}

// themeItems lists the theme folders in dir: each one's files and the formats it can make.
func themeItems(dir string) []Item {
	items := []Item{}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		it := Item{Name: e.Name(), Files: []string{}, Formats: []string{}}
		have := map[string]bool{}
		sub, _ := os.ReadDir(filepath.Join(dir, e.Name()))
		for _, f := range sub {
			if f.Type().IsRegular() && !strings.HasPrefix(f.Name(), ".") {
				have[f.Name()] = true
			}
		}
		for _, f := range themeKnownFiles {
			if have[f] {
				it.Files = append(it.Files, f)
				delete(have, f)
			}
		}
		var rest []string
		for f := range have {
			rest = append(rest, f)
		}
		sort.Strings(rest)
		it.Files = append(it.Files, rest...)
		it.Formats = settings.ThemeFormats(filepath.Join(dir, e.Name()))
		items = append(items, it)
	}
	return items
}

// workspaceItems lists the files of one workspace's folder for the kind, and for roles then the
// files of each doc's own roles/ folder, each with the docs that use it.
func workspaceItems(s *session.Session, ws, kind string, builtIn []Item) []Item {
	dir := settings.Join(ws, settings.LoadDirs(ws).Of(kind))
	used := usage(s, ws, kind)
	var items []Item
	if kind == starters.Themes {
		items = themeItems(dir)
	} else {
		items = []Item{}
		for _, n := range pool.ListNames(dir) {
			b, err := os.ReadFile(filepath.Join(dir, n+".json"))
			it := Item{Name: n, Description: unreadable}
			if err == nil {
				it = described(kind, n, b)
			}
			items = append(items, it)
		}
	}
	dirName := settings.LoadDirs(ws).Of(kind)
	if kind == starters.Roles {
		for _, d := range settings.ListDocs(ws) {
			for _, n := range pool.ListNames(settings.DocRolesDir(ws, d)) {
				it := Item{Name: n, Description: unreadable}
				if b, err := os.ReadFile(filepath.Join(settings.DocRolesDir(ws, d), n+".json")); err == nil {
					it = described(kind, n, b)
				}
				it.Doc = d
				items = append(items, it)
			}
		}
	}
	for i := range items {
		if kind == starters.Themes {
			items[i].Source = dirName + "/" + items[i].Name + "/"
		} else if items[i].Doc != "" {
			items[i].Source = docRoleRel(ws, items[i].Doc, items[i].Name)
		} else {
			items[i].Source = dirName + "/" + items[i].Name + ".json"
		}
		for _, bi := range builtIn {
			items[i].ReplacesBuiltIn = items[i].ReplacesBuiltIn || bi.Name == items[i].Name
		}
		items[i].UsedBy = used[usedKey(items[i].Doc, items[i].Name)]
		if items[i].UsedBy == nil {
			items[i].UsedBy = []string{}
		}
	}
	return items
}

// usedKey is the key of usage: a name, or <doc>/<name> for a role in a doc's own roles/ folder.
func usedKey(doc, name string) string {
	if doc == "" {
		return name
	}
	return doc + "/" + name
}

// docRoleRel is the path in the workspace of a role in a doc's own roles/ folder.
func docRoleRel(ws, doc, name string) string {
	rel, _ := filepath.Rel(ws, filepath.Join(settings.DocRolesDir(ws, doc), name+".json"))
	return filepath.ToSlash(rel)
}

// usage maps each name of the kind (see usedKey) to the <doc>/<version> entries whose manuscript uses it: a
// reviewer the manuscript names, a proofreader its proofreaders key names, or the iterator its
// settings name.
func usage(s *session.Session, ws, kind string) map[string][]string {
	used := map[string][]string{}
	assets, _ := s.Home.FindItem("assets")
	for _, d := range settings.ListDocs(ws) {
		dir := settings.DocDir(ws, d)
		for _, v := range settings.ListVersions(dir) {
			ml, _ := settings.Read(filepath.Join(dir, v, "manuscript.smit.json"), settings.Manuscript, "manuscript.smit.json")
			var names []string
			switch kind {
			case starters.Themes:
				if res, err := settings.Resolve(ws, d, v, s.BuiltIn, s.User, nil, assets, s.C.HomeDir); err == nil && res.Version != "" {
					names = append(names, res.Settings.Theme)
				}
			case starters.Roles:
				names = append(names, ml.Reviewers...)
				for _, n := range ml.Proofreaders {
					names = append(names, n)
				}
				if res, err := settings.Resolve(ws, d, v, s.BuiltIn, s.User, nil, assets, s.C.HomeDir); err == nil && res.Version != "" {
					names = append(names, res.Settings.Iterator)
				}
			}
			seen := map[string]bool{}
			for _, n := range names {
				if n != "" && !seen[n] {
					seen[n] = true
					k := n
					if kind == starters.Roles && pool.DocHas(ws, d, n) {
						k = usedKey(d, n)
					}
					used[k] = append(used[k], d+"/"+v)
				}
			}
		}
	}
	return used
}
