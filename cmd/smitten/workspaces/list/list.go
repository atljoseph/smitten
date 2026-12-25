// Package list is the workspaces list command: the workspaces the user config registers.
package list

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
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {default, workspaces: [{name, folder}]}; default is left out when the config sets none"},
}

type entry struct {
	Name   string `json:"name"`
	Folder string `json:"folder"`
}

// Run prints each registered workspace in name order with its folder, and marks the default.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("workspaces list", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("workspaces list: %v", err)
		return 2
	}
	if len(pos) > 0 {
		c.Errf("workspaces list: takes no arguments, got %q", pos)
		return 2
	}
	s, err := session.Open(c, session.Options{Config: fs.Lookup("config").Value.String()})
	if err != nil {
		return session.Fail(c, err)
	}
	if len(s.User.Workspaces) == 0 {
		c.Errf("workspaces list: no workspaces are registered in %s", s.UserPath)
		return 1
	}
	var list []entry
	for _, n := range s.RegisteredNames() {
		list = append(list, entry{n, filepath.ToSlash(settings.AbsFrom(c.HomeDir, c.WorkDir, s.User.Workspaces[n]))})
	}
	if fs.Lookup("json").Value.String() == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(struct {
			Default    string  `json:"default,omitempty"`
			Workspaces []entry `json:"workspaces"`
		}{s.User.Default, list}); err != nil {
			c.Errf("workspaces list: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	t := cli.Table{Head: []string{"WORKSPACE", "DEFAULT", "FOLDER"}}
	for _, e := range list {
		def := ""
		if e.Name == s.User.Default {
			def = "default"
		}
		t.Rows = append(t.Rows, []string{e.Name, def, e.Folder})
	}
	c.Table(t)
	return 0
}
