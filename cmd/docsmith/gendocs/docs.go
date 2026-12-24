// Package gendocs is the gendocs command. It builds the Reference pages from what the code
// registers: the command table in main.go, the vet rules, the themes folder and the
// embedded starters. Output is sorted and carries no date, so --check is stable.
package gendocs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"docsmith/internal/cli"
	"docsmith/internal/fsutil"
	"docsmith/internal/manual"
	"docsmith/internal/rules"
	"docsmith/internal/settings"
	"docsmith/internal/tools"
	"docsmith/starters"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "out", Type: "string", Default: "", Text: "folder to write the docs into; docs/ in the current folder if omitted"},
	{Name: "check", Type: "bool", Default: "false", Text: "write nothing; list each file that differs or is missing and exit 1 if there is any"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json (accepted, not used)"},
	{Name: "json", Type: "bool", Default: "false", Text: "with --check, print one compact JSON object {ok, differ, missing} (lists of file names) instead of one line per file"},
}

// Entry is one command of the registry, as main.go holds it.
type Entry struct {
	Heading string
	Name    string
	Summary string
	Detail  string // what the command says beyond its one-line summary; may be empty
	Usage   string
	// JSONShape is the shape of the command's --json output, as "{key, key}" or "array of {key, key}"; empty when it has none.
	JSONShape string
	Flags     []cli.Flag
}

// Commands returns the registry. main.go sets it, since the table lives in package main.
var Commands func() []Entry

// RootFlags returns the flags of the bare docsmith command. main.go sets it, with Commands.
var RootFlags func() []cli.Flag

// Run writes the generated docs, or checks them.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("gendocs", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("gendocs: %v", err)
		return 2
	}
	if len(pos) > 0 {
		c.Errf("gendocs: too many arguments; use gendocs [--out <folder>] [--check]")
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	if str("json") == "true" && str("check") != "true" {
		c.Errf("gendocs: --json goes with --check; without it gendocs prints one line per file it wrote")
		return 2
	}
	out := str("out")
	if out == "" {
		out = "docs"
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(c.WorkDir, out)
	}
	pages, err := Pages(c)
	if err != nil {
		c.Errf("gendocs: %v", err)
		return 2
	}
	names := make([]string, 0, len(pages))
	for n := range pages {
		names = append(names, n)
	}
	sort.Strings(names)
	if str("check") == "true" {
		differ, missing := []string{}, []string{}
		for _, n := range names {
			have, err := os.ReadFile(filepath.Join(out, n))
			if err != nil {
				if !os.IsNotExist(err) {
					c.Errf("gendocs: cannot read %s: %v", filepath.Join(out, n), err)
					return 2
				}
				missing = append(missing, n)
			} else if string(have) != pages[n] {
				differ = append(differ, n)
			}
		}
		bad := len(differ) + len(missing)
		if str("json") == "true" {
			var b bytes.Buffer
			enc := json.NewEncoder(&b)
			enc.SetEscapeHTML(false)
			if err := enc.Encode(struct {
				OK      bool     `json:"ok"`
				Differ  []string `json:"differ"`
				Missing []string `json:"missing"`
			}{bad == 0, differ, missing}); err != nil {
				c.Errf("gendocs: %v", err)
				return 2
			}
			c.Stdout.Write(b.Bytes())
		} else {
			for _, n := range names {
				if slices.Contains(missing, n) {
					c.Outf("missing %s", n)
				} else if slices.Contains(differ, n) {
					c.Outf("differs %s", n)
				}
			}
		}
		if bad > 0 {
			return 1
		}
		return 0
	}
	for _, n := range names {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(out, n)), 0o755); err != nil {
			c.Errf("gendocs: cannot write %s: %v", out, err)
			return 2
		}
		if err := fsutil.WriteAtomic(filepath.Join(out, n), []byte(pages[n])); err != nil {
			c.Errf("gendocs: cannot write %s: %v", filepath.Join(out, n), err)
			return 2
		}
		c.Outf("wrote %s", filepath.Join(out, n))
	}
	return 0
}

// Pages generates the pages with the themes folder the lookup order finds.
func Pages(c cli.IO) (map[string]string, error) {
	home := tools.Home{Env: c.Env, Executable: c.Executable}
	themes, looked := home.FindItem("themes")
	if themes == "" {
		return nil, fmt.Errorf("the themes folder was not found. Looked in: %s. Set DOCSMITH_HOME to a folder that holds themes/, fonts/ and assets/, or use a dev build", strings.Join(looked, "; "))
	}
	return Generate(themes)
}

// Generate returns the twelve fixed pages by file name. themesDir is the themes folder found
// by the lookup order.
func Generate(themesDir string) (map[string]string, error) {
	th, err := themesPage(themesDir)
	if err != nil {
		return nil, err
	}
	st, err := startersPage()
	if err != nil {
		return nil, err
	}
	cm, err := commandsPage()
	if err != nil {
		return nil, err
	}
	pages := map[string]string{
		"commands.md":    cm,
		"rules.md":       rulesPage(),
		"themes.md":      th,
		"starters.md":    st,
		"settings.md":    settingsPage(),
		"authoring.md":   authoringPage(),
		"folders.md":     layoutPage(),
		"roles.md":       rolesPage(),
		"templates.md":   templatesPage(),
		"skills.md":      skillsPage(),
		"llm-payload.md": llmPayloadPage(),
	}
	for n, p := range pages {
		pages[n] = manual.Stamp(p)
	}
	// The budget page counts the docs pages beside it: llm-budget.md holds the table, so
	// its own bytes cannot sit inside the number it prints.
	docs := 0
	for _, p := range pages {
		docs += len(p)
	}
	pages["llm-budget.md"] = manual.Stamp(llmBudgetPage(docs, len(pages)))
	return pages, nil
}

