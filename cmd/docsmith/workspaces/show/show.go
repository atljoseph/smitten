// Package show is the workspaces show command: the docs of a workspace and their versions, as a tree.
package show

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"docsmith/internal/cli"
	"docsmith/internal/session"
	"docsmith/internal/settings"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json"},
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
		dl, _ := settings.Read(filepath.Join(dir, "doc.smith.json"), settings.Doc, "doc.smith.json")
		versions := settings.ListVersions(dir)
		sort.SliceStable(versions, func(a, b int) bool { return versionLess(versions[a], versions[b]) })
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

// versionLess orders version folders by number: v1, v1.1, v2, v10. A name that is not v and numbers
// sorts after those that are, by text.
func versionLess(a, b string) bool {
	pa, oka := parts(a)
	pb, okb := parts(b)
	if oka != okb {
		return oka
	}
	if !oka {
		return a < b
	}
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	if len(pa) != len(pb) {
		return len(pa) < len(pb)
	}
	return a < b
}

// parts reads "v1.2" as [1 2]; ok is false for any other name.
func parts(v string) ([]int, bool) {
	rest := strings.TrimPrefix(v, "v")
	if rest == v || rest == "" {
		return nil, false
	}
	var out []int
	for _, p := range strings.Split(rest, ".") {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}
