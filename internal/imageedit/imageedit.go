// Package imageedit is image show, add, update and remove: they find a picture through an alias and
// keep the picture file and its entry in the folder's assets.smith.json together.
package imageedit

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"docsmith/internal/assemble"
	"docsmith/internal/assetmeta"
	"docsmith/internal/cli"
	"docsmith/internal/fsutil"
	"docsmith/internal/ordjson"
	"docsmith/internal/rules"
	"docsmith/internal/session"
	"docsmith/internal/settings"
)

var base = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json"},
	{Name: "doc", Type: "string", Default: "", Text: "find the alias as this version sees it: <doc> (its current version) or <doc>/<version>, so an alias of the doc or manuscript counts; without it only the workspace's and the user's aliases are known"},
}

// fields are the entry fields the flags set, in the order assets.smith.json lists them: the flag
// and the key.
var fields = [][2]string{{"alt", "alt"}, {"caption", "caption"}, {"caption-long", "captionLong"}, {"source", "source"}, {"license", "license"}, {"comment", "comment"}}

func fieldFlags(clear bool) []cli.Flag {
	text := map[string]string{
		"alt":          "the picture described in words, for a reader who cannot see it",
		"caption":      "the short caption",
		"caption-long": "the long caption (captionLong)",
		"source":       "where the picture came from",
		"license":      "the license it is used under",
		"comment":      "a note for the people who keep the file",
	}
	var out []cli.Flag
	for _, f := range fields {
		t := text[f[0]]
		switch {
		case clear && f[0] == "alt":
			t += "; --alt \"\" is allowed"
		case clear:
			t += "; an empty value clears it"
		case f[0] == "alt":
			t += "; required"
		}
		out = append(out, cli.Flag{Name: f[0], Type: "string", Default: "", Text: t})
	}
	return out
}

// Flag tables of the four commands.
var (
	ShowFlags   = append(append([]cli.Flag{}, base...), cli.Flag{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {alias, file, path, bytes, format, width, height, entry}; width and height are left out when the format's size is not read, entry is null when the picture has none"})
	AddFlags    = append(append([]cli.Flag{}, base...), fieldFlags(false)...)
	UpdateFlags = append(append([]cli.Flag{}, base...), fieldFlags(true)...)
	RemoveFlags = base
)

type run struct {
	cmd string
	c   cli.IO
	fs  *flag.FlagSet
	s   *session.Session
}

func (r *run) str(n string) string { return r.fs.Lookup(n).Value.String() }

// given says whether the flag was written on the command line.
func (r *run) given(n string) bool {
	g := false
	r.fs.Visit(func(f *flag.Flag) { g = g || f.Name == n })
	return g
}

func start(cmd string, flags []cli.Flag, args []string, c cli.IO) (*run, []string, int) {
	fs := cli.NewFlagSet(cmd, flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return nil, nil, 2
	}
	return &run{cmd: cmd, c: c, fs: fs}, pos, 0
}

// open opens the session and finds the folder of an alias, as the doc in --doc sees it.
func (r *run) open(alias string) (string, int) {
	s, err := session.Open(r.c, session.Options{Workspace: r.str("workspace"), Config: r.str("config"), NeedWorkspace: true})
	if err != nil {
		return "", session.Fail(r.c, err)
	}
	r.s = s
	aliases, code := r.aliases()
	if code != 0 {
		return "", code
	}
	for _, a := range aliases {
		if a.Name == alias {
			return a.Dir, 0
		}
	}
	r.c.Errf("%s: the alias %q is not declared; docsmith assets list shows them, and docsmith assets new declares one", r.cmd, alias)
	return "", 2
}

func (r *run) aliases() ([]settings.AliasDecl, int) {
	assets, _ := r.s.Home.FindItem("assets")
	if d := r.str("doc"); d != "" {
		doc, version, _ := strings.Cut(d, "/")
		res, err := settings.Resolve(r.s.Workspace, doc, version, r.s.BuiltIn, r.s.User, nil, assets, r.c.HomeDir)
		if err != nil {
			return nil, session.Fail(r.c, err)
		}
		if res.Version == "" {
			r.c.Errf("%s: the doc %q has no current version; name one with --doc %s/<version>", r.cmd, doc, doc)
			return nil, 2
		}
		return res.Aliases, 0
	}
	wl, _ := settings.Read(filepath.Join(r.s.Workspace, "work.smith.json"), settings.Workspace, "work.smith.json")
	al, _ := settings.Aliases(r.c.HomeDir, assets, nil, nil, wl, r.s.User)
	return al, 0
}

// picture splits <alias>/<file>.
func (r *run) picture(arg string) (alias, file string, ok bool) {
	alias, file, ok = strings.Cut(arg, "/")
	if !ok || alias == "" || file == "" {
		r.c.Errf("%s: %q is not <alias>/<file>", r.cmd, arg)
		return "", "", false
	}
	return alias, file, true
}

func quote(v string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	return bytes.TrimSpace(b.Bytes())
}

// readMeta reads a folder's assets.smith.json as its entries in file order; a missing file is empty.
func readMeta(path string) ([]ordjson.Member, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, nil
	}
	return ordjson.Members(b)
}

func writeMeta(path string, ms []ordjson.Member) error {
	o, err := ordjson.Object(ms, "")
	if err != nil {
		return err
	}
	return fsutil.WriteAtomic(path, append(o, '\n'))
}

// entryMembers is the entry the flags give for add: only the fields that are not empty, alt always.
func (r *run) entryMembers() []ordjson.Member {
	var ms []ordjson.Member
	for _, f := range fields {
		if v := r.str(f[0]); v != "" || f[0] == "alt" {
			ms = append(ms, ordjson.Member{Key: f[1], Val: quote(v)})
		}
	}
	return ms
}

func entryJSON(ms []ordjson.Member) (json.RawMessage, error) { return ordjson.Object(ms, "  ") }

// used lists, as "<doc>/<version>  <file>:<line>", every #pic in the workspace's manuscripts that
// draws the file at path.
func (r *run) used(path string) []string {
	assets, _ := r.s.Home.FindItem("assets")
	var out []string
	for _, d := range settings.ListDocs(r.s.Workspace) {
		for _, v := range settings.ListVersions(settings.DocDir(r.s.Workspace, d)) {
			res, err := settings.Resolve(r.s.Workspace, d, v, r.s.BuiltIn, r.s.User, nil, assets, r.c.HomeDir)
			if err != nil || res.Version == "" {
				continue
			}
			_, _, files := assemble.AssembleFiles(filepath.Join(res.VersionDir, assemble.Manuscript), func(p string) string { return p })
			for _, f := range files {
				text, err := assemble.ReadText(f)
				if err != nil {
					continue
				}
				for _, u := range assemble.PicUses(text) {
					if p, st := settings.FindImage(u.Src, res.Aliases); st == rules.ImageOK && samePath(p, path) {
						rel, _ := filepath.Rel(res.VersionDir, f)
						out = append(out, fmt.Sprintf("%s/%s  %s:%d", d, v, filepath.ToSlash(rel), u.Line))
					}
				}
			}
		}
	}
	return out
}

func samePath(a, b string) bool {
	if a == b {
		return true
	}
	x, err1 := filepath.EvalSymlinks(a)
	y, err2 := filepath.EvalSymlinks(b)
	return err1 == nil && err2 == nil && x == y
}

// metaPath is the assets.smith.json of a folder.
func metaPath(dir string) string { return filepath.Join(dir, assetmeta.File) }
