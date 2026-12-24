// Package list is the docs list command: the doc versions with the formats each exports, for finding a doc cheaply.
package list

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"docsmith/internal/cli"
	"docsmith/internal/session"
	"docsmith/internal/settings"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json"},
	{Name: "all-workspaces", Type: "bool", Default: "false", Text: "list every workspace the user's user.smith.json registers, in name order, with --- between them; with --json each entry gains a workspace field; cannot be used with --workspace"},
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
	// Exports is the absolute folder export writes the version to; omitted when it is missing.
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
		rows, docTitle, docDirs := collect(s, s.Workspace, words)
		if asJSON {
			return printJSON(c, rows)
		}
		printText(c, rows, docTitle, docDirs, s.WorkspaceName(), filepath.Join(s.Workspace, "work.smith.json"))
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
		if _, err := os.Stat(filepath.Join(ws, "work.smith.json")); err != nil {
			c.Errf("docs list: workspace %q at %s holds no work.smith.json", n, ws)
			code = 1
			continue
		}
		rows, docTitle, docDirs := collect(s, ws, words)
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
		printText(c, rows, docTitle, docDirs, n, filepath.Join(ws, "work.smith.json"))
	}
	if asJSON {
		if rc := printJSON(c, entries); rc != 0 {
			return rc
		}
	}
	return code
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
func collect(s *session.Session, ws string, words []string) ([]row, map[string]string, map[string]string) {
	c := s.C
	assets, _ := s.Home.FindItem("assets")
	rows := []row{}
	docTitle := map[string]string{} // the current version's title, per doc
	docDirs := map[string]string{}
	for _, d := range settings.ListDocs(ws) {
		dir := settings.DocDir(ws, d)
		docDirs[d] = dir
		dl, _ := settings.Read(filepath.Join(dir, "doc.smith.json"), settings.Doc, "doc.smith.json")
		for _, v := range settings.ListVersions(dir) {
			ml, _ := settings.Read(filepath.Join(dir, v, "manuscript.smith.json"), settings.Manuscript, "manuscript.smith.json")
			r := row{Doc: d, Version: v, Current: dl.Current == v, Title: ml.Title, Formats: []string{}}
			if r.Current {
				docTitle[d] = ml.Title
			}
			// The rule export applies with no --format: the cascade's formats, in export order.
			if ml.Date != nil {
				r.Date = *ml.Date
			}
			if res, err := settings.Resolve(ws, d, v, s.BuiltIn, s.User, nil, assets, c.HomeDir); err == nil && res.Version != "" {
				r.Formats = append(r.Formats, res.Settings.FormatNames()...)
				// The folder export writes to with no --out: <outDir>/<doc>/<version>.
				out := filepath.Join(settings.AbsFrom(c.HomeDir, ws, res.Settings.OutDir), d, v)
				if st, err := os.Stat(out); err == nil && st.IsDir() {
					r.Exports = out
				}
			}
			if matches(r, words) {
				rows = append(rows, r)
			}
		}
	}
	return rows, docTitle, docDirs
}

// printText prints the heading, then each doc as a tree: its title, its folder, its versions and,
// under each version, its own title when it differs and its export folder.
func printText(c cli.IO, rows []row, docTitle, docDirs map[string]string, name, config string) {
	if len(rows) == 0 {
		return
	}
	lw, dw := 0, len("2006-01-02") // columns line up across docs; a date is at least YYYY-MM-DD wide
	for _, r := range rows {
		l := len(r.Version)
		if r.Current {
			l++
		}
		lw = max(lw, l)
		if r.Date != "" {
			dw = max(dw, len(r.Date))
		}
	}
	c.Outf("Workspace: %s", name)
	c.Outf("Config:    %s", config)
	for i := 0; i < len(rows); {
		j := i
		for j < len(rows) && rows[j].Doc == rows[i].Doc {
			j++
		}
		group := rows[i:j]
		i = j
		doc := group[0].Doc
		title := docTitle[doc]
		if title == "" {
			title = doc
		}
		c.Outf("")
		c.Outf("%s", title)
		c.Outf("└── %s", docDirs[doc])
		label := func(r row) string {
			if r.Current {
				return "*" + r.Version
			}
			return r.Version
		}
		date := func(r row) string {
			if r.Date == "" {
				return "(no date)"
			}
			return r.Date
		}
		for k, r := range group {
			branch, cont := "├── ", "│   "
			if k == len(group)-1 {
				branch, cont = "└── ", "    "
			}
			c.Outf("    %s%-*s  %-*s   %s", branch, lw, label(r), dw, date(r), formatText(r.Formats))
			exp := r.Exports
			if exp == "" {
				exp = "(not exported)"
			}
			if r.Title != docTitle[doc] {
				c.Outf("    %s├── title: %s", cont, r.Title)
			}
			c.Outf("    %s└── %s", cont, exp)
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
