// Package list is the docs list command: the doc versions with the formats each exports, for finding a doc cheaply.
package list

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

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "all-workspaces", Type: "bool", Default: "false", Text: "list every workspace the user's user.smit.json registers, in name order, with --- between them; with --json each entry gains a workspace field; cannot be used with --workspace"},
	{Name: "paths", Type: "bool", Default: "false", Text: "print each version's doc folder and export folder instead of its date, formats and title"},
	{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {doc, version, current, title, formats, date, exports}; date and exports are left out when absent"},
}

type row struct {
	Doc     string `json:"doc"`
	Version string `json:"version"`
	Current bool   `json:"current"`
	Title   string `json:"title"`
	// Formats is what export makes for the version with no --format flag.
	Formats []string `json:"formats"`
	// Date is the manuscript's date as written; omitted when the version has none.
	Date string `json:"date,omitempty"`
	// Exports is the absolute folder export writes the version to; omitted when it holds no file of the version.
	Exports string `json:"exports,omitempty"`
}

// Run prints the versions whose doc name or title holds every word.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("docs list", Flags)
	words, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("docs list: %v", err)
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	all := str("all-workspaces") == "true"
	if all && str("workspace") != "" {
		c.Errf("docs list: --all-workspaces and --workspace cannot be used together")
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: !all})
	if err != nil {
		return session.Fail(c, err)
	}
	asJSON := str("json") == "true"
	if !all {
		rows, docDirs := collect(s, s.Workspace, words)
		if asJSON {
			return printJSON(c, rows)
		}
		if len(rows) == 0 {
			none(c, words, "this workspace")
			return 0
		}
		printText(c, rows, docDirs, s.WorkspaceName(), s.Workspace, str("paths") == "true")
		return 0
	}
	if len(s.User.Workspaces) == 0 {
		c.Errf("docs list: no workspaces are registered in %s", s.UserPath)
		return 1
	}
	names := s.RegisteredNames()
	code := 0
	entries := []any{}
	first := true
	for _, n := range names {
		ws := settings.AbsFrom(c.HomeDir, c.WorkDir, s.User.Workspaces[n])
		if _, err := os.Stat(filepath.Join(ws, "work.smit.json")); err != nil {
			c.Errf("docs list: workspace %q at %s holds no work.smit.json", n, ws)
			code = 1
			continue
		}
		rows, docDirs := collect(s, ws, words)
		if len(rows) == 0 {
			continue
		}
		if asJSON {
			for _, r := range rows {
				entries = append(entries, struct {
					Workspace string `json:"workspace"`
					row
				}{n, r})
			}
			continue
		}
		if !first {
			c.Outf("")
			c.Outf("---")
			c.Outf("")
		}
		first = false
		printText(c, rows, docDirs, n, ws, str("paths") == "true")
	}
	if first && !asJSON && code == 0 {
		none(c, words, "these workspaces")
	}
	if asJSON {
		if rc := printJSON(c, entries); rc != 0 {
			return rc
		}
	}
	return code
}

// none says that nothing was found, on stderr: stdout holds only docs.
func none(c cli.IO, words []string, where string) {
	if len(words) == 0 {
		c.Errf("no docs in %s yet; smitten docs new makes one", where)
		return
	}
	c.Errf("no doc in %s has %q in its name or title; smitten search looks in the text", where, strings.Join(words, " "))
}

// printJSON prints v as one compact line.
func printJSON(c cli.IO, v any) int {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		c.Errf("docs list: %v", err)
		return 2
	}
	c.Stdout.Write(b.Bytes())
	return 0
}

// collect reads the docs of the workspace folder ws and keeps the versions that match every word.
func collect(s *session.Session, ws string, words []string) ([]row, map[string]string) {
	c := s.C
	assets, _ := s.Home.FindItem("assets")
	rows := []row{}
	docDirs := map[string]string{}
	for _, d := range settings.ListDocs(ws) {
		dir := settings.DocDir(ws, d)
		docDirs[d] = dir
		dl, _ := settings.Read(filepath.Join(dir, "doc.smit.json"), settings.Doc, "doc.smit.json")
		for _, v := range settings.ListVersions(dir) {
			ml, _ := settings.Read(filepath.Join(dir, v, "manuscript.smit.json"), settings.Manuscript, "manuscript.smit.json")
			r := row{Doc: d, Version: v, Current: dl.Current == v, Title: ml.Title, Formats: []string{}}
			// The rule export applies with no --format: the cascade's formats, in export order.
			if ml.Date != nil {
				r.Date = *ml.Date
			}
			if res, err := settings.Resolve(ws, d, v, s.BuiltIn, s.User, nil, assets, c.HomeDir); err == nil && res.Version != "" {
				r.Formats = append(r.Formats, res.Settings.FormatNames()...)
				// The folder export writes to with no --out, when it holds a file of this version.
				if out := settings.ExportDir(settings.AbsFrom(c.HomeDir, ws, res.Settings.OutDir), d); settings.HasExports(out, d, v) {
					r.Exports = out
				}
			}
			if matches(r, words) {
				rows = append(rows, r)
			}
		}
	}
	return rows, docDirs
}

// printText prints the workspace and its folder, then a table with a line for each version. paths adds
// the doc's folder and the folder of its exports.
func printText(c cli.IO, rows []row, docDirs map[string]string, name, ws string, paths bool) {
	c.Outf("%s   %s", name, ws)
	c.Outf("")
	several := map[string]int{}
	for _, r := range rows {
		several[r.Doc]++
	}
	t := cli.Table{Head: []string{"DOC", "VERSION", "DATE", "MAKES", "TITLE"}, Cut: true}
	if paths {
		t = cli.Table{Head: []string{"DOC", "VERSION", "FOLDER", "EXPORTS"}}
	}
	for _, r := range rows {
		version, date, exports := r.Version, r.Date, r.Exports
		if r.Current && several[r.Doc] > 1 {
			version += " *"
		}
		if date == "" {
			date = "-"
		}
		if exports == "" {
			exports = "(not exported)"
		}
		if paths {
			t.Rows = append(t.Rows, []string{r.Doc, version, docDirs[r.Doc], exports})
			continue
		}
		t.Rows = append(t.Rows, []string{r.Doc, version, date, formatText(r.Formats), r.Title})
	}
	c.Table(t)
	for _, n := range several {
		if n > 1 {
			c.Outf("")
			c.Outf("* is the current version.")
			break
		}
	}
}

func formatText(f []string) string {
	if len(f) == 0 {
		return "-"
	}
	return strings.Join(f, ", ")
}

// matches reports whether every word is in the doc name or the title, ignoring case.
func matches(r row, words []string) bool {
	hay := strings.ToLower(r.Doc + "\n" + r.Title)
	for _, w := range words {
		if !strings.Contains(hay, strings.ToLower(w)) {
			return false
		}
	}
	return true
}
