// Package config is the config command: it prints the settings the cascade gives, which file
// set each, the workspace folder and its docs and versions. --set-open-cmd saves one setting.
package config

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/journal"
	"smitten/internal/rules"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one JSON object, for skills"},
	{Name: "set-open-cmd", Type: "string", Default: "", Text: "save this command as the one that opens files, with {file} for the path; \"\" goes back to the default"},
}

// valueFrom is one value of the cascade: the level that set it and, nearest first, the levels that
// set it too and lost.
type valueFrom struct {
	Value any      `json:"value"`
	From  string   `json:"from"`
	Path  string   `json:"path,omitempty"`
	Over  []string `json:"over,omitempty"`
}

type layer struct {
	from string
	l    *settings.Layer
}

// levelFile is one settings file the cascade read, or looked for.
type levelFile struct {
	Level  string `json:"level"`
	File   string `json:"file"` // full path; empty for the built-in level, which is inside the program
	Exists bool   `json:"exists"`
}

// levelFiles names the file of each level, least local first.
func levelFiles(layers []layer, userPath, ws, doc, version string) []levelFile {
	file := map[string]string{"user": userPath}
	if ws != "" {
		file["workspace"] = filepath.Join(ws, "work.smit.json")
	}
	if doc != "" {
		file["doc"] = filepath.Join(settings.DocDir(ws, doc), "doc.smit.json")
		file["manuscript"] = filepath.Join(settings.DocDir(ws, doc), version, "manuscript.smit.json")
	}
	var out []levelFile
	for _, x := range layers {
		f := levelFile{Level: x.from, Exists: true}
		if p := file[x.from]; p != "" {
			_, err := os.Stat(p)
			f.File, f.Exists = filepath.ToSlash(p), err == nil
		}
		out = append(out, f)
	}
	return out
}

