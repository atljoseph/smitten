package catalog

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/cli"
	"smitten/internal/fonts"
	"smitten/internal/pagetext"
	"smitten/internal/rules"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/themeinfo"
)

// Detail is one line of themes fonts list or themes colors list.
type Detail struct {
	Name string `json:"name"`
	// Default is the color a theme uses when the settings do not set it.
	Default string   `json:"default,omitempty"`
	Themes  []string `json:"themes"`
	// Where is where Typst finds a font.
	Where string `json:"where,omitempty"`
	// Manuscript is set for a color: whether colors in manuscript.smit.json can change it.
	Manuscript *bool `json:"manuscript,omitempty"`
	// Value, Source and UsedBy describe a color a workspace's work.smit.json sets: its #rrggbb,
	// the file, and for a named color the <doc>/<version> entries that use it.
	Value  string   `json:"value,omitempty"`
	Source string   `json:"source,omitempty"`
	UsedBy []string `json:"usedBy,omitempty"`
	// Text is a header or footer template as a settings file writes it.
	Text json.RawMessage `json:"text,omitempty"`
	// ReplacesBuiltIn is set for a workspace template with a built-in's name.
	ReplacesBuiltIn bool `json:"replacesBuiltIn,omitempty"`
}

type detailBlock struct {
	Name  string   `json:"name"`
	Items []Detail `json:"items"`
}

// basicFont is one line of the basic set: a font smitten can download.
type basicFont struct {
	Name       string `json:"name,omitempty"`
	Font       string `json:"font"`
	Use        string `json:"use"`
	Downloaded bool   `json:"downloaded"`
}

type detailListing struct {
	BuiltIn []Detail `json:"builtIn"`
	// Basic is the basic set of fonts, only for themes fonts list.
	Basic      []basicFont   `json:"basic,omitempty"`
	Extra      []basicFont   `json:"extra,omitempty"` // the extra fonts, which have no easy name
	Workspaces []detailBlock `json:"workspaces"`
	// Computer is the fonts only this computer has, set with --computer.
	Computer *[]string `json:"computer,omitempty"`
}

// FontFlags is the flag table of themes fonts list.
var FontFlags = append(slices.Clone(Flags), cli.Flag{Name: "computer", Type: "bool", Default: "false", Text: "list the fonts installed on this computer too, after the rest; with --json as computer: [names]; cannot be used with --doc"})

// themeFolders returns the theme folders in dir, name to path, sorted by name.
func themeFolders(dir string) ([]string, map[string]string) {
	var names []string
	paths := map[string]string{}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
			paths[e.Name()] = filepath.Join(dir, e.Name())
		}
	}
	return names, paths
}

// themeDetails reads the template of each theme in dir and groups what it names (fonts or
// colors) by name, with the themes that name it.
func themeDetails(dir, what string, finder *themeinfo.Finder) []Detail {
	names, paths := themeFolders(dir)
	byName := map[string]*Detail{}
	var order []string
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(paths[n], "template.typ"))
		if err != nil {
			continue
		}
		add := func(key, def string) {
			d, ok := byName[key]
			if !ok {
				d = &Detail{Name: key, Default: def, Themes: []string{}}
				byName[key] = d
				order = append(order, key)
			}
			d.Themes = append(d.Themes, n)
		}
		if what == "fonts" {
			for _, f := range themeinfo.Fonts(string(b)) {
				add(f, "")
			}
		} else {
			for _, c := range themeinfo.Colors(string(b)) {
				add(c.Name, c.Default)
			}
		}
	}
	sort.Strings(order)
	out := []Detail{}
	for _, k := range order {
		d := byName[k]
		if what == "fonts" {
			d.Where = finder.Where(k)
		} else {
			can := manuscriptColor(k)
			d.Manuscript = &can
		}
		out = append(out, *d)
	}
	return out
}

// withFonts adds the fonts of one place that no theme names, so the list shows every font a document can
// use on any computer. place is one of themeinfo's constants, "" for all.
func withFonts(items []Detail, what string, finder *themeinfo.Finder, place string) []Detail {
	if what != "fonts" {
		return items
	}
	have := map[string]bool{}
	for _, d := range items {
		have[strings.ToLower(d.Name)] = true
	}
	for _, f := range finder.Families(place) {
		if !have[strings.ToLower(f)] {
			items = append(items, Detail{Name: f, Themes: []string{}, Where: finder.Where(f)})
		}
	}
	return items
}

