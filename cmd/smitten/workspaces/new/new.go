// Package new is the workspaces new command.
package new

import (
	"bytes"
	"encoding/json"
	"fmt"
	iofs "io/fs"
	"os"
	"path/filepath"

	"smitten/cmd/smitten/install"
	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/jsonc"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "name", Type: "string", Default: "", Text: "the name to register the workspace under; the folder name if omitted"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "from", Type: "string", Default: "", Text: "copy this workspace (a registered name or a folder): its work.smit.json settings and the files of its rolesDir, themesDir and fonts folders; never its documents, exports or feedback; files already there are skipped"},
	{Name: "install-agent", Type: "bool", Default: "false", Text: "write the smitten block into the workspace's agent file: the same file smitten install agent claude writes"},
}

// Run creates a workspace, or turns an existing folder into one, and registers it.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("workspaces new", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("workspaces new: %v", err)
		return 2
	}
	if len(pos) != 1 {
		c.Errf("workspaces new: give one <folder>; use workspaces new <folder> [--name <name>] [--from <workspace>] [--install-agent]")
		return 2
	}
	s, err := session.Open(c, session.Options{Config: fs.Lookup("config").Value.String()})
	if err != nil {
		return session.Fail(c, err)
	}
	dir := settings.AbsFrom(c.HomeDir, c.WorkDir, pos[0])
	var donor string
	if from := fs.Lookup("from").Value.String(); from != "" {
		if donor, err = settings.FindWorkspace(from, s.User, c.WorkDir, c.HomeDir); err != nil {
			return session.Fail(c, err)
		}
		if same(donor, dir) {
			c.Errf("workspaces new: --from %s is the workspace being made", from)
			return 1
		}
	}
	name := fs.Lookup("name").Value.String()
	if name == "" {
		name = filepath.Base(dir)
	}
	// refuse before writing anything
	for n, p := range s.User.Workspaces {
		other := settings.AbsFrom(c.HomeDir, c.WorkDir, p)
		if n == name && !same(other, dir) {
			c.Errf("workspaces new: the name %q is registered to %s, not %s", name, other, dir)
			return 1
		}
		if same(other, dir) {
			c.Errf("workspaces new: %s is already registered as %q", dir, n)
			return 1
		}
	}
	if st, err := os.Stat(dir); err == nil && !st.IsDir() {
		c.Errf("workspaces new: %s is a file, not a folder", dir)
		return 1
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.Errf("workspaces new: %v", err)
		return 2
	}
	write := func(path string, data []byte) bool {
		if _, err := os.Lstat(path); err == nil {
			c.Outf("skipped %s", path)
			return true
		}
		if err := fsutil.WriteVia(dir, path, data); err != nil {
			c.Errf("workspaces new: %v", err)
			return false
		}
		c.Outf("wrote %s", path)
		return true
	}
	file, dirs := workspaceFile(), settings.DefaultDirs
	if donor != "" {
		b, err := os.ReadFile(filepath.Join(donor, "work.smit.json"))
		if err != nil {
			c.Errf("workspaces new: cannot read the settings of %s: %v", donor, err)
			return 2
		}
		file = b
	}
	if !write(filepath.Join(dir, "work.smit.json"), file) {
		return 2
	}
	if donor != "" {
		dirs = settings.LoadDirs(dir) // the folder names the copied settings give
	}
	// feedback/ is not made here: it stays out of sight until something writes to it
	for _, d := range []string{dirs.Src, dirs.Roles, dirs.Themes} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			c.Errf("workspaces new: %v", err)
			return 2
		}
	}
	if donor != "" {
		from := settings.LoadDirs(donor)
		for _, kind := range [][2]string{{from.Roles, dirs.Roles}, {from.Themes, dirs.Themes}, {from.Fonts, dirs.Fonts}} {
			if !copyFolder(c, settings.Join(donor, kind[0]), settings.Join(dir, kind[1]), write) {
				return 2
			}
		}
	}
	// register last, so running it again after a crash finishes the job
	if err := register(s, name, dir); err != nil {
		c.Errf("workspaces new: cannot write %s: %v", s.UserPath, err)
		return 2
	}
	c.Outf("registered %q as %s in %s", name, filepath.ToSlash(dir), s.UserPath)
	if fs.Lookup("install-agent").Value.String() == "true" {
		return installInto(c, dir, fs.Lookup("config").Value.String())
	}
	return 0
}

// installInto runs "smitten install agent claude" with the same asking when the rules file is
// already there. The workspace is registered before this runs, so a refused install never
// leaves a half-made workspace behind.
func installInto(c cli.IO, dir, config string) int {
	args := []string{"claude", dir}
	if config != "" {
		args = append(args, "--config", config)
	}
	return install.RunAgent(args, c)
}

// copyFolder hands every regular file under from, a symlink skipped, to write at the same place
// under to. A folder that is not there copies nothing.
func copyFolder(c cli.IO, from, to string, write func(path string, data []byte) bool) bool {
	ok := true
	filepath.WalkDir(from, func(p string, d iofs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		rel, _ := filepath.Rel(from, p)
		data, err := os.ReadFile(p)
		if err != nil {
			c.Errf("workspaces new: %v", err)
			ok = false
			return filepath.SkipAll
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(to, rel)), 0o755); err != nil || !write(filepath.Join(to, rel), data) {
			ok = false
			return filepath.SkipAll
		}
		return nil
	})
	return ok
}

func same(a, b string) bool {
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	sa, ea := os.Stat(a)
	sb, eb := os.Stat(b)
	return ea == nil && eb == nil && os.SameFile(sa, sb)
}

// register adds the workspace to the user's user.smit.json, keeping every other key, and makes
// it the default when it is the first. The file is written whole through a temporary file.
func register(s *session.Session, name, dir string) error {
	top := map[string]json.RawMessage{}
	if b, err := os.ReadFile(s.UserPath); err == nil {
		if err := json.Unmarshal(jsonc.Clean(b), &top); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	first := len(s.User.Workspaces) == 0
	ws := map[string]string{}
	for k, v := range s.User.Workspaces {
		ws[k] = v
	}
	ws[name] = filepath.ToSlash(dir)
	top["workspaces"] = mustJSON(ws)
	if _, has := top["default"]; first && !has {
		top["default"] = mustJSON(name)
	}
	out, err := marshal(top)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.UserPath), 0o755); err != nil {
		return err
	}
	return fsutil.WriteAtomic(s.UserPath, out)
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// workspaceFile names the folder keys with their defaults, so a person opening
// work.smit.json sees where each kind of file goes. feedback/ has no key.
func workspaceFile() []byte {
	d := settings.DefaultDirs
	return []byte(fmt.Sprintf("{\n  \"srcDir\": %q,\n  \"outDir\": %q,\n  \"rolesDir\": %q,\n  \"themesDir\": %q\n}\n",
		d.Src, d.Out, d.Roles, d.Themes))
}
