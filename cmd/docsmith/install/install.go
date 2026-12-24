// Package install is the install group: the agent block and the deps report.
package install

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"docsmith/internal/cli"
	"docsmith/internal/fsutil"
	"docsmith/internal/manual"
	"docsmith/internal/settings"
)

// Flags is the flag table of both verbs.
var Flags = []cli.Flag{
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json, where systems adds systems"},
	{Name: "yes", Type: "bool", Default: "false", Text: "overwrite without asking"},
}

// System is a name for an agent tool and its agent file: Agent the file name in the install folder.
type System struct {
	Name     string
	Agent    string
	Replaces bool // a custom system that has a built-in's name
}

// Systems returns the built-in systems and the custom ones from the user's user.smith.json
// (systems), with the config path. A missing or unreadable config has no custom systems.
func Systems(c cli.IO, config string) (builtIn, custom []System, cfgPath string) {
	builtIn = []System{{Name: "claude", Agent: "CLAUDE.md"}}
	cfgPath, err := settings.UserConfigPath(config, c.HomeDir, c.WorkDir, c.ConfigDir)
	if err != nil {
		return builtIn, nil, ""
	}
	l, _ := settings.LoadUser(cfgPath)
	var names []string
	for n := range l.Systems {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		d := l.Systems[n]
		sys := System{Name: n, Agent: d.Agent}
		for _, b := range builtIn {
			if b.Name == n {
				sys.Replaces = true
			}
		}
		custom = append(custom, sys)
	}
	return builtIn, custom, cfgPath
}

// Table is the "Pick one" list of systems: the built-in ones, then the custom ones from the
// user's user.smith.json, one line each. One source for install's usage and skills man.
func Table(c cli.IO, config string) string {
	builtIn, custom, _ := Systems(c, config)
	type row struct{ name, text string }
	var rows []row
	for _, s := range builtIn {
		rows = append(rows, row{s.Name, "Claude Code. " + where(s)})
	}
	for _, s := range custom {
		name := s.Name
		if s.Replaces {
			name += " (replaces the built-in)"
		}
		rows = append(rows, row{name, "Your own system. " + where(s)})
	}
	w := 0
	for _, r := range rows {
		w = max(w, len(r.name))
	}
	var b strings.Builder
	b.WriteString("<system> is the AI tool that will read docsmith's rules. Pick one:\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "  %-*s   %s\n", w, r.name, r.text)
	}
	return b.String()
}

func where(s System) string {
	return fmt.Sprintf("Its rules file is <folder>/%s", s.Agent)
}

// usage is the message of "install <verb>" with no system: the shape, examples, the systems and
// how to add one.
func usage(verb string, c cli.IO, config string) string {
	_, _, cfg := Systems(c, config)
	if cfg == "" {
		cfg = "the user's user.smith.json"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "usage: docsmith install %s <system> <folder>\n\nExamples:\n", verb)
	fmt.Fprintf(&b, "  docsmith install %s claude ~           every project on this machine\n", verb)
	fmt.Fprintf(&b, "  docsmith install %s claude <project>   one project folder\n\n", verb)
	if verb == "agent" {
		b.WriteString("Adds docsmith's rules to that tool's rules file (CLAUDE.md for claude).\n\n")
	}
	b.WriteString(Table(c, config))
	b.WriteString("\n<folder> is where that tool looks: ~ for your own account, or a project's folder.\n")
	fmt.Fprintf(&b, "\nTo add another tool, put this in %s:\n  {\"systems\": {\"mytool\": {\"agent\": \"MYTOOL.md\"}}}", cfg)
	return b.String()
}

