// Package show is the workspaces show command: the docs of a workspace and their versions, as a tree.
package show

import (
	"bytes"
	"encoding/json"
	"path/filepath"

	"smitten/internal/cli"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "current", Type: "bool", Default: "false", Text: "print only each doc's current version"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {workspace, docs: [{doc, current, versions}]}; current is the doc's current version or empty, versions are in version order (only the current one with --current)"},
}

// Run prints the workspace named as a tree: each doc, and under it each version, the current one marked.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("workspaces show", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("workspaces show: %v", err)
		return 2
	}
	if len(pos) != 1 {
		c.Errf("workspaces show: name one workspace (a registered name or a folder); see workspaces list")
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: pos[0], Config: fs.Lookup("config").Value.String(), NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	onlyCurrent := fs.Lookup("current").Value.String() == "true"
	type docRow struct {
		Doc      string   `json:"doc"`
		Current  string   `json:"current"`
		Versions []string `json:"versions"`
	}
	docs := []docRow{}
	for _, d := range settings.ListDocs(s.Workspace) {
		dir := settings.DocDir(s.Workspace, d)
		dl, _ := settings.Read(filepath.Join(dir, "doc.smit.json"), settings.Doc, "doc.smit.json")
		versions := settings.ListVersions(dir)
		shown := []string{}
		for _, v := range versions {
			if !onlyCurrent || v == dl.Current {
				shown = append(shown, v)
			}
		}
		docs = append(docs, docRow{d, dl.Current, shown})
	}
	if fs.Lookup("json").Value.String() == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(struct {
			Workspace string   `json:"workspace"`
			Docs      []docRow `json:"docs"`
		}{s.WorkspaceName(), docs}); err != nil {
			c.Errf("workspaces show: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	c.Outf("%s", s.WorkspaceName())
	for i, d := range docs {
		branch, pad := "├── ", "│   "
		if i == len(docs)-1 {
			branch, pad = "└── ", "    "
		}
		c.Outf("%s%s", branch, d.Doc)
		for j, v := range d.Versions {
			line := v
			if v == d.Current {
				line += "  current"
			}
			twig := "├── "
			if j == len(d.Versions)-1 {
				twig = "└── "
			}
			c.Outf("%s%s%s", pad, twig, line)
		}
	}
	return 0
}
