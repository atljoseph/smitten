package install

import (
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/manual"
	"smitten/internal/tools"
)

// DepsFlags is the flag table of install deps.
var DepsFlags = []cli.Flag{
	{Name: "json", Type: "bool", Default: "false", Text: "print one JSON object instead of text"},
}

const (
	pairsIntro  = "Pandoc writes Typst, so the two must suit each other. Neither project publishes a table: these come from Pandoc's changelog and release dates (read 2026-12-06). Only Pandoc 3.14 with Typst 0.15.1 was run here; smitten accepts Pandoc 3.14 and Typst 0.15.1 or newer."
	depsFooter  = "Copied from the official pages on 2026-12-17. They may be newer: check the official page or search."
	depsIndent  = "             "
	googleQuery = "https://www.google.com/search?q="
)

// dep is one program as install deps reports it.
type dep struct {
	Name   string   `json:"name"`
	Found  bool     `json:"found"`
	Path   string   `json:"path"`
	Have   string   `json:"version"`
	Lowest string   `json:"lowest"`
	Status string   `json:"status"` // ok, too old, version not readable or missing
	Links  []string `json:"searchLinks"`
	tools.Spec
}

// RunDeps is install deps: for Pandoc and Typst the version found, what smitten needs, where
// to get it and the version pairs, and the run closes with the first-run guide — setup lives
// with the installer, not with start-here. It reports and always exits 0; bad arguments exit 2.
func RunDeps(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("install deps", DepsFlags)
	pos, err := cli.Parse(fs, args)
	if err == nil && len(pos) > 0 {
		err = fmt.Errorf("it takes no arguments, got %q", pos)
	}
	if err != nil {
		c.Errf("install deps: %v\nusage: smitten install deps [--json]", err)
		return 2
	}
	specs, err := tools.Specs()
	if err != nil {
		c.Errf("install deps: %v", err)
		return 2
	}
	pairs, err := tools.Pairs()
	if err != nil {
		c.Errf("install deps: %v", err)
		return 2
	}
	h := tools.Home{Env: c.Env, Executable: c.Executable, Temp: c.TempDir}
	var deps []dep
	for _, name := range []string{"pandoc", "typst"} {
		i := tools.Inspect(h, name)
		d := dep{Name: name, Found: i.Path != "", Have: i.Version, Lowest: i.Lowest, Spec: specs[name]}
		if d.Found {
			d.Path = i.Path
			if abs, err := filepath.Abs(i.Path); err == nil {
				d.Path = abs
			}
		}
		switch {
		case !d.Found:
			d.Status = "missing"
		case i.Old() && i.Version == "":
			d.Status = "version not readable"
		case i.Old():
			d.Status = "too old"
		default:
			d.Status = "ok"
		}
		for _, t := range d.Search {
			d.Links = append(d.Links, googleQuery+url.QueryEscape(t))
		}
		deps = append(deps, d)
	}
	if fs.Lookup("json").Value.String() == "true" {
		b, err := json.MarshalIndent(map[string]any{"tools": deps, "pairs": pairs}, "", "  ")
		if err != nil {
			c.Errf("install deps: %v", err)
			return 2
		}
		c.Outf("%s", b)
		return 0
	}
	for _, d := range deps {
		c.Outf("%s", depText(d))
	}
	c.Outf("version pairs, newest first\n\n%s\n", pairsIntro)
	for _, p := range pairs {
		c.Outf("Pandoc %s with Typst %s\n  %s\n", p.Pandoc, p.Typst, p.Basis)
	}
	c.Outf("%s", depsFooter)
	// The first-run guide follows the tool report: a new person checking their programs
	// meets the steps to get going in the same run. --json carries no guide.
	c.Outf("\n%s", manual.FirstRun())
	return 0
}

func depText(d dep) string {
	var b strings.Builder
	line := func(label, text string) { fmt.Fprintf(&b, "  %-10s %s\n", label+":", text) }
	more := func(label string, items []string) {
		for i, s := range items {
			if i == 0 {
				line(label, s)
			} else {
				b.WriteString(depsIndent + s + "\n")
			}
		}
	}
	fmt.Fprintf(&b, "%s\n", d.Name)
	switch {
	case !d.Found:
		line("found", "not found")
	case d.Have == "":
		line("found", "version not readable "+d.Path)
	default:
		line("found", d.Have+" "+d.Path)
	}
	status := d.Status
	if status == "ok" {
		status = "OK"
	}
	line("needs", d.Lowest+" or newer: "+status)
	line("official", d.Official)
	line("releases", d.Releases)
	var terms []string
	for i, t := range d.Search {
		terms = append(terms, t+", also as "+d.Links[i])
	}
	more("search", terms)
	more("mac", d.Mac)
	more("windows", d.Windows)
	line("linux", d.Linux)
	more("any", d.Any)
	for _, n := range d.Notes {
		line("note", n)
	}
	return b.String()
}
