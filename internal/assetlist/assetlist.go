// Package assetlist is assets list, image list and qr list: what the assets folders, the pictures
// and the QR codes of a workspace's docs hold. The three share the flags and the walk over the
// workspaces, docs and versions.
package assetlist

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// Flags is the flag table of the three commands.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "all-workspaces", Type: "bool", Default: "false", Text: "every workspace the user's user.smit.json registers, in name order, each headed \"== workspace <name>\", blocks split by a blank line, --- and a blank line; with --json each entry gains a workspace field; cannot be used with --workspace or --doc"},
	{Name: "doc", Type: "string", Default: "", Text: "only this doc's version: <doc> (its current version) or <doc>/<version>; without it every version of every doc is read"},
	{Name: "json", Type: "bool", Default: "false", Text: "print the rows as one compact JSON array"},
}

// scan is one command's start: the flags read and the session opened.
type scan struct {
	cmd   string
	c     cli.IO
	s     *session.Session
	words []string
	json  bool
	all   bool
	doc   string
}

// open reads the flags. words says whether the command takes words to filter by. A non-zero code
// means the command is finished.
func open(cmd string, args []string, c cli.IO, words bool) (*scan, int) {
	fs := cli.NewFlagSet(cmd, Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return nil, 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	if len(pos) > 0 && !words {
		c.Errf("%s: takes no arguments, got %q", cmd, pos)
		return nil, 2
	}
	sc := &scan{cmd: cmd, c: c, words: pos, json: str("json") == "true", all: str("all-workspaces") == "true", doc: str("doc")}
	if sc.all && str("workspace") != "" {
		c.Errf("%s: --all-workspaces and --workspace cannot be used together", cmd)
		return nil, 2
	}
	if sc.all && sc.doc != "" {
		c.Errf("%s: --doc and --all-workspaces cannot be used together", cmd)
		return nil, 2
	}
	sc.s, err = session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: !sc.all})
	if err != nil {
		return nil, session.Fail(c, err)
	}
	return sc, 0
}

// block is one workspace to read.
type block struct{ name, path string }

// blocks lists the workspaces the command reads. code is 1 when a registered workspace holds no
// work.smit.json (the rest are still read) or none is registered.
func (sc *scan) blocks() (out []block, code int) {
	if !sc.all {
		return []block{{sc.s.WorkspaceName(), sc.s.Workspace}}, 0
	}
	if len(sc.s.User.Workspaces) == 0 {
		sc.c.Errf("%s: no workspaces are registered in %s", sc.cmd, sc.s.UserPath)
		return nil, 1
	}
	for _, n := range sc.s.RegisteredNames() {
		ws := settings.AbsFrom(sc.c.HomeDir, sc.c.WorkDir, sc.s.User.Workspaces[n])
		if _, err := os.Stat(filepath.Join(ws, "work.smit.json")); err != nil {
			sc.c.Errf("%s: workspace %q at %s holds no work.smit.json", sc.cmd, n, ws)
			code = 1
			continue
		}
		out = append(out, block{n, ws})
	}
	return out, code
}

// versions resolves each version to read in ws: the one --doc names, or every version of every
// doc. A version that does not resolve is left out; --doc naming one that does not is code 2.
func (sc *scan) versions(ws string) ([]*settings.Resolved, int) {
	assets, _ := sc.s.Home.FindItem("assets")
	resolve := func(doc, version string) (*settings.Resolved, error) {
		return settings.Resolve(ws, doc, version, sc.s.BuiltIn, sc.s.User, nil, assets, sc.c.HomeDir)
	}
	if sc.doc != "" {
		doc, version, _ := strings.Cut(sc.doc, "/")
		res, err := resolve(doc, version)
		if err != nil {
			return nil, session.Fail(sc.c, err)
		}
		if res.Version == "" {
			sc.c.Errf("%s: the doc %q has no current version; name one with --doc %s/<version>", sc.cmd, doc, doc)
			return nil, 2
		}
		return []*settings.Resolved{res}, 0
	}
	var out []*settings.Resolved
	for _, d := range settings.ListDocs(ws) {
		for _, v := range settings.ListVersions(settings.DocDir(ws, d)) {
			if res, err := resolve(d, v); err == nil && res.Version != "" {
				out = append(out, res)
			}
		}
	}
	return out, 0
}

// matches says whether every word is in text, ignoring case; no words match everything.
func (sc *scan) matches(text string) bool {
	text = strings.ToLower(text)
	for _, w := range sc.words {
		if !strings.Contains(text, strings.ToLower(w)) {
			return false
		}
	}
	return true
}

// run reads each workspace with rows (the rows of one workspace, as JSON-able values) and prints
// them with text, which prints one workspace's rows. A workspace with no rows prints nothing.
func run[T any](sc *scan, rows func(ws string) ([]T, int), withWorkspace func(*T, string), text func([]T), hint func()) int {
	bs, code := sc.blocks()
	entries := []T{}
	first, printed := true, false
	for _, b := range bs {
		r, rc := rows(b.path)
		if rc != 0 {
			return rc
		}
		if sc.json {
			for _, x := range r {
				if sc.all {
					withWorkspace(&x, b.name)
				}
				entries = append(entries, x)
			}
			continue
		}
		if len(r) == 0 {
			continue
		}
		if sc.all {
			if !first {
				sc.c.Outf("")
				sc.c.Outf("---")
				sc.c.Outf("")
			}
			sc.c.Outf("== workspace %s", b.name)
		}
		first = false
		text(r)
		printed = true
	}
	if printed && hint != nil {
		hint()
	}
	if !printed && !sc.json && code == 0 { // on stderr: stdout holds only rows
		what := map[string]string{"assets list": "assets folders", "image list": "pictures", "qr list": "QR codes"}[sc.cmd]
		if len(sc.words) > 0 {
			sc.c.Errf("%s: no %s with %q", sc.cmd, what, strings.Join(sc.words, " "))
		} else {
			sc.c.Errf("%s: no %s here", sc.cmd, what)
		}
	}
	if sc.json {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(entries); err != nil {
			sc.c.Errf("%s: %v", sc.cmd, err)
			return 2
		}
		sc.c.Stdout.Write(buf.Bytes())
	}
	return code
}