// manuscriptColor says whether the colors key of manuscript.smit.json takes name.
func manuscriptColor(name string) bool {
	kd, ok := settings.KeyDocFor("colors")
	if !ok {
		return false
	}
	for _, s := range kd.Sub {
		if s.Name == name && name != "named" {
			return true
		}
	}
	return false
}

// RunDetail is themes fonts list (what "fonts") and themes colors list (what "colors"): one line
// per font or color the themes name, built-ins first and, with --workspace or --all-workspaces,
// the workspace's own after a --- line, as the other list commands do.
func RunDetail(cmd, what string, args []string, c cli.IO) int {
	flags := Flags
	if what == "fonts" {
		flags = FontFlags
	}
	fs := cli.NewFlagSet(cmd, flags)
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
	computer := what == "fonts" && str("computer") == "true"
	if str("doc") != "" && computer {
		c.Errf("%s: --doc and --computer cannot be used together", cmd)
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: str("workspace") != "" || str("doc") != ""})
	if err != nil {
		return session.Fail(c, err)
	}
	if str("doc") != "" {
		return runDoc(c, cmd, what, s, str("doc"), str("json") == "true")
	}
	builtDir, looked := s.Home.FindItem("themes")
	if builtDir == "" && !isTemplate(what) {
		c.Errf("%s: the themes folder was not found. Looked in: %s", cmd, strings.Join(looked, "; "))
		return 2
	}
	finder := &themeinfo.Finder{}
	if what == "fonts" {
		finder = themeinfo.NewFinder(s.Home, "")
	}
	themes, _ := themeFolders(builtDir)
	out := detailListing{Workspaces: []detailBlock{}}
	if isTemplate(what) {
		bl, _ := settings.Templates(nil, what)
		out.BuiltIn = templateDetails(bl, "built-in", nil)
	} else {
		out.BuiltIn = withFonts(themeDetails(builtDir, what, finder), what, finder, "")
	}
	if what == "fonts" {
		out.BuiltIn = slices.DeleteFunc(out.BuiltIn, func(d Detail) bool { // the basic set and the extra fonts have lines of their own
			_, ok := fonts.Find(d.Name)
			ok = ok || slices.ContainsFunc(fonts.Extra, func(f fonts.Font) bool { return f.Family == d.Name })
			return ok && len(d.Themes) == 0
		})
		for _, f := range fonts.Set {
			out.Basic = append(out.Basic, basicFont{f.Name, f.Family, f.Use, finder.Where(f.Family) == themeinfo.InSmitten})
		}
		for _, f := range fonts.Extra {
			out.Extra = append(out.Extra, basicFont{Font: f.Family, Use: f.Use, Downloaded: finder.Where(f.Family) == themeinfo.InSmitten})
		}
	}
	code := 0
	wsItems := func(ws string) []Detail {
		if isTemplate(what) {
			return workspaceTemplates(ws, what)
		}
		if what == "fonts" { // a workspace may hold fonts of its own
			finder = themeinfo.NewFinder(s.Home, ws)
		}
		items := withFonts(themeDetails(settings.Join(ws, settings.LoadDirs(ws).Themes), what, finder), what, finder, themeinfo.InWorkspace)
		if what == "colors" {
			items = append(workspaceColors(ws), items...)
		}
		return items
	}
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
			out.Workspaces = append(out.Workspaces, detailBlock{n, wsItems(ws)})
		}
	case str("workspace") != "":
		out.Workspaces = append(out.Workspaces, detailBlock{s.WorkspaceName(), wsItems(s.Workspace)})
	}
	if computer {
		names := finder.Computer()
		out.Computer = &names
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
	printDetails(c, out.BuiltIn, what, "no "+what+" in the built-in themes", themes)
	if what == "fonts" {
		c.Outf("")
		c.Outf("== the basic set (smitten install fonts downloads all five)")
		basic := cli.Table{Head: []string{"NAME", "FONT", "GOOD FOR", "ON THIS COMPUTER"}}
		for _, f := range out.Basic {
			state := "downloaded"
			if !f.Downloaded {
				state = "not downloaded: " + fonts.GetCommand(f.Name)
			}
			basic.Rows = append(basic.Rows, []string{f.Name, f.Font, f.Use, state})
		}
		c.Table(basic)
		c.Outf("")
		c.Outf("== the extra fonts (smitten install fonts --extra downloads these too)")
		extra := cli.Table{Head: []string{"FONT", "GOOD FOR", "ON THIS COMPUTER"}}
		for _, f := range out.Extra {
			state := "downloaded"
			if !f.Downloaded {
				state = "not downloaded: " + fonts.GetCommand(f.Font)
			}
			extra.Rows = append(extra.Rows, []string{f.Font, f.Use, state})
		}
		c.Table(extra)
	}
	for _, w := range out.Workspaces {
		c.Outf("")
		c.Outf("---")
		c.Outf("")
		c.Outf("== workspace %s", w.Name)
		none := "no " + what + " in this workspace's themes"
		if isTemplate(what) {
			none = "no " + what + " in this workspace's work.smit.json"
		}
		printDetails(c, w.Items, what, none, nil)
	}
	if what == "fonts" {
		if computer {
			c.Outf("")
			c.Outf("---")
			c.Outf("")
			c.Outf("== this computer")
			for _, n := range *out.Computer {
				c.Outf("%s", n)
			}
		}
		c.Outf("")
		if n := len(finder.Computer()); n > 0 && !computer {
			c.Outf("This computer has %d more: add --computer to list them.", n)
		}
		c.Outf("To use one, put \"text\": {\"font\": \"smit-modern\"} in a settings file.")
		c.Outf("To get more from Google Fonts: smitten install fonts \"Lato\".")
		c.Outf("To add your own, put the font file in the workspace's fonts/ folder, or for every workspace in")
		c.Outf("%s.", filepath.ToSlash(s.Home.Fonts))
		c.Outf("A font of this computer works too, but the document may look different on another one.")
	}
	if what == "colors" {
		c.Outf("")
		c.Outf("To set one, put \"colors\": {\"<name>\": \"#rrggbb\"} in manuscript.smit.json.")
	}
	return code
}

