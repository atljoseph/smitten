// Package new is the themes new command.
package new

import (
	"os"
	"path/filepath"

	"smitten/internal/catalog"
	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/names"
	"smitten/internal/settings"
	"smitten/starters"
)

// Flags is the flag table.
var Flags = catalog.NewFlags("theme", "a built-in one (smit-default, smit-booklet, smit-brochure, smit-card, smit-program or smit-slides)")

// Run copies a theme folder to <themesDir>/<name> in the workspace and prints the path. It
// refuses to overwrite.
func Run(args []string, c cli.IO) int {
	p, code, ok := catalog.ParseNew(c, "themes new", Flags, "", args)
	if !ok {
		return code
	}
	s, code, ok := catalog.OpenNew(c, "themes new", starters.Themes, p)
	if !ok {
		return code
	}
	if !names.ValidName(p.From) {
		c.Errf("themes new: --from %q is not a theme name", p.From)
		return 2
	}
	builtIn, looked := s.Home.FindItem("themes")
	if builtIn == "" {
		c.Errf("themes new: the themes folder was not found. Looked in: %v", looked)
		return 2
	}
	dir := settings.Join(s.Workspace, settings.LoadDirs(s.Workspace).Themes)
	target := filepath.Join(dir, p.Name)
	if _, err := os.Lstat(target); err == nil {
		c.Errf("themes new: %s already exists; nothing was changed", target)
		return 1
	}
	src, _ := settings.ThemeDir(s.Donor, builtIn, p.From)
	if st, err := os.Stat(src); err != nil || !st.IsDir() {
		c.Errf("themes new: --from %q is neither a folder in %s nor a built-in theme%s", p.From, settings.Join(s.Donor, settings.LoadDirs(s.Donor).Themes), catalog.InWorkspace(p.FromWorkspace))
		return 2
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.Errf("themes new: %v", err)
		return 2
	}
	tmp := filepath.Join(dir, fsutil.TmpName(""))
	defer os.RemoveAll(tmp)
	if err := fsutil.CopyTree(src, tmp, nil); err != nil {
		c.Errf("themes new: %v", err)
		return 2
	}
	if err := os.Rename(tmp, target); err != nil {
		c.Errf("themes new: %v", err)
		return 2
	}
	c.Outf("%s", target)
	return 0
}
