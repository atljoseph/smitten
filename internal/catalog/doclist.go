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
	"smitten/internal/fonts"
	"smitten/internal/pagetext"
	"smitten/internal/pool"
	"smitten/internal/proofread"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/themeinfo"
	"smitten/starters"
)

// tierNames are the tiers in the order they print: where a setting is read from, least local first.
var tierNames = []string{"built-in", "global", "workspace", "doc", "manuscript"}

// tierHeading is the line a tier's items are printed under.
var tierHeading = map[string]string{
	"built-in": "built-in", "global": "global (user.smit.json)", "workspace": "workspace (work.smit.json)",
	"doc": "doc (doc.smit.json)", "manuscript": "manuscript (manuscript.smit.json)",
}

// tierFile is the file a tier reads.
var tierFile = map[string]string{
	"built-in": "built-in.smit.json", "global": "user.smit.json", "workspace": "work.smit.json",
	"doc": "doc.smit.json", "manuscript": "manuscript.smit.json",
}

// DocItem is one thing that applies to a version, with the tier that sets it and where it comes from.
type DocItem struct {
	Name string `json:"name"`
	Tier string `json:"tier"`
	// From is the file that holds the item: built-in, or its path in the workspace; for a setting, the
	// file that sets it.
	From string `json:"from"`
	// Value is what a setting holds, when it holds one.
	Value string `json:"value,omitempty"`
	// Replaces says what a later tier replaced.
	Replaces string `json:"replaces,omitempty"`
	Kind     string `json:"kind,omitempty"`
	line     string
}

// DocReport is the --json form of a list given --doc.
type DocReport struct {
	Doc     string    `json:"doc"`
	Version string    `json:"version"`
	Items   []DocItem `json:"items"`
}

// parseDoc splits <doc>[/<version>].
func parseDoc(arg string) (doc, version string) {
	doc, version, _ = strings.Cut(arg, "/")
	return
}

// layersOf is the five layers of a resolved version, in tier order.
func layersOf(res *settings.Resolved) []*settings.Layer {
	l := res.Layers
	return []*settings.Layer{l.BuiltIn, l.User, l.Workspace, l.Doc, l.Manuscript}
}

// definedIn says where a role of that name is held.
func definedIn(ws, doc, kind, name string) (from, replaces string) {
	it, err := pool.Read(ws, doc, kind, name)
	if err != nil {
		return "not found", ""
	}
	if it.Path == "" {
		return "built-in", ""
	}
	if _, ok := starters.Get(kind, name); ok {
		replaces = "the built-in"
	}
	if it.From == pool.FromDoc && pool.HasOwn(ws, "", kind, name) {
		replaces = "the workspace's"
	}
	rel, _ := filepath.Rel(ws, it.Path)
	return filepath.ToSlash(rel), replaces
}