// printDetails prints one block of fonts, colors, headers or footers. all is every built-in theme: an item
// they all have says "all".
func printDetails(c cli.IO, items []Detail, what, none string, all []string) {
	if len(items) == 0 {
		c.Outf("%s", none)
		return
	}
	themes := func(d Detail) string {
		if len(all) > 1 && len(d.Themes) == len(all) {
			return "all"
		}
		return strings.Join(d.Themes, ", ")
	}
	switch {
	case what == "fonts":
		t := cli.Table{Head: []string{"FONT", "WHERE IT IS", "THEMES"}}
		for _, d := range items {
			t.Rows = append(t.Rows, []string{d.Name, d.Where, themes(d)})
		}
		c.Table(t)
	case isTemplate(what):
		t := cli.Table{Head: []string{"NAME", "FROM", "USED BY", "TEXT"}}
		for _, d := range items {
			from := d.Source
			if d.ReplacesBuiltIn {
				from += " (replaces the built-in)"
			}
			t.Rows = append(t.Rows, []string{d.Name, from, usedBy(c, d.UsedBy), string(d.Text)})
		}
		c.Table(t)
	default:
		set := cli.Table{Head: []string{"COLOR", "VALUE", "SET IN", "USED BY"}} // by the workspace itself
		read := cli.Table{Head: []string{"COLOR", "DEFAULT", "A MANUSCRIPT CAN SET IT", "THEMES"}}
		for _, d := range items {
			if d.Source != "" {
				by := "every doc that does not set it"
				if d.UsedBy != nil {
					by = usedBy(c, d.UsedBy)
				}
				set.Rows = append(set.Rows, []string{d.Name, d.Value, d.Source, by})
				continue
			}
			can := "no, only the theme"
			if d.Manuscript != nil && *d.Manuscript {
				can = "yes"
			}
			read.Rows = append(read.Rows, []string{d.Name, d.Default, can, themes(d)})
		}
		c.Table(set)
		if len(set.Rows) > 0 && len(read.Rows) > 0 {
			c.Outf("")
		}
		c.Table(read)
	}
}

