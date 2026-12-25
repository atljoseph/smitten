// Package syntax is the syntax commands that list, search and render what an author can write: what
// smitten adds, and snippets of plain Typst. syntax show is gendocs.RunShow, from the same table.
package syntax

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"smitten/cmd/smitten/gendocs"
	"smitten/internal/cli"
	"smitten/internal/snippets"
)

var jsonFlag = cli.Flag{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {branch, type, name, summary}"}

// ListFlags is the flag table of syntax list.
var ListFlags = []cli.Flag{jsonFlag, {Name: "all", Type: "bool", Default: "false", Text: "every entry, under a heading for each branch and type; the same as syntax list all"}}

// FindFlags is the flag table of syntax find.
var FindFlags = []cli.Flag{jsonFlag}

type entry = gendocs.SyntaxEntry

var branchSays = map[string]string{snippets.Smitten: "works only in smitten", snippets.Typst: "plain Typst, with or without smitten"}

func pick(all []entry, branch, typ string) []entry {
	var out []entry
	for _, e := range all {
		if (branch == "" || e.Branch == branch) && (typ == "" || e.Type == typ) {
			out = append(out, e)
		}
	}
	return out
}

// RunList prints the branches, the types of one, or entries.
func RunList(args []string, c cli.IO) int {
	const cmd = "syntax list"
	fs := cli.NewFlagSet(cmd, ListFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	every := fs.Lookup("all").Value.String() == "true"
	if len(pos) > 0 && pos[len(pos)-1] == "all" {
		every, pos = true, pos[:len(pos)-1]
	}
	branch, typ := "", ""
	if len(pos) > 0 {
		branch = pos[0]
	}
	if len(pos) > 1 {
		typ = pos[1]
	}
	all := gendocs.SyntaxEntries()
	found := pick(all, branch, typ)
	if len(pos) > 2 || len(found) == 0 || typ != "" && branch != snippets.Typst {
		c.Errf("%s: there is no %q; use %s [smitten | typst [%s] | all]", cmd, strings.Join(pos, " "), cmd, strings.Join(snippets.Types, "|"))
		return 2
	}
	switch {
	case fs.Lookup("json").Value.String() == "true":
		return printJSON(cmd, found, c)
	case every && typ == "":
		printAll(found, c)
	case branch == "":
		for _, b := range []string{snippets.Smitten, snippets.Typst} {
			c.Outf("%-7s  %2d  %s", b, len(pick(all, b, "")), branchSays[b])
		}
		c.Outf("Run smitten syntax list smitten, list typst or list all to go on.")
	case branch == snippets.Typst && typ == "":
		for _, t := range snippets.Types {
			es := pick(all, branch, t)
			var names []string
			for _, e := range es {
				names = append(names, e.Name)
			}
			c.Outf("%-7s  %2d  %s", t, len(es), strings.Join(names, ", "))
		}
		c.Outf("Run smitten syntax list typst <type> for what each one does.")
	default:
		printRows(found, "", c)
		c.Outf("Run smitten syntax show <name> for the code, or syntax try <name> to see it.")
	}
	return 0
}

// RunFind prints the entries that hold every word given.
func RunFind(args []string, c cli.IO) int {
	const cmd = "syntax find"
	fs := cli.NewFlagSet(cmd, FindFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	words := strings.Fields(strings.ToLower(strings.Join(pos, " ")))
	if len(words) == 0 {
		c.Errf("%s: give a word to look for; use %s <words>", cmd, cmd)
		return 2
	}
	found := []entry{}
	for _, e := range gendocs.SyntaxEntries() {
		text := strings.ToLower(strings.Join([]string{e.Branch, e.Type, e.Name, e.Summary, e.Words}, " "))
		hit := true
		for _, w := range words {
			hit = hit && strings.Contains(text, w)
		}
		if hit {
			found = append(found, e)
		}
	}
	if fs.Lookup("json").Value.String() == "true" {
		return printJSON(cmd, found, c)
	}
	if len(found) == 0 {
		c.Errf("%s: nothing has %q; smitten syntax list all shows every entry", cmd, strings.Join(words, " "))
		return 1
	}
	w := 0
	for _, e := range found {
		w = max(w, len(e.Name))
	}
	for _, e := range found {
		c.Outf("%-7s  %-*s  %s", e.Branch, w, e.Name, e.Summary)
	}
	return 0
}

// printAll prints entries under a heading for each branch and, in typst, each type.
func printAll(es []entry, c cli.IO) {
	branch, typ := "", ""
	var group []entry
	flush := func() {
		printRows(group, "  ", c)
		group = nil
	}
	for _, e := range es {
		if e.Branch != branch || e.Type != typ {
			flush()
			if e.Branch != branch {
				if branch != "" {
					c.Outf("")
				}
				c.Outf("%s: %s", e.Branch, branchSays[e.Branch])
			}
			if e.Type != "" {
				c.Outf("\n %s", e.Type)
			}
			branch, typ = e.Branch, e.Type
		}
		group = append(group, e)
	}
	flush()
}

func printRows(es []entry, indent string, c cli.IO) {
	w := 0
	for _, e := range es {
		w = max(w, len(e.Name))
	}
	for _, e := range es {
		c.Outf("%s%-*s  %s", indent, w, e.Name, e.Summary)
	}
}

func printJSON(cmd string, es []entry, c cli.IO) int {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(es); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	fmt.Fprint(c.Stdout, b.String())
	return 0
}
