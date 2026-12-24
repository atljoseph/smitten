// Package new is the assets new command: it declares an assets folder.
package new

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"docsmith/internal/assetmeta"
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
	{Name: "doc", Type: "string", Default: "", Text: "declare the alias in this doc's doc.smith.json (<doc>), or in one version's manuscript.smith.json (<doc>/<version>); without it, in the workspace's work.smith.json"},
}

// exists is the error of an alias the file already declares.
type exists string

func (e exists) Error() string { return "the alias " + string(e) + " is already declared" }

// Run makes the folder when it is missing, with an empty assets.smith.json, and adds {alias, path}
// to the assets of the file the flags name. An alias that is reserved or already declared at that
// level is exit 1 and nothing changes.
func Run(args []string, c cli.IO) int {
	const cmd = "assets new"
	fs := cli.NewFlagSet(cmd, Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 2 {
		c.Errf("%s: give <alias> and <folder>; use %s <alias> <folder> [--doc <doc>[/<version>]]", cmd, cmd)
		return 2
	}
	alias, folder := pos[0], pos[1]
	if alias == settings.DocsmithAlias || settings.Reserved(alias) {
		c.Errf("%s: the alias %q is reserved: docsmith, sections and every name that starts with _ are kept for docsmith's own folders; nothing was changed", cmd, alias)
		return 1
	}
	if strings.ContainsAny(alias, "/\\") || alias == "." || alias == ".." {
		c.Errf("%s: the alias %q must be one name, with no slash", cmd, alias)
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: fs.Lookup("workspace").Value.String(), Config: fs.Lookup("config").Value.String(), NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	target := filepath.Join(s.Workspace, "work.smith.json")
	if d := fs.Lookup("doc").Value.String(); d != "" {
		doc, version, _ := strings.Cut(d, "/")
		dir := settings.DocDir(s.Workspace, doc)
		if st, err := os.Stat(filepath.Join(dir, "doc.smith.json")); err != nil || st.IsDir() || doc == "" || strings.HasPrefix(doc, ".") {
			c.Errf("%s: the doc %q does not exist in %s", cmd, doc, s.Workspace)
			return 2
		}
		target = filepath.Join(dir, "doc.smith.json")
		if version != "" {
			if _, err := os.Stat(filepath.Join(dir, version, "manuscript.smith.json")); err != nil {
				c.Errf("%s: the version %q does not exist in the doc %q", cmd, version, doc)
				return 2
			}
			target = filepath.Join(dir, version, "manuscript.smith.json")
		}
	}
	abs := settings.AbsFrom(c.HomeDir, c.WorkDir, folder)
	path := filepath.ToSlash(abs)
	if r, err := filepath.Rel(filepath.Dir(target), abs); err == nil {
		path = filepath.ToSlash(r)
	}
	b, err := os.ReadFile(target)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	out, err := with(b, alias, path)
	if err != nil {
		if _, dup := err.(exists); dup {
			c.Errf("%s: %v in %s; nothing was changed", cmd, err, target)
			return 1
		}
		c.Errf("%s: cannot change %s: %v", cmd, target, err)
		return 2
	}
	if st, err := os.Stat(abs); err == nil && !st.IsDir() {
		c.Errf("%s: %s is a file, not a folder", cmd, abs)
		return 2
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	meta := filepath.Join(abs, assetmeta.File)
	if _, err := os.Stat(meta); err != nil {
		if err := fsutil.WriteAtomic(meta, []byte("{}\n")); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 2
		}
	}
	if err := fsutil.WriteAtomic(target, out); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	c.Outf("assets %s %s in %s", alias, path, target)
	return 0
}

// with returns the settings file bytes b with {alias, path} added to assets, every other key kept
// with its value and place.
func with(b []byte, alias, path string) ([]byte, error) {
	top, err := ordjson.Members(b)
	if err != nil {
		return nil, err
	}
	var list []json.RawMessage
	ai := ordjson.Find(top, "assets")
	if ai >= 0 {
		if err := json.Unmarshal(top[ai].Val, &list); err != nil {
			return nil, fmt.Errorf("assets: %w", err)
		}
	}
	for _, e := range list {
		var a settings.Alias
		if json.Unmarshal(e, &a) == nil && a.Alias == alias {
			return nil, exists(alias)
		}
	}
	entry, _ := json.Marshal(settings.Alias{Alias: alias, Path: path})
	list = append(list, entry)
	val, err := json.Marshal(list)
	if err != nil {
		return nil, err
	}
	if ai >= 0 {
		top[ai].Val = val
	} else {
		top = append(top, ordjson.Member{Key: "assets", Val: val})
	}
	o, err := ordjson.Object(top, "")
	return append(o, '\n'), err
}