// resolve parses "<system> <folder>" and returns the system and the absolute folder; code is
// non-zero when the command must stop (the message is printed).
func resolve(verb string, args []string, c cli.IO) (sys System, dir string, yes bool, code int) {
	fs := cli.NewFlagSet("install "+verb, Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("install %s: %v", verb, err)
		return sys, "", false, 2
	}
	config := fs.Lookup("config").Value.String()
	yes = fs.Lookup("yes").Value.String() == "true"
	if len(pos) == 0 {
		c.Errf("%s", usage(verb, c, config))
		return sys, "", false, 2
	}
	builtIn, custom, _ := Systems(c, config)
	found := false
	var names []string
	for _, s := range append(builtIn, custom...) { // a custom name after a built-in one replaces it
		names = append(names, s.Name)
		if s.Name == pos[0] {
			sys, found = s, true
		}
	}
	if !found {
		c.Errf("install %s: unknown system %q; the systems are %s", verb, pos[0], strings.Join(names, ", "))
		return sys, "", false, 2
	}
	if len(pos) < 2 {
		c.Errf("install %s: the folder is required: docsmith install %s %s <folder> (use ~ for your user-level install)", verb, verb, sys.Name)
		return sys, "", false, 2
	}
	if len(pos) > 2 {
		c.Errf("install %s: one system and one folder, got %q", verb, pos)
		return sys, "", false, 2
	}
	return sys, settings.AbsFrom(c.HomeDir, c.WorkDir, pos[1]), yes, 0
}

// confirm asks "Overwrite? [y/N] " on standard input; only y or yes (any case) is a yes. No
// input is a no.
func confirm(c cli.IO) bool {
	c.Errf("Overwrite? [y/N] ")
	if c.Stdin == nil {
		return false
	}
	line, _ := bufio.NewReader(c.Stdin).ReadString('\n')
	a := strings.ToLower(strings.TrimSpace(line))
	return a == "y" || a == "yes"
}

// Merge puts block into text: it replaces the one fenced block, or appends the block when there
// is none. Every byte outside the fence stays. An unmatched or doubled fence is an error.
func Merge(text, block string) (string, error) {
	nb, ne := strings.Count(text, manual.AgentBegin), strings.Count(text, manual.AgentEnd)
	if nb == 0 && ne == 0 {
		if text == "" {
			return block, nil
		}
		sep := "\n"
		if !strings.HasSuffix(text, "\n") {
			sep = "\n\n"
		}
		return text + sep + block, nil
	}
	i, j := strings.Index(text, manual.AgentBegin), strings.Index(text, manual.AgentEnd)
	if nb != 1 || ne != 1 || j < i {
		return "", fmt.Errorf("the docsmith block has no matching begin and end line (one %q and one %q, in that order, are needed)", manual.AgentBegin, manual.AgentEnd)
	}
	end := j + len(manual.AgentEnd)
	if strings.HasPrefix(text[end:], "\r\n") {
		end += 2
	} else if strings.HasPrefix(text[end:], "\n") {
		end++
	}
	return text[:i] + block + text[end:], nil
}

// RunAgent writes the docsmith block of the agent file.
func RunAgent(args []string, c cli.IO) int {
	sys, dir, yes, code := resolve("agent", args, c)
	if code != 0 {
		return code
	}
	if sys.Agent == "" || filepath.Base(sys.Agent) != sys.Agent {
		c.Errf("install agent: the system %q has no agent file name (a plain file name is needed)", sys.Name)
		return 2
	}
	p := filepath.Join(dir, sys.Agent)
	have, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		c.Errf("install agent: cannot read %s: %v", p, err)
		return 2
	}
	out, err := Merge(string(have), manual.AgentBlock())
	if err != nil {
		c.Errf("install agent: %s: %v", p, err)
		return 2
	}
	if strings.Contains(string(have), manual.AgentBegin) && !yes {
		c.Errf("install agent: %s already has the docsmith block\n", p)
		if !confirm(c) {
			c.Errf("install agent: nothing written")
			return 1
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.Errf("install agent: cannot write %s: %v", p, err)
		return 2
	}
	if err := fsutil.WriteAtomic(p, []byte(out)); err != nil {
		c.Errf("install agent: cannot write %s: %v", p, err)
		return 2
	}
	c.Outf("%s", p)
	return 0
}
