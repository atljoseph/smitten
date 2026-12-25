// Package templates is the syntax templates command: list the Typst starter documents smitten
// carries, and show one in full or write it to a file.
package templates

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/settings"
	"smitten/internal/typsttemplates"
)

// ListFlags is the flag table of syntax templates list.
var ListFlags = []cli.Flag{{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {name, kind, version, license, source, lines, theme}"}}

// ShowFlags is the flag table of syntax templates show.
var ShowFlags = []cli.Flag{{Name: "out", Type: "string", Default: "", Text: "write the template to this .typ file instead of the terminal; a file that exists is left alone and the command exits 1"}}

// RunList prints one line per template, or a JSON array.
func RunList(args []string, c cli.IO) int {
	const cmd = "syntax templates list"
	fs := cli.NewFlagSet(cmd, ListFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("%s: takes only --json", cmd)
		return 2
	}
	all := typsttemplates.List()
	if fs.Lookup("json").Value.String() == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(all); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	t := cli.Table{Head: []string{"NAME", "KIND", "LINES", "FROM"}}
	for _, i := range all {
		t.Rows = append(t.Rows, []string{i.Name, i.Kind, strconv.Itoa(i.Lines), i.Source})
	}
	c.Table(t)
	c.Outf("")
	c.Outf("Run smitten syntax templates show <name> for one in full.")
	return 0
}

// RunShow prints the template named, or writes it to --out.
func RunShow(args []string, c cli.IO) int {
	const cmd = "syntax templates show"
	fs := cli.NewFlagSet(cmd, ShowFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 1 {
		c.Errf("%s: name one template; use %s <name> [--out <file.typ>] (see syntax templates list)", cmd, cmd)
		return 2
	}
	text, ok := typsttemplates.Get(pos[0])
	if !ok {
		c.Errf("%s: unknown template %q; the templates are %s", cmd, pos[0], strings.Join(typsttemplates.Names(), ", "))
		return 2
	}
	out := fs.Lookup("out").Value.String()
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == "out" })
	if set && out == "" {
		c.Errf("%s: --out needs a file", cmd)
		return 2
	}
	if out == "" {
		c.Stdout.Write([]byte(text))
		return 0
	}
	path := settings.AbsFrom(c.HomeDir, c.WorkDir, out)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		c.Errf("%s: %s already exists; nothing was written", cmd, path)
		return 1
	}
	if err == nil {
		_, err = f.WriteString(text)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			os.Remove(path)
		}
	}
	if err != nil {
		c.Errf("%s: %v", cmd, fmt.Errorf("cannot write %s: %w", filepath.Base(path), err))
		return 2
	}
	c.Outf("%s", path)
	return 0
}