// Run prints the settings.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("config", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("config: %v", err)
		return 2
	}
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	if given["set-open-cmd"] {
		if len(pos) > 0 || given["json"] || given["workspace"] {
			c.Errf(`config: --set-open-cmd goes alone, with the whole command in quotes, such as config --set-open-cmd "code {file}"`)
			return 2
		}
		return setOpenCmd(fs.Lookup("set-open-cmd").Value.String(), fs.Lookup("config").Value.String(), c)
	}
	if len(pos) > 2 {
		c.Errf("config: too many arguments; use config [<doc> [<version>]] [--json]")
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config")})
	if err != nil {
		return session.Fail(c, err)
	}
	if len(pos) > 0 && s.Workspace == "" {
		return session.Fail(c, fmt.Errorf("no workspace found: use --workspace <name or folder>, run from inside a workspace, or set a default in the user's user.smit.json"))
	}
	layers := []layer{{"built-in", s.BuiltIn}, {"user", s.User}}
	out := map[string]any{}
	_, statErr := os.Stat(s.UserPath)
	out["userConfig"] = map[string]any{"path": filepath.ToSlash(s.UserPath), "exists": statErr == nil}
	out["docs"] = []any{}
	if s.Workspace == "" {
		out["workspace"] = nil
	} else {
		out["workspace"] = filepath.ToSlash(s.Workspace)
		wsLayer, fs2 := settings.Read(filepath.Join(s.Workspace, "work.smit.json"), settings.Workspace, "work.smit.json")
		if rules.HasErrors(fs2) {
			return session.Fail(c, fmt.Errorf("cannot read the workspace settings:\n%s", strings.TrimRight(rules.Lines(fs2), "\n")))
		}
		for _, f := range fs2 { // only warnings are left
			fmt.Fprintln(c.Stderr, f.Line())
		}
		layers = append(layers, layer{"workspace", wsLayer})
		d := settings.LoadDirs(s.Workspace)
		out["srcDir"] = filepath.ToSlash(settings.Join(s.Workspace, d.Src))
		out["outDir"] = filepath.ToSlash(settings.Join(s.Workspace, d.Out))
		if wsLayer.OutDir != nil { // outDir alone may be absolute or start with ~
			out["outDir"] = filepath.ToSlash(settings.AbsFrom(c.HomeDir, s.Workspace, *wsLayer.OutDir))
		}
		out["rolesDir"] = filepath.ToSlash(settings.Join(s.Workspace, d.Roles))
		out["themesDir"] = filepath.ToSlash(settings.Join(s.Workspace, d.Themes))
		out["feedback"] = filepath.ToSlash(settings.Join(s.Workspace, d.Feedback))
		var docs []any
		for _, d := range settings.ListDocs(s.Workspace) {
			dl, _ := settings.Read(filepath.Join(settings.DocDir(s.Workspace, d), "doc.smit.json"), settings.Doc, "doc.smit.json")
			vs := settings.ListVersions(settings.DocDir(s.Workspace, d))
			if vs == nil {
				vs = []string{}
			}
			docs = append(docs, map[string]any{"name": d, "current": dl.Current, "versions": vs})
		}
		if docs != nil {
			out["docs"] = docs
		}
	}
	if len(pos) > 0 {
		version := ""
		if len(pos) > 1 {
			version = pos[1]
		}
		assets, _ := s.Home.FindItem("assets")
		res, err := settings.Resolve(s.Workspace, pos[0], version, s.BuiltIn, s.User, nil, assets, c.HomeDir)
		if err != nil {
			return session.Fail(c, err)
		}
		if rules.HasErrors(res.Findings) {
			return session.Fail(c, fmt.Errorf("cannot read the settings:\n%s", strings.TrimRight(rules.Lines(res.Findings), "\n")))
		}
		out["doc"], out["version"] = res.Doc, res.Version
		layers = []layer{{"built-in", res.Layers.BuiltIn}, {"user", res.Layers.User}, {"workspace", res.Layers.Workspace},
			{"doc", res.Layers.Doc}, {"manuscript", res.Layers.Manuscript}}
		if len(pos) > 1 {
			out["nextRun"] = nextRun(c)
		}
	}
	doc, _ := out["doc"].(string)
	version, _ := out["version"].(string)
	out["levels"] = levelFiles(layers, s.UserPath, s.Workspace, doc, version)
	out["settings"] = trace(layers, s.Workspace, c.HomeDir)
	if str("json") == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			c.Errf("config: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	printText(c, out)
	return 0
}

// nextRun is the run name for the current UTC time to the second, or for SOURCE_DATE_EPOCH. It is
// journal.NextRun, the name a run reviews save names without --run would take if saved at this
// moment. The save computes its own name a moment later, so this is a preview and not a promise:
// the two agree unless a second passes between them.
func nextRun(c cli.IO) string { return journal.NextRun(c) }

// trace runs the cascade and records which level set each value and which levels it won over. It
// follows settings.Merge: an object is merged key by key, and a format is replaced whole.
func trace(layers []layer, ws, home string) map[string]any {
	out := map[string]any{}
	for _, x := range layers {
		l := x.l
		if l == nil {
			continue
		}
		set := func(group map[string]any, key string, v valueFrom) {
			v.From = x.from
			if old, ok := group[key].(valueFrom); ok {
				v.Over = append([]string{old.From}, old.Over...)
			}
			group[key] = v
		}
		// in is the object a group of keys is kept in, made when the first key is set.
		in := func(name string) map[string]any {
			m, ok := out[name].(map[string]any)
			if !ok {
				m = map[string]any{}
				out[name] = m
			}
			return m
		}
		if l.Theme != nil {
			set(out, "theme", valueFrom{Value: *l.Theme})
		}
		if l.Iterator != nil {
			set(out, "iterator", valueFrom{Value: *l.Iterator})
		}
		if l.ReviewerDispositionDefault != nil {
			set(out, "reviewerDispositionDefault", valueFrom{Value: *l.ReviewerDispositionDefault})
		}
		if l.OutDir != nil {
			v := valueFrom{Value: *l.OutDir}
			if ws != "" {
				v.Path = filepath.ToSlash(settings.AbsFrom(home, ws, *l.OutDir))
			}
			set(out, "outDir", v)
		}
		if l.Title != "" {
			set(out, "title", valueFrom{Value: l.Title})
		}
		if l.Date != nil {
			set(out, "date", valueFrom{Value: *l.Date})
		}
		if l.Authors != nil {
			set(out, "authors", valueFrom{Value: l.Authors})
		}
		if l.Reviewers != nil {
			set(out, "reviewers", valueFrom{Value: l.Reviewers})
		}
		for k, v := range l.Proofreaders {
			set(in("proofreaders"), k, valueFrom{Value: v})
		}
		for name, obj := range map[string]any{"page": l.Page, "colors": l.Colors, "text": l.Text, "qr": l.QR, "image": l.Image, "web": l.Web} {
			for k, v := range keysOf(obj) {
				if named, ok := v.(map[string]any); ok { // colors.named is merged name by name
					for n, c := range named {
						set(in(name), k+"."+n, valueFrom{Value: c})
					}
					continue
				}
				set(in(name), k, valueFrom{Value: v})
			}
		}
		for k, v := range l.Links {
			set(in("links"), k, valueFrom{Value: v})
		}
		for k, v := range l.Formats {
			set(in("formats"), k, valueFrom{Value: v})
		}
		if l.Open != "" {
			set(out, "open", valueFrom{Value: l.Open})
		}
		for k, v := range l.Preview {
			set(in("preview"), k, valueFrom{Value: v})
		}
		for _, a := range l.Assets {
			set(in("assets"), a.Alias, valueFrom{Value: a.Path, Path: filepath.ToSlash(settings.AbsFrom(home, l.Dir, a.Path))})
		}
	}
	return out
}

// keysOf returns the keys a settings object sets, as its file writes them: none for a nil object.
func keysOf(obj any) map[string]any {
	b, err := json.Marshal(obj)
	if err != nil {
		return nil
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	return m
}

func printText(c cli.IO, out map[string]any) {
	if w, ok := out["workspace"].(string); ok {
		c.Outf("workspace: %s", w)
	} else {
		c.Outf("workspace: none found")
	}
	if d, ok := out["doc"]; ok {
		c.Outf("settings of: %s/%s", d, out["version"])
	}
	if r, ok := out["nextRun"]; ok {
		c.Outf("next run: %s", r)
	}
	c.Outf("")
	c.Outf("Settings files. The lower one wins:")
	for _, f := range out["levels"].([]levelFile) {
		switch {
		case f.File == "":
			c.Outf("  %-10s  (inside the program)", f.Level)
		case !f.Exists:
			c.Outf("  %-10s  %s (no such file)", f.Level, f.File)
		default:
			c.Outf("  %-10s  %s", f.Level, f.File)
		}
	}
	c.Outf("")
	var lines []string
	var walk func(prefix string, v any)
	walk = func(prefix string, v any) {
		switch t := v.(type) {
		case valueFrom:
			b, _ := json.Marshal(t.Value)
			from := t.From
			if len(t.Over) > 0 {
				from += ", over " + strings.Join(t.Over, ", ")
			}
			lines = append(lines, fmt.Sprintf("%s: %s (from %s)", prefix, b, from))
		case map[string]any:
			for k, x := range t {
				walk(prefix+"."+k, x)
			}
		}
	}
	for k, v := range out["settings"].(map[string]any) {
		walk(k, v)
	}
	sort.Strings(lines)
	for _, l := range lines {
		c.Outf("%s", l)
	}
	if docs, ok := out["docs"].([]any); ok && out["doc"] == nil {
		c.Outf("")
		for _, d := range docs {
			m := d.(map[string]any)
			c.Outf("doc %s: current %s, versions %s", m["name"], m["current"], strings.Join(m["versions"].([]string), ", "))
		}
	}
}