// runDoc is a list given --doc: only what the version uses, by tier. what is a pool kind
// (roles, themes) or fonts, colors, headers, footers.
func runDoc(c cli.IO, cmd, what string, s *session.Session, docArg string, asJSON bool) int {
	doc, version := parseDoc(docArg)
	assets, _ := s.Home.FindItem("assets")
	res, err := settings.Resolve(s.Workspace, doc, version, s.BuiltIn, s.User, nil, assets, c.HomeDir)
	if err != nil {
		return session.Fail(c, fmt.Errorf("%s: --doc %q: %w", cmd, docArg, err))
	}
	if res.Version == "" {
		c.Errf("%s: the doc %q has no current version; name one with --doc %s/<version>", cmd, doc, doc)
		return 2
	}
	items, err := docItems(s, what, res)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	for i := range items {
		items[i].line = docLine(items[i], what)
	}
	if asJSON {
		if items == nil {
			items = []DocItem{}
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(DocReport{Doc: doc, Version: res.Version, Items: items}); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	printTiers(c, items)
	hint(c, what, len(items) > 0)
	return 0
}

// docItems is what one resolved version uses of what, by tier; list --doc prints it and new's donor
// list reads it.
func docItems(s *session.Session, what string, res *settings.Resolved) ([]DocItem, error) {
	var items []DocItem
	var err error
	switch what {
	case starters.Roles:
		items = reviewerItems(s.Workspace, res)
		var rerr error
		var more []DocItem
		if more, rerr = proofreaderItems(s.Workspace, res); rerr == nil {
			items = append(items, more...)
		}
		items = append(items, iteratorItems(s.Workspace, res)...)
		err = rerr
	case starters.Themes:
		items = themeItems2(s, res)
	case "fonts", "colors":
		items = themeContentItems(s, res, what)
	case pagetext.Headers, pagetext.Footers:
		items = templateItems(res, what)
	}
	return items, err
}

// printTiers prints the items under the heading of their tier, a tier only when it holds something.
func printTiers(c cli.IO, items []DocItem) {
	first := true
	for _, t := range tierNames {
		var in []DocItem
		for _, it := range items {
			if it.Tier == t {
				in = append(in, it)
			}
		}
		if len(in) == 0 {
			continue
		}
		if !first {
			c.Outf("")
		}
		first = false
		c.Outf("%s", tierHeading[t])
		for _, it := range in {
			c.Outf("  %s", it.line)
		}
	}
}

// docLine is one item's line: its name, what it holds, where it comes from and what it replaced.
func docLine(it DocItem, what string) string {
	parts := []string{it.Name}
	switch what {
	case "colors":
		parts = append(parts, it.Value, it.From)
	case pagetext.Headers, pagetext.Footers:
		parts = append(parts, it.Value, it.From)
	default:
		if it.Value != "" {
			parts = append(parts, it.Value)
		}
		parts = append(parts, it.From)
	}
	if it.Kind != "" {
		parts = append(parts, "(iterate: "+it.Kind+")")
	}
	line := strings.Join(parts, "  ")
	if it.Replaces != "" {
		line += " (replaces " + it.Replaces + ")"
	}
	return line
}

// hint is the closing line of a text list that has a show command.
func hint(c cli.IO, what string, any bool) {
	switch what {
	case starters.Roles, starters.Themes:
		if any {
			c.Outf("")
			c.Outf("Run smitten %s show <name> for one in full.", what)
		}
	}
}

func reviewerItems(ws string, res *settings.Resolved) []DocItem {
	ms := res.Layers.Manuscript
	var items []DocItem
	seen := map[string]bool{}
	add := func(n string) {
		if seen[n] {
			return
		}
		seen[n] = true
		from, rep := definedIn(ws, res.Doc, starters.Roles, n)
		items = append(items, DocItem{Name: n, Tier: "manuscript", From: from, Replaces: rep})
	}
	for _, n := range ms.Reviewers {
		add(n)
	}
	return items
}

// iteratorItems is the iterator the version edits as, under the tier that names it.
func iteratorItems(ws string, res *settings.Resolved) []DocItem {
	n := res.Settings.Iterator
	if n == "" {
		return nil
	}
	tier := ""
	for i, l := range layersOf(res) {
		if l != nil && l.Iterator != nil {
			tier = tierNames[i]
		}
	}
	from, rep := definedIn(ws, res.Doc, starters.Roles, n)
	return []DocItem{{Name: n, Tier: tier, From: from, Replaces: rep}}
}

func proofreaderItems(ws string, res *settings.Resolved) ([]DocItem, error) {
	var items []DocItem
	for _, kind := range proofread.Kinds {
		p, err := proofread.Select(ws, res.Doc, kind, res.Layers.Manuscript.Proofreaders)
		if err != nil {
			return nil, err
		}
		tier := "built-in"
		from, rep := definedIn(ws, res.Doc, starters.Roles, p.Name)
		switch {
		case p.From == pool.FromManuscript:
			tier = "manuscript"
		case p.From == pool.FromDoc:
			tier = "doc"
		case p.From == pool.FromWorkspace:
			tier = "workspace"
		}
		items = append(items, DocItem{Name: p.Name, Tier: tier, From: from, Replaces: rep, Kind: p.Kind})
	}
	return items, nil
}

// themeSource says where a theme folder is held: built-in, or its folder in the workspace.
func themeSource(s *session.Session, name string) (dir, from string) {
	builtDir, _ := s.Home.FindItem("themes")
	dir, f := settings.ThemeDir(s.Workspace, builtDir, name)
	if f == "built-in" {
		return dir, "built-in"
	}
	rel, _ := filepath.Rel(s.Workspace, dir)
	return dir, filepath.ToSlash(rel) + "/"
}

// themeItems2 lists the theme each level sets, so a later one says what it replaced.
func themeItems2(s *session.Session, res *settings.Resolved) []DocItem {
	var items []DocItem
	prev := ""
	for i, l := range layersOf(res) {
		if l == nil || l.Theme == nil {
			continue
		}
		t := tierNames[i]
		_, from := themeSource(s, *l.Theme)
		it := DocItem{Name: *l.Theme, Tier: t, From: from}
		if prev != "" {
			it.Replaces = prev
		}
		items = append(items, it)
		prev = *l.Theme + " from " + tierFile[t]
	}
	return items
}

// themeContentItems lists the fonts or colors of the theme the version uses. A font is held by that
// theme's template; a color is the theme's default and what each level sets over it.
func themeContentItems(s *session.Session, res *settings.Resolved, what string) []DocItem {
	theme := res.Settings.Theme
	dir, from := themeSource(s, theme)
	src, _ := os.ReadFile(filepath.Join(dir, "template.typ"))
	tier := "built-in"
	if from != "built-in" {
		tier = "workspace"
	}
	if what == "fonts" {
		finder := themeinfo.NewFinder(s.Home, s.Workspace)
		var items []DocItem
		for _, f := range themeinfo.Fonts(string(src)) {
			items = append(items, DocItem{Name: f, Tier: tier, From: "theme " + theme, Value: finder.Where(f)})
		}
		prev := ""
		for i, l := range layersOf(res) {
			if l != nil && l.Text != nil && l.Text.Font != nil {
				f := fonts.Family(*l.Text.Font)
				items = append(items, DocItem{Name: f, Tier: tierNames[i], From: tierFile[tierNames[i]], Value: finder.Where(f), Replaces: prev})
				prev = f + " from " + tierFile[tierNames[i]]
			}
		}
		return items
	}
	type held struct {
		tier, value string
	}
	byName := map[string][]held{}
	var order []string
	note := func(name, t, v string) {
		if _, ok := byName[name]; !ok {
			order = append(order, name)
		}
		byName[name] = append(byName[name], held{t, v})
	}
	for _, col := range themeinfo.Colors(string(src)) {
		if col.Default != "none" { // a color the theme has no default for says nothing until a level sets it
			note(col.Name, "built-in", col.Default)
		}
	}
	for i, l := range layersOf(res) {
		if l == nil || l.Colors == nil {
			continue
		}
		for _, f := range fixedColors(l.Colors) {
			note(f.name, tierNames[i], f.value)
		}
		named := make([]string, 0, len(l.Colors.Named))
		for n := range l.Colors.Named {
			named = append(named, n)
		}
		sort.Strings(named)
		for _, n := range named {
			note(n, tierNames[i], l.Colors.Named[n])
		}
	}
	var items []DocItem
	for _, name := range order {
		hs := byName[name]
		for i, h := range hs {
			it := DocItem{Name: name, Tier: h.tier, Value: h.value, From: tierFile[h.tier]}
			if h.tier == "built-in" {
				it.From = "theme " + theme
			}
			if i > 0 {
				p := hs[i-1]
				if p.tier == "built-in" {
					it.Replaces = "the theme's default " + p.value
				} else {
					it.Replaces = tierFile[p.tier] + " " + p.value
				}
			}
			items = append(items, it)
		}
	}
	return items
}

type fixedColor struct{ name, value string }

// fixedColors are the fixed color keys a colors object sets, in the order the settings table has them.
func fixedColors(c *settings.Colors) []fixedColor {
	var out []fixedColor
	for _, f := range []struct {
		name string
		v    *string
	}{{"accent", c.Accent}, {"tableHeader", c.TableHeader}, {"tableHeaderText", c.TableHeaderText},
		{"tableRule", c.TableRule}, {"note", c.Note}, {"codeFill", c.CodeFill}} {
		if f.v != nil {
			out = append(out, fixedColor{f.name, *f.v})
		}
	}
	return out
}

// templateItems lists the header or footer each level names with a string in page, so a later
// one says what it replaced. A level that writes the lines out names no template.
func templateItems(res *settings.Resolved, what string) []DocItem {
	var items []DocItem
	prev := ""
	for i, l := range layersOf(res) {
		if l == nil || l.Page == nil {
			continue
		}
		t := l.Page.Header
		if what == pagetext.Footers {
			t = l.Page.Footer
		}
		if t == nil || t.Off {
			continue
		}
		name, tier := t.Template, tierNames[i]
		if name == "" {
			if t.Parts != nil || !settings.IsTemplateName(t.Value) {
				continue // the text itself, not a template
			}
			name = t.Value
		}
		it := DocItem{Name: name, Tier: tier, From: "not found"}
		if tpl, ok := settings.FindTemplate(res.Layers.Workspace, what, name); ok {
			it.Value = tpl.Compact()
			it.From = "built-in"
			if tpl.From == "workspace" {
				it.From = "work.smit.json"
			}
		}
		if prev != "" {
			it.Replaces = prev
		}
		items = append(items, it)
		prev = name + " from " + tierFile[tier]
	}
	return items
}
