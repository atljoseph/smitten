// Package syntax is the syntax commands that list, search and render what an author can write: what
// smitten adds, and snippets of plain Typst. syntax show is reference.RunShow, from the same table.
package syntax

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/reference"
	"smitten/internal/snippets"
)

var jsonFlag = cli.Flag{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {branch, type, name, summary}"}

// ListFlags is the flag table of syntax list.
var ListFlags = []cli.Flag{jsonFlag, {Name: "all", Type: "bool", Default: "false", Text: "every entry, under a heading for each branch and type; the same as syntax list all"}}

// FindFlags is the flag table of syntax find.
var FindFlags = []cli.Flag{jsonFlag}

type entry = reference.SyntaxEntry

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
	all := reference.SyntaxEntries()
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
		t := cli.Table{Head: []string{"BRANCH", "ENTRIES", "WHAT IT IS"}}
		for _, b := range []string{snippets.Smitten, snippets.Typst} {
			t.Rows = append(t.Rows, []string{b, strconv.Itoa(len(pick(all, b, ""))), branchSays[b]})
		}
		c.Table(t)
		c.Outf("")
		c.Outf("Run smitten syntax list smitten, list typst or list all to go on.")
	case branch == snippets.Typst && typ == "":
		tab := cli.Table{Head: []string{"TYPE", "ENTRIES", "NAMES"}}
		for _, t := range snippets.Types {
			es := pick(all, branch, t)
			var names []string
			for _, e := range es {
				names = append(names, e.Name)
			}
			tab.Rows = append(tab.Rows, []string{t, strconv.Itoa(len(es)), strings.Join(names, ", ")})
		}
		c.Table(tab)
		c.Outf("")
		c.Outf("Run smitten syntax list typst <type> for what each one does.")
	default:
		printRows(found, false, c)
		c.Outf("")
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
	for _, e := range reference.SyntaxEntries() {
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
	t := cli.Table{Head: []string{"NAME", "BRANCH", "WHAT IT IS"}, Cut: true}
	for _, e := range found {
		t.Rows = append(t.Rows, []string{e.Name, e.Branch, e.Summary})
	}
	c.Table(t)
	return 0
}

// printAll prints the entries of each branch under a heading of its own.
func printAll(es []entry, c cli.IO) {
	for i, b := range []string{snippets.Smitten, snippets.Typst} {
		in := pick(es, b, "")
		if len(in) == 0 {
			continue
		}
		if i > 0 {
			c.Outf("")
		}
		c.Outf("== %s: %s", b, branchSays[b])
		printRows(in, true, c)
	}
}

// printRows prints entries, with the type of each when types is set and they have one.
func printRows(es []entry, types bool, c cli.IO) {
	t := cli.Table{Head: []string{"NAME", "TYPE", "WHAT IT IS"}, Cut: true}
	for _, e := range es {
		typ := ""
		if types {
			typ = e.Type
		}
		t.Rows = append(t.Rows, []string{e.Name, typ, e.Summary})
	}
	c.Table(t)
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
