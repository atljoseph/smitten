// Package new is the themes colors new command.
package new

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"docsmith/internal/cli"
	"docsmith/internal/fsutil"
	"docsmith/internal/ordjson"
	"docsmith/internal/session"
	"docsmith/internal/settings"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json"},
	{Name: "from", Type: "string", Default: "", Text: "copy the colors.named of this doc's version, <doc> (its current version) or <doc>/<version>, instead of giving a name and a value: the names after it, or all of them when none is named"},
	session.FromWorkspaceFlag,
}

// Run writes colors.named.<name> into the workspace's work.smith.json and prints each color it
// wrote. A name that is already there is refused and nothing is written.
func Run(args []string, c cli.IO) int {
	const cmd = "themes colors new"
	fs := cli.NewFlagSet(cmd, Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	from := fs.Lookup("from").Value.String()
	fromWS, ok := session.FromWorkspace(c, cmd, fs)
	if !ok {
		return 2
	}
	if from == "" && len(pos) != 2 {
		c.Errf("%s: give a <name> and a <#rrggbb>; use %s <name> <#rrggbb> or %s --from <doc>[/<version>] [<name>...]", cmd, cmd, cmd)
		return 2
	}
	var given []string // the names, and with no --from the one value
	if from == "" {
		given = pos[:1]
		if !settings.ValidHexColor(pos[1]) {
			c.Errf("%s: %q is not a colour written #rrggbb", cmd, pos[1])
			return 2
		}
	} else {
		given = pos
	}
	for _, n := range given {
		if !settings.ValidSwatchName(n) {
			c.Errf("%s: the name %q must be lower-case letters, digits and hyphens and start with a letter", cmd, n)
			return 2
		}
	}
	s, err := session.Open(c, session.Options{Workspace: fs.Lookup("workspace").Value.String(), Config: fs.Lookup("config").Value.String(), FromWorkspace: fromWS, NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	add := map[string]string{}
	var order []string
	if from == "" {
		add[given[0]], order = pos[1], given
	} else {
		doc, version, _ := strings.Cut(from, "/")
		assets, _ := s.Home.FindItem("assets")
		res, err := settings.Resolve(s.Donor, doc, version, s.BuiltIn, s.User, nil, assets, c.HomeDir)
		if err != nil {
			if fromWS != "" {
				err = fmt.Errorf("%v (looked in the workspace %q given by --from-workspace)", err, fromWS)
			}
			return session.Fail(c, err)
		}
		if res.Version == "" {
			c.Errf("%s: the doc %q has no current version; name one with --from %s/<version>", cmd, doc, doc)
			return 2
		}
		var named map[string]string
		if m := res.Layers.Manuscript; m != nil && m.Colors != nil {
			named = m.Colors.Named
		}
		order = given
		if len(order) == 0 {
			for n := range named {
				order = append(order, n)
			}
			sort.Strings(order)
		}
		if len(order) == 0 {
			c.Errf("%s: %s/%s has no colors.named to copy", cmd, doc, res.Version)
			return 2
		}
		for _, n := range order {
			v, ok := named[n]
			if !ok {
				c.Errf("%s: %s/%s has no color named %q in colors.named", cmd, doc, res.Version, n)
				return 2
			}
			add[n] = v
		}
	}
	path := filepath.Join(s.Workspace, "work.smith.json")
	b, err := os.ReadFile(path)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	out, err := withColors(b, order, add)
	if err != nil {
		if _, dup := err.(exists); dup {
			c.Errf("%s: %v; nothing was changed", cmd, err)
			return 1
		}
		c.Errf("%s: cannot change %s: %v", cmd, path, err)
		return 2
	}
	if err := fsutil.WriteAtomic(path, out); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	for _, n := range order {
		c.Outf("colors.named.%s %s in %s", n, add[n], path)
	}
	return 0
}

// exists is the error of a name colors.named already holds.
type exists string

func (e exists) Error() string { return "colors.named." + string(e) + " is already in work.smith.json" }

// withColors returns the work.smith.json bytes b with colors.named.<name> added for each name in
// order, every other key kept with its value and place. A name already there is an exists error.
func withColors(b []byte, order []string, add map[string]string) ([]byte, error) {
	top, err := ordjson.Members(b)
	if err != nil {
		return nil, err
	}
	find := ordjson.Find
	var colors, named []ordjson.Member
	ci := find(top, "colors")
	if ci >= 0 {
		if colors, err = ordjson.Members(top[ci].Val); err != nil {
			return nil, fmt.Errorf("colors: %w", err)
		}
	}
	ni := find(colors, "named")
	if ni >= 0 {
		if named, err = ordjson.Members(colors[ni].Val); err != nil {
			return nil, fmt.Errorf("colors.named: %w", err)
		}
	}
	for _, n := range order {
		if find(named, n) >= 0 {
			return nil, exists(n)
		}
	}
	for _, n := range order {
		v, _ := json.Marshal(add[n])
		named = append(named, ordjson.Member{Key: n, Val: v})
	}
	nv, _ := ordjson.Object(named, "    ")
	if ni >= 0 {
		colors[ni].Val = nv
	} else {
		colors = append(colors, ordjson.Member{Key: "named", Val: nv})
	}
	cv, _ := ordjson.Object(colors, "  ")
	if ci >= 0 {
		top[ci].Val = cv
	} else {
		top = append(top, ordjson.Member{Key: "colors", Val: cv})
	}
	out, err := ordjson.Object(top, "")
	return append(out, '\n'), err
}