func commandsPage() (string, error) {
	var es []Entry
	if Commands != nil {
		es = Commands()
	}
	var b strings.Builder
	b.WriteString("# Commands\n\nGenerated by `docsmith gendocs` from the command table. Do not edit.\n\n```\n" + manual.CommandTree() + "```\n")
	if RootFlags != nil {
		if fl := RootFlags(); len(fl) > 0 {
			b.WriteString("\n## Flags of docsmith itself\n\nGiven to the bare `docsmith`, with no command.\n\n| Flag | Type | Default | Text |\n| --- | --- | --- | --- |\n")
			for _, f := range fl {
				def := f.Default
				if def == "" {
					def = "none"
				}
				fmt.Fprintf(&b, "| `--%s` | %s | %s | %s |\n", f.Name, f.Type, def, f.Text)
			}
		}
	}
	last := ""
	for _, e := range es {
		if e.Heading != last {
			fmt.Fprintf(&b, "\n## %s\n", e.Heading)
			last = e.Heading
		}
		fmt.Fprintf(&b, "\n### %s\n\n%s\n", e.Name, e.Summary)
		if e.Detail != "" {
			fmt.Fprintf(&b, "\n%s\n", e.Detail)
		}
		if e.JSONShape != "" {
			fmt.Fprintf(&b, "\nJSON: %s\n", e.JSONShape)
		}
		fmt.Fprintf(&b, "\n```\n%s\n```\n", e.Usage)
		if len(e.Flags) > 0 {
			b.WriteString("\n| Flag | Type | Default | Text |\n| --- | --- | --- | --- |\n")
			for _, f := range e.Flags {
				def := f.Default
				if def == "" {
					def = "none"
				}
				fmt.Fprintf(&b, "| `--%s` | %s | %s | %s |\n", f.Name, f.Type, def, f.Text)
			}
		}
	}
	specs, err := tools.Specs()
	if err != nil {
		return "", err
	}
	var progs []string
	for n := range specs {
		progs = append(progs, n)
	}
	sort.Strings(progs)
	b.WriteString("\n### programs\n\nThe lowest version of each program docsmith accepts, from `tools.json`.\n\n| Program | Lowest version | Install |\n| --- | --- | --- |\n")
	for _, n := range progs {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", n, specs[n].Version, specs[n].Install)
	}
	return b.String(), nil
}

func rulesPage() string {
	return page("# Rules\n\nGenerated by `docsmith gendocs` from the registered vet rules. Do not edit.\n", rulesItems())
}

func rulesItems() []Item {
	var out []Item
	for _, r := range rules.All() {
		out = append(out, Item{r.Name, fmt.Sprint(r.Severity) + "  " + firstSentence(r.Summary), fmt.Sprintf("## %s\n\nSeverity: %s\n\n%s\n", r.Name, r.Severity, r.Summary)})
	}
	return out
}

func themesPage(dir string) (string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("cannot read the themes folder %s: %v", dir, err)
	}
	var b strings.Builder
	b.WriteString(manual.Themes())
	b.WriteString("\n## Built-in themes\n\nGenerated by `docsmith gendocs` from the themes folder and the same text `docsmith themes man` prints. Do not edit.\n")
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		fmt.Fprintf(&b, "\n## %s\n\nMakes: %s.\n\nFiles:\n\n", e.Name(), manual.FormatList(settings.ThemeFormats(filepath.Join(dir, e.Name()))))
		files, err := os.ReadDir(filepath.Join(dir, e.Name()))
		if err != nil {
			return "", err
		}
		var names []string
		for _, f := range files {
			if !f.IsDir() && !strings.HasPrefix(f.Name(), ".") {
				names = append(names, f.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			fmt.Fprintf(&b, "- `%s`\n", n)
		}
	}
	return b.String(), nil
}

func startersPage() (string, error) {
	var b strings.Builder
	b.WriteString("# Starters\n\nGenerated by `docsmith gendocs` from the embedded starters. Do not edit.\n")
	b.WriteString("\nWhat each role field does is in [roles.md](roles.md). The built-in roles are used without a copy, and each is a donor for `roles new --from`.\n")
	for _, n := range starters.Names(starters.Roles) {
		raw, ok := starters.Get(starters.Roles, n)
		if !ok {
			return "", fmt.Errorf("starter %s: cannot read the embedded file", n)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			return "", fmt.Errorf("starter %s: %v", n, err)
		}
		var keys []string
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(&b, "\n## %s\n\nA role starter. Fields:\n\n", n)
		for _, k := range keys {
			fmt.Fprintf(&b, "- `%s`\n", k)
		}
	}
	return b.String(), nil
}
