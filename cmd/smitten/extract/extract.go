// Package extract is the extract command: it reads a source into the extracted layout in a
// temp folder (or a folder given with --out), for a reviewer reading an export.
package extract

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/extract"
	"smitten/internal/fsutil"
	"smitten/internal/names"
	"smitten/internal/rules"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/site"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json, read only for a web address"},
	{Name: "out", Type: "string", Default: "", Text: "write the layout into this folder, which must not exist or must be empty; the temp folder smitten-extract/<name> if omitted"},
	{Name: "add", Type: "string", Default: "", Text: "for a web address: bring in these pages too, one or more addresses with a space between them; one ending in * is every link that starts so"},
	{Name: "look", Type: "bool", Default: "false", Text: "for a web address: print the links of the start page, or of the pages in --add, open none of them and stop; after that only pages named with --add come in"},
	{Name: "max", Type: "int", Default: strconv.Itoa(site.Defaults.MaxPages), Text: "for a web address: bring in at most this many pages; a page named with --add comes in anyway"},
	{Name: "skip", Type: "string", Default: "", Text: "for a web address: leave these pages out, one or more addresses with a space between them; one ending in * is every address that starts so"},
}

// Run reads one source.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("extract", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("extract: %v", err)
		return 2
	}
	if len(pos) != 1 {
		c.Errf("extract: give one source; use extract <file or address> [--out <folder>] [--look] [--add <addresses>] [--skip <addresses>] [--max <n>]")
		return 2
	}
	src, out := settings.AbsFrom(c.HomeDir, c.WorkDir, pos[0]), fs.Lookup("out").Value.String()
	pick := Pick{Add: strings.Fields(fs.Lookup("add").Value.String()), Skip: strings.Fields(fs.Lookup("skip").Value.String())}
	look, most := fs.Lookup("look").Value.String() == "true", fs.Lookup("max").Value.String()
	if pick.Max, err = strconv.Atoi(most); err != nil || pick.Max < 1 {
		c.Errf("extract: --max %q is not a number of pages, 1 or more", most)
		return 2
	}
	maxGiven := false
	fs.Visit(func(f *flag.Flag) { maxGiven = maxGiven || f.Name == "max" })
	if look && out != "" {
		c.Errf("extract: --look writes no folder, so it takes no --out")
		return 2
	}
	if site.IsURL(pos[0]) {
		s, err := session.Open(c, session.Options{Config: fs.Lookup("config").Value.String()})
		if err != nil {
			return session.Fail(c, err)
		}
		layers := []*settings.Layer{s.User}
		if s.Workspace != "" {
			l, found := settings.Read(filepath.Join(s.Workspace, "work.smit.json"), settings.Workspace, "work.smit.json")
			if rules.HasErrors(found) {
				c.Errf("extract: cannot read the workspace settings:\n%s", strings.TrimRight(rules.Lines(found), "\n"))
				return 2
			}
			layers = append(layers, l)
		}
		if look {
			if err := Look(c, pos[0], pick, layers...); err != nil {
				c.Errf("extract: %v", err)
				return 1
			}
			return 0
		}
		if src, err = Website(c, "extract", pos[0], pick, layers...); err != nil {
			c.Errf("extract: %v", err)
			return 1
		}
	} else if len(pick.Add)+len(pick.Skip) > 0 || look || maxGiven {
		c.Errf("extract: --look, --add, --skip and --max go with a web address only")
		return 2
	}
	ext, ok := extract.TypeOf(src)
	if !ok {
		c.Errf("extract: %q is not a type extract reads; it reads %s", filepath.Base(src), strings.Join(extract.Types, ", "))
		return 2
	}
	if _, err := os.Stat(src); err != nil {
		c.Errf("extract: cannot open %s: %v", src, err)
		return 2
	}
	tl, err := extract.ToolsFor(c, extract.NeedsPandoc(ext))
	if err != nil {
		return session.Fail(c, err)
	}
	var target string
	if out != "" {
		target = settings.AbsFrom(c.HomeDir, c.WorkDir, out)
		if ents, err := os.ReadDir(target); err == nil {
			if len(ents) > 0 {
				c.Errf("extract: %s is not empty; extract never wipes a folder it did not make", target)
				return 1
			}
		} else if !os.IsNotExist(err) {
			c.Errf("extract: cannot use %s: %v", target, err)
			return 2
		}
	} else {
		target = filepath.Join(session.TmpParent(c), "smitten-extract", names.SourceName(filepath.Base(src), settings.DefaultDirs.All()))
	}
	parent := filepath.Dir(target)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		c.Errf("extract: %v", err)
		return 2
	}
	asidePrefix := ".smit-old-" + filepath.Base(target) + "-"
	// An earlier run may have crashed after moving the old result aside. If the target is missing,
	// put one aside copy back; any other aside copy is deleted (best effort, with a warning).
	_, lerr := os.Lstat(target)
	if lerr != nil && !os.IsNotExist(lerr) {
		c.Errf("extract: cannot use %s: %v", target, lerr)
		return 2
	}
	present := lerr == nil
	// Only the default folder is ours; with --out the parent belongs to the user, so skip the scan.
	if out == "" {
		if ents, err := os.ReadDir(parent); err != nil {
			c.Errf("extract: warning: cannot look for an earlier result in %s: %v", parent, err)
		} else {
			for _, e := range ents {
				if !isAsideSuffix(strings.TrimPrefix(e.Name(), asidePrefix)) || !strings.HasPrefix(e.Name(), asidePrefix) {
					continue
				}
				aside := filepath.Join(parent, e.Name())
				if !present {
					if err := os.Rename(aside, target); err != nil {
						c.Errf("extract: warning: cannot restore %s: %v", aside, err)
					} else {
						present = true
					}
					continue
				}
				if err := os.RemoveAll(aside); err != nil {
					c.Errf("extract: warning: cannot remove the leftover %s: %v", aside, err)
				}
			}
		}
	}
	tmp := filepath.Join(parent, fsutil.TmpName(""))
	if err := os.Mkdir(tmp, 0o755); err != nil {
		c.Errf("extract: %v", err)
		return 2
	}
	defer os.RemoveAll(tmp)
	if _, err := extract.Build(src, tmp, tl, extract.Defaults); err != nil {
		return fail(c, err)
	}
	// Move the old target aside, move the new one in, then delete the old one,
	// so a failed rename never leaves the target missing. After a hard crash between the two
	// renames the aside folder (".smit-old-<name>-*") is the recovery copy; the next run restores it.
	old := ""
	if _, err := os.Lstat(target); err == nil {
		old = filepath.Join(parent, asidePrefix+fsutil.Suffix())
		if err := os.Rename(target, old); err != nil {
			c.Errf("extract: cannot move the old result aside: %v", err)
			return 2
		}
	} else if !os.IsNotExist(err) {
		c.Errf("extract: cannot use %s: %v", target, err)
		return 2
	}
	if err := os.Rename(tmp, target); err != nil {
		if old != "" {
			_ = os.Rename(old, target) // put the old result back
		}
		c.Errf("extract: cannot move the result into place: %v", err)
		return 2
	}
	if old != "" {
		if err := os.RemoveAll(old); err != nil {
			c.Errf("extract: warning: cannot remove the old result %s: %v", old, err)
		}
	}
	c.Outf("%s", target)
	return 0
}

// isAsideSuffix reports whether s is exactly a random suffix from fsutil.Suffix (8 hex digits), so
// the aside of a longer name ("guide-2") is never taken for the aside of "guide".
func isAsideSuffix(s string) bool {
	if len(s) != len(fsutil.Suffix()) {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}

func fail(c cli.IO, err error) int {
	var r *extract.Refusal
	if errors.As(err, &r) {
		c.Errf("extract: %s", r.Msg)
		return 1
	}
	c.Errf("extract: %v", err)
	return 2
}
