package catalog

import (
	"bytes"
	"cmp"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/names"
	"smitten/internal/pool"
	"smitten/internal/review"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/themeinfo"
	"smitten/starters"
)

// ShowFlags is the flag table of the show commands.
var ShowFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder: its own file of that name is shown after the built-in, then for a role the file of each doc that holds its own, with the docs that use it; with no --workspace the workspace of the current folder is used when there is one"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one JSON object per name, {name, tiers: [{tier, from, replacesBuiltIn, content | files, formats, fonts, colors, filled}], usedBy, tree}, one per line; filled is set for a reviewer with extends or members: {weight, reads, role}, the role as its reader gets it; tree is left out unless the name is a composite reviewer, then it is its members, each {reviewer, weight, share, effective, members}, share and effective as numbers from 0 to 1"},
}

// Shown is one item of show, by tier.
type Shown struct {
	Name   string      `json:"name"`
	Tiers  []ShownTier `json:"tiers"`
	UsedBy []string    `json:"usedBy,omitempty"`
	// Tree is a composite reviewer's members as smitten resolves them, with each one's share and
	// effective share (numbers 0..1); it is generated, never part of the file.
	Tree []*pool.Node `json:"tree,omitempty"`
}

// ShownTier is the item as one tier holds it: the file as written, or for a theme its folder.
type ShownTier struct {
	Tier            string          `json:"tier"`
	From            string          `json:"from"`
	ReplacesBuiltIn bool            `json:"replacesBuiltIn,omitempty"`
	Content         json.RawMessage `json:"content,omitempty"`
	Files           []string        `json:"files,omitempty"`
	Formats         []string        `json:"formats,omitempty"`
	Fonts           []string        `json:"fonts,omitempty"`
	Colors          []string        `json:"colors,omitempty"`
	// Filled is a reviewer with extends or members as its reader gets it; generated, not in the file.
	Filled *pool.Filled `json:"filled,omitempty"`
}

