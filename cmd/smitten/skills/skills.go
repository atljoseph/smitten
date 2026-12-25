// Package skills is the skills group: list, show and man for the skills smitten carries.
package skills

import (
	"bytes"
	"encoding/json"
	"strings"

	"smitten/cmd/smitten/install"
	"smitten/internal/cli"
	"smitten/skills"
)

// ListFlags is the flag table of skills list.
var (
	ListFlags = []cli.Flag{{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {name, description}"}}
)

// Man is the text of skills man: what skills are, the agent file and the systems.
func Man(c cli.IO, config string) string {
	return "# Skills\n\nA skill is a set of instructions that tells Claude how to run smitten step by step for one job (export, iterate, review and so on). The CLI's `man` and `list` verbs explain and list smitten's own files; a skill is what an agent reads to decide which command to run next. They are carried inside the smitten binary, so a plain `go install` has them.\n" +
		"\n## Commands\n\n- `smitten skills list [--json]` lists each skill with its description.\n- `smitten skills show <name>...` prints the text of each skill named (`export` or `smitten-export`; spaces or commas between names), then the rules every skill shares.\n" +
		"\n## Installing\n\n- `smitten install agent <system> <folder>` writes the smitten block of the system's agent file in the folder (CLAUDE.md for `claude`): the few rules an agent must keep, between two marker lines. smitten owns only the text between the markers: it creates the file when it is missing, replaces just the block when there is one, and appends the block when there is none. Every line outside the markers stays exactly as it was.\n- The skills are never copied into a workspace: they live inside the binary, and `smitten skills show <name>` prints them on demand.\n" +
		"\n## Systems\n\nA system is a name for a tool and the file name of its agent file. Add your own with `systems` in user.smit.json: `{\"systems\": {\"mytool\": {\"agent\": \"MYTOOL.md\"}}}`; a custom system with a built-in's name replaces it. On this machine:\n\n```\n" + install.Table(c, config) + "```\n"
}

// RunList prints each skill's name and description.
func RunList(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("skills list", ListFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("skills list: takes only --json")
		return 2
	}
	all := skills.All()
	if fs.Lookup("json").Value.String() == "true" {
		type row struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		rows := []row{}
		for _, s := range all {
			rows = append(rows, row{s.Name, s.Description})
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rows); err != nil {
			c.Errf("skills list: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	t := cli.Table{Head: []string{"SKILL", "WHAT IT DOES"}, Cut: true}
	for _, s := range all {
		t.Rows = append(t.Rows, []string{s.Name, s.Description})
	}
	c.Table(t)
	c.Outf("")
	c.Outf("Run smitten skills show <name> for one in full.")
	return 0
}

// RunShow prints the text of each skill named, in the order given, then the shared rules once.
func RunShow(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("skills show", nil)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("skills show: %v", err)
		return 2
	}
	var want []string
	for _, a := range pos {
		for _, n := range strings.Split(a, ",") {
			if n != "" {
				want = append(want, n)
			}
		}
	}
	if len(want) == 0 {
		c.Errf("skills show: name a skill; use skills show <name>... (see skills list)")
		return 2
	}
	var found []skills.Skill
	var bad []string
	for _, n := range want {
		if s, ok := skills.Find(n); ok {
			found = append(found, s)
		} else {
			bad = append(bad, n)
		}
	}
	if len(bad) > 0 {
		var valid []string
		for _, s := range skills.All() {
			valid = append(valid, s.Name)
		}
		c.Errf("skills show: unknown skill %s; the skills are %s", strings.Join(bad, ", "), strings.Join(valid, ", "))
		return 2
	}
	var parts []string
	for _, s := range found {
		parts = append(parts, strings.TrimRight(s.Text, "\n"))
	}
	parts = append(parts, strings.TrimRight(skills.Rules, "\n"))
	c.Outf("%s", strings.Join(parts, "\n\n---\n\n"))
	return 0
}
