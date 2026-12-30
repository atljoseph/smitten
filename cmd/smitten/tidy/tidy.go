// Package tidy is the tidy command: it removes generated leftovers from a workspace and from
// the temp folder, and never touches an original, a manuscript, a finished export file,
// feedback, reviews or iterations.
package tidy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/rules"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/site"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "dry-run", Type: "bool", Default: "false", Text: "list what would be removed and remove nothing"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {dryRun, paths}; paths are what was removed, or with --dry-run what would be"},
}

const (
	tmpPrefix = ".smit-tmp-"
	oldPrefix = ".smit-old-" // an extract result set aside by a crashed run
)

// Run removes the leftovers.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("tidy", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("tidy: %v", err)
		return 2
	}
	if len(pos) != 0 {
		c.Errf("tidy: takes no arguments; use tidy [--dry-run] [--workspace <name or folder>]")
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	wsLayer, fnd := settings.Read(filepath.Join(s.Workspace, "work.smit.json"), settings.Workspace, "work.smit.json")
	if rules.HasErrors(fnd) {
		return session.Fail(c, fmt.Errorf("cannot read the workspace settings:\n%s", strings.TrimRight(rules.Lines(fnd), "\n")))
	}
	exportDir := settings.AbsFrom(c.HomeDir, s.Workspace, settings.Merge(s.BuiltIn, s.User, wsLayer).OutDir)

	var paths []string
	// bad reports a read failure. A missing folder is not one: it just holds no leftovers.
	bad := func(dir string, err error) bool {
		if err == nil || os.IsNotExist(err) {
			return false
		}
		c.Errf("tidy: cannot read %s: %v", dir, err)
		return true
	}
	addTmp := func(dir string) bool {
		l, err := tmpIn(dir)
		if bad(dir, err) {
			return false
		}
		paths = append(paths, l...)
		return true
	}
	for _, d := range settings.ListDocs(s.Workspace) {
		docDir := settings.DocDir(s.Workspace, d)
		for _, v := range settings.ListVersions(docDir) {
			if isDir(filepath.Join(docDir, v, "extracted")) {
				paths = append(paths, filepath.Join(docDir, v, "extracted"))
			}
		}
		if !addTmp(docDir) {
			return 1
		}
	}
	if !addTmp(s.Workspace) {
		return 1
	}
	if exportDir != "" {
		ds, err := subdirs(exportDir)
		if bad(exportDir, err) || !addTmp(exportDir) {
			return 1
		}
		for _, d := range ds {
			dir := settings.ExportDir(exportDir, d)
			fs, err := subdirs(dir)
			if bad(dir, err) || !addTmp(dir) {
				return 1
			}
			for _, f := range fs { // the folders of pictures and of pages
				if !slices.ContainsFunc(append(settings.FormatList(), "assets"), func(what string) bool { return strings.HasSuffix(f, "-"+what) }) {
					continue
				}
				if !addTmp(filepath.Join(dir, f)) {
					return 1
				}
			}
		}
	}
	tmp := session.TmpParent(c)
	for _, n := range []string{session.PreviewDir, session.GalleryDir, "smitten-extract"} {
		if isDir(filepath.Join(tmp, n)) {
			paths = append(paths, filepath.Join(tmp, n))
		}
	}
	sites, err := subdirs(filepath.Join(tmp, site.Dir))
	if bad(filepath.Join(tmp, site.Dir), err) {
		return 1
	}
	for _, d := range sites { // one that stopped before its last page stays, so the next run goes on
		dir := filepath.Join(tmp, site.Dir, d)
		if l, err := site.Load(dir); err == nil && l != nil && l.Done {
			paths = append(paths, dir)
		}
	}
	ents, err := os.ReadDir(tmp)
	if bad(tmp, err) {
		return 1
	}
	for _, e := range ents {
		if e.IsDir() && strings.HasPrefix(e.Name(), "smitten-work-") {
			paths = append(paths, filepath.Join(tmp, e.Name()))
		}
	}
	sort.Strings(paths)
	dry := str("dry-run") == "true"
	asJSON := str("json") == "true"
	failed := false
	done := []string{}
	for _, p := range paths {
		if dry {
			done = append(done, p)
			if !asJSON {
				c.Outf("would remove %s", p)
			}
			continue
		}
		if err := os.RemoveAll(p); err != nil {
			c.Errf("tidy: cannot remove %s: %v", p, err)
			failed = true
			continue
		}
		done = append(done, p)
		if !asJSON {
			c.Outf("removed %s", p)
		}
	}
	if asJSON {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(struct {
			DryRun bool     `json:"dryRun"`
			Paths  []string `json:"paths"`
		}{dry, done}); err != nil {
			c.Errf("tidy: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
	}
	if failed {
		return 1
	}
	return 0
}

func isDir(p string) bool {
	st, err := os.Lstat(p)
	return err == nil && st.IsDir()
}

// tmpIn lists the .smit-tmp-* files and folders directly inside dir, and nothing deeper.
func tmpIn(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), tmpPrefix) || strings.HasPrefix(e.Name(), oldPrefix) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out, nil
}

func subdirs(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() && !strings.HasPrefix(e.Name(), tmpPrefix) && !strings.HasPrefix(e.Name(), oldPrefix) {
			out = append(out, e.Name())
		}
	}
	return out, nil
}