// RunShow is roles show and themes show (kind is the starters kind): each name in full, by tier
// (the built-in, then the workspace's own, then each doc's own role, marked when it replaces the
// built-in), then the versions
// that use it. A name that is neither exits 2 and prints nothing.
func RunShow(cmd, kind string, args []string, c cli.IO) int {
	fs := cli.NewFlagSet(cmd, ShowFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	var want []string
	for _, a := range pos {
		for _, n := range strings.Split(a, ",") {
			if n != "" {
				want = append(want, n)
			}
		}
	}
	noun := strings.TrimSuffix(kind, "s")
	if len(want) == 0 {
		c.Errf("%s: name a %s; use %s <name>... (see %s list)", cmd, noun, cmd, kind)
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: str("workspace") != ""})
	if err != nil {
		return session.Fail(c, err)
	}
	var used map[string][]string
	if s.Workspace != "" {
		used = usage(s, s.Workspace, kind)
	}
	var all []Shown
	for _, n := range want {
		sh, ok := shown(s, kind, n)
		if !ok {
			c.Errf("%s: no %s named %q (see %s list)", cmd, noun, n, strings.TrimSuffix(cmd, " show"))
			return 2
		}
		sh.UsedBy = used[n]
		if kind == starters.Roles {
			doc := "" // the doc whose roles the tree reads: only when nothing else holds the name
			if s.Workspace != "" {
				docs := pool.DocsWith(s.Workspace, n)
				for _, d := range docs {
					sh.UsedBy = append(sh.UsedBy, used[usedKey(d, n)]...)
				}
				sort.Strings(sh.UsedBy)
				if len(docs) > 0 && !pool.Has(s.Workspace, "", kind, n) {
					doc = docs[0]
				}
			}
			if root, _ := pool.Expand(n, pool.ReviewerLookup(s.Workspace, doc)); root != nil {
				sh.Tree = root.Members
			}
		}
		all = append(all, sh)
	}
	if str("json") == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		for _, sh := range all {
			if err := enc.Encode(sh); err != nil {
				c.Errf("%s: %v", cmd, err)
				return 2
			}
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	for i, sh := range all {
		if i > 0 {
			c.Outf("")
			c.Outf("---")
			c.Outf("")
		}
		c.Outf("%s", sh.Name)
		for _, t := range sh.Tiers {
			head := t.Tier
			if t.Tier != "built-in" {
				head += " (" + t.From + ")"
			}
			if t.ReplacesBuiltIn {
				head += " (replaces the built-in)"
			}
			c.Outf("%s", head)
			for _, l := range tierBody(t) {
				c.Outf("  %s", l)
			}
			if f := t.Filled; f != nil {
				c.Outf("")
				star := ""
				if f.WeightUnset || f.Disposition == "" {
					star = "; * is a default, which a setting can change"
				}
				c.Outf("filled in, as the reader gets it (weight %s, disposition %s, reads %s%s):",
					review.Starred(f.Weight, f.WeightUnset), review.Starred(cmp.Or(f.Disposition, review.Fair), f.Disposition == ""), f.Reads, star)
				for _, l := range strings.Split(strings.TrimRight(f.Role, "\n"), "\n") {
					c.Outf("%s", strings.TrimRight("  "+l, " "))
				}
			}
		}
		if len(sh.Tree) > 0 {
			c.Outf("")
			c.Outf("tree:")
			printTree(c, sh.Tree, "  ")
		}
		if len(sh.UsedBy) > 0 {
			c.Outf("")
			c.Outf("used by: %s", strings.Join(sh.UsedBy, ", "))
		}
	}
	return 0
}

// printTree prints a composite's members, each with its weight, its share of its parent and its
// effective share of the whole, as percentages, the members of a member indented under it.
func printTree(c cli.IO, nodes []*pool.Node, indent string) {
	for _, n := range nodes {
		c.Outf("%s%s  weight %g  share %.0f%%  effective %.0f%%", indent, n.Reviewer, n.Weight, n.Share*100, n.Effective*100)
		printTree(c, n.Members, indent+"  ")
	}
}

// tierBody is the lines a tier prints: the file as written, or a theme's files, formats, fonts and colors.
func tierBody(t ShownTier) []string {
	if t.Content != nil {
		var b bytes.Buffer
		_ = json.Indent(&b, t.Content, "", "  ")
		return strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
	}
	out := []string{"files: " + strings.Join(t.Files, ", ")}
	if len(t.Formats) > 0 {
		out = append(out, "makes: "+strings.Join(t.Formats, ", "))
	}
	if len(t.Fonts) > 0 {
		out = append(out, "fonts: "+strings.Join(t.Fonts, ", "))
	}
	if len(t.Colors) > 0 {
		out = append(out, "colors: "+strings.Join(t.Colors, ", "))
	}
	return out
}

// shown reads one item of a kind in each tier that holds it; false when none does.
func shown(s *session.Session, kind, name string) (Shown, bool) {
	sh := Shown{Name: name}
	if !names.ValidName(name) {
		return sh, false
	}
	if kind == starters.Themes {
		return shownTheme(s, name)
	}
	builtName := name
	if !(s.Workspace != "" && pool.HasOwn(s.Workspace, "", kind, name)) {
		builtName = names.Current(kind, name)
	}
	if b, ok := starters.Get(kind, builtName); ok {
		sh.Tiers = append(sh.Tiers, ShownTier{Tier: "built-in", From: "built-in", Content: raw(b), Filled: filled(kind, "", "", builtName)})
	}
	if s.Workspace != "" {
		rel := settings.LoadDirs(s.Workspace).Of(kind) + "/" + name + ".json"
		if b, err := os.ReadFile(filepath.Join(s.Workspace, filepath.FromSlash(rel))); err == nil {
			sh.Tiers = append(sh.Tiers, ShownTier{Tier: "workspace", From: rel, ReplacesBuiltIn: len(sh.Tiers) > 0, Content: raw(b), Filled: filled(kind, s.Workspace, "", name)})
		}
		if kind == starters.Roles {
			_, built := starters.Get(kind, builtName)
			for _, d := range pool.DocsWith(s.Workspace, name) {
				rel := docRoleRel(s.Workspace, d, name)
				if b, err := os.ReadFile(filepath.Join(s.Workspace, filepath.FromSlash(rel))); err == nil {
					sh.Tiers = append(sh.Tiers, ShownTier{Tier: "doc", From: rel, ReplacesBuiltIn: built, Content: raw(b), Filled: filled(kind, s.Workspace, d, name)})
				}
			}
		}
	}
	return sh, len(sh.Tiers) > 0
}

// filled is a role as its reader gets it, for a reviewer with extends or members.
func filled(kind, ws, doc, name string) *pool.Filled {
	if kind != starters.Roles {
		return nil
	}
	return pool.Fill(name, pool.ReviewerLookup(ws, doc))
}

// raw is a file's bytes as JSON when they are; a file that is not JSON is shown as a string.
func raw(b []byte) json.RawMessage {
	if json.Valid(b) {
		return json.RawMessage(bytes.TrimSpace(b))
	}
	q, _ := json.Marshal(string(b))
	return q
}

func shownTheme(s *session.Session, name string) (Shown, bool) {
	sh := Shown{Name: name}
	builtDir, _ := s.Home.FindItem("themes")
	one := func(tier, from, dir string, replaces bool) {
		t := ShownTier{Tier: tier, From: from, ReplacesBuiltIn: replaces}
		it := themeItems(filepath.Dir(dir))
		for _, x := range it {
			if x.Name == filepath.Base(dir) {
				t.Files, t.Formats = x.Files, x.Formats
			}
		}
		src, _ := os.ReadFile(filepath.Join(dir, "template.typ"))
		t.Fonts = themeinfo.Fonts(string(src))
		for _, col := range themeinfo.Colors(string(src)) {
			t.Colors = append(t.Colors, col.Name+" "+col.Default)
		}
		sh.Tiers = append(sh.Tiers, t)
	}
	own := ""
	if s.Workspace != "" {
		rel := settings.LoadDirs(s.Workspace).Themes + "/" + name + "/"
		if st, err := os.Stat(filepath.Join(s.Workspace, filepath.FromSlash(rel))); err == nil && st.IsDir() {
			own = rel
		}
	}
	builtName := name
	if own == "" {
		builtName = names.Current(names.KindThemes, name)
	}
	if st, err := os.Stat(filepath.Join(builtDir, builtName)); builtDir != "" && err == nil && st.IsDir() {
		one("built-in", "built-in", filepath.Join(builtDir, builtName), false)
	}
	if s.Workspace != "" {
		rel := settings.LoadDirs(s.Workspace).Themes + "/" + name + "/"
		if own != "" {
			one("workspace", rel, filepath.Join(s.Workspace, filepath.FromSlash(rel)), len(sh.Tiers) > 0)
		}
	}
	return sh, len(sh.Tiers) > 0
}