// workspaceColors lists the colors work.smit.json sets: the fixed keys (accent and the rest), each
// with its value, then colors.named by name, each with its value and the docs that use it. A doc
// version uses a named color when an author file it includes calls swatch("<name>") and its own
// manuscript.smit.json does not define that name, so the workspace's value is the one drawn.
func workspaceColors(ws string) []Detail {
	l, _ := settings.Read(filepath.Join(ws, "work.smit.json"), settings.Workspace, "work.smit.json")
	out := []Detail{}
	if l.Colors == nil {
		return out
	}
	for _, f := range []struct {
		name string
		v    *string
	}{{"accent", l.Colors.Accent}, {"tableHeader", l.Colors.TableHeader}, {"tableHeaderText", l.Colors.TableHeaderText},
		{"tableRule", l.Colors.TableRule}, {"note", l.Colors.Note}, {"codeFill", l.Colors.CodeFill}} {
		if f.v != nil {
			out = append(out, Detail{Name: f.name, Value: *f.v, Source: "work.smit.json", Themes: []string{}})
		}
	}
	used := map[string][]string{}
	for _, d := range settings.ListDocs(ws) {
		dir := settings.DocDir(ws, d)
		for _, v := range settings.ListVersions(dir) {
			entry := filepath.Join(dir, v, assemble.Manuscript)
			own, _ := settings.Read(filepath.Join(dir, v, "manuscript.smit.json"), settings.Manuscript, "manuscript.smit.json")
			var ownNamed map[string]string
			if own.Colors != nil {
				ownNamed = own.Colors.Named
			}
			_, _, files := assemble.AssembleFiles(entry, func(p string) string { return p })
			seen := map[string]bool{}
			for _, f := range files {
				text, err := assemble.ReadText(f)
				if err != nil {
					continue
				}
				for _, n := range rules.SwatchNames(text) {
					if _, mine := ownNamed[n]; !mine && !seen[n] {
						seen[n] = true
						used[n] = append(used[n], d+"/"+v)
					}
				}
			}
		}
	}
	names := make([]string, 0, len(l.Colors.Named))
	for n := range l.Colors.Named {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		u := used[n]
		if u == nil {
			u = []string{}
		}
		out = append(out, Detail{Name: n, Value: l.Colors.Named[n], Source: "work.smit.json", Themes: []string{}, UsedBy: u})
	}
	return out
}

// isTemplate says whether what is a header or footer template list.
func isTemplate(what string) bool { return what == pagetext.Headers || what == pagetext.Footers }

// templateDetails turns templates into list lines; used is the <doc>/<version> entries that name
// each, nil for the built-ins.
func templateDetails(ts []settings.Template, source string, used map[string][]string) []Detail {
	out := []Detail{}
	for _, t := range ts {
		b, _ := json.Marshal(t.Text)
		d := Detail{Name: t.Name, Themes: []string{}, Text: b, Source: source, ReplacesBuiltIn: t.Replaces}
		if used != nil {
			d.UsedBy = used[t.Name]
			if d.UsedBy == nil {
				d.UsedBy = []string{}
			}
		}
		out = append(out, d)
	}
	return out
}

// workspaceTemplates lists the headers or footers of a workspace's work.smit.json, each with the
// doc versions that name it at the workspace, doc or manuscript level.
func workspaceTemplates(ws, what string) []Detail {
	wl, _ := settings.Read(filepath.Join(ws, "work.smit.json"), settings.Workspace, "work.smit.json")
	_, own := settings.Templates(wl, what)
	used := map[string][]string{}
	named := func(l *settings.Layer) string {
		if l == nil || l.Page == nil {
			return ""
		}
		t := l.Page.Header
		if what == pagetext.Footers {
			t = l.Page.Footer
		}
		if t == nil || t.Off || t.Parts != nil {
			return ""
		}
		return t.Value
	}
	for _, d := range settings.ListDocs(ws) {
		dir := settings.DocDir(ws, d)
		dl, _ := settings.Read(filepath.Join(dir, "doc.smit.json"), settings.Doc, "doc.smit.json")
		for _, v := range settings.ListVersions(dir) {
			ml, _ := settings.Read(filepath.Join(dir, v, "manuscript.smit.json"), settings.Manuscript, "manuscript.smit.json")
			for _, l := range []*settings.Layer{ml, dl, wl} { // the most local level that sets one is the one that applies
				if l.Page != nil && (what == pagetext.Headers && l.Page.Header != nil || what == pagetext.Footers && l.Page.Footer != nil) {
					if n := named(l); n != "" {
						used[n] = append(used[n], d+"/"+v)
					}
					break
				}
			}
		}
	}
	return templateDetails(own, "work.smit.json", used)
}
