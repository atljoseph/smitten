package config

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/ordjson"
	"smitten/internal/rules"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// SetFlags is the flag table of config set.
var SetFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "save it for this workspace, by name or folder; with no --workspace and no --doc it is your own setting, for every workspace"},
	{Name: "doc", Type: "string", Default: "", Text: "save it for this doc, or for one version as <doc>/<version>"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
}

// RunSet saves one setting in the file the flags name and leaves the rest of that file as it is,
// comments too. An empty value takes the setting out.
func RunSet(args []string, c cli.IO) int {
	const cmd = "config set"
	fs := cli.NewFlagSet(cmd, SetFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 2 {
		c.Errf(`%s: give one setting and its value, with a value of more than one word in quotes, such as %s openCmdDefault "code {file}"; smitten config list shows each setting and where it goes`, cmd, cmd)
		return 2
	}
	// An empty --workspace or --doc, from a variable that was not set, must not fall through to the
	// person's own settings.
	empty := ""
	fs.Visit(func(f *flag.Flag) {
		if f.Value.String() == "" {
			empty = f.Name
		}
	})
	if empty != "" {
		c.Errf("%s: --%s is empty; nothing was changed", cmd, empty)
		return 2
	}
	key, value := pos[0], strings.TrimSpace(pos[1])
	doc, ok := settings.KeyDocFor(key)
	if !ok {
		c.Errf("%s: there is no setting %q; smitten config list shows each one and where it goes", cmd, key)
		return 2
	}
	if !doc.OneValue() {
		c.Errf("%s: %s holds more than one value, so write it in the file; smitten config show %s has the shape", cmd, key, key)
		return 2
	}
	if key == "openCmdDefault" && value != "" && !strings.Contains(value, "{file}") {
		value += " {file}"
	}
	file, level, code := setTarget(cmd, fs, c)
	if code != 0 {
		return code
	}
	if !takes(level, key) {
		c.Errf("%s: %s is not a setting of %s; it goes in %s", cmd, key, filepath.Base(file), filesOf(key))
		return 2
	}
	b, err := os.ReadFile(file)
	if os.IsNotExist(err) && level == settings.User {
		b, err = []byte("{}\n"), nil
	}
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 1
	}
	if _, found := settings.ReadBytes(b, level, filepath.Base(file), filepath.Dir(file)); value != "" && rules.HasErrors(found) && !hasKey(b, key) {
		c.Errf("%s: %s was not changed, because it has a mistake to fix first:\n%s", cmd, file, strings.TrimRight(rules.Lines(found), "\n"))
		return 1
	}
	out, err := with(b, level, key, value)
	if err != nil {
		c.Errf("%s: %s was not changed: %v", cmd, file, err)
		return 1
	}
	l, found := settings.ReadBytes(out, level, filepath.Base(file), filepath.Dir(file))
	if rules.HasErrors(found) {
		c.Errf("%s: %s was not changed:\n%s", cmd, file, strings.TrimRight(rules.Lines(found), "\n"))
		return 2
	}
	if why := points(key, value, file, c.HomeDir, l); why != "" {
		c.Errf("%s: %s was not changed: %s", cmd, file, why)
		return 2
	}
	if string(out) != string(b) {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 1
		}
		if err := fsutil.WriteAtomic(file, out); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 1
		}
	}
	if value == "" {
		c.Outf("%s is not set in %s", key, file)
	} else {
		c.Outf("%s is %s in %s", key, quoteJSON(value), file)
	}
	return 0
}

// setTarget is the file the flags name and its level: the user's own with neither --workspace nor --doc.
func setTarget(cmd string, fs *flag.FlagSet, c cli.IO) (string, settings.Level, int) {
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	if str("workspace") == "" && str("doc") == "" {
		file, err := settings.UserConfigPath(str("config"), c.HomeDir, c.WorkDir, c.ConfigDir)
		if err != nil {
			c.Errf("%s: cannot find the user's config folder: %v", cmd, err)
			return "", 0, 2
		}
		return file, settings.User, 0
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: true})
	if err != nil {
		return "", 0, session.Fail(c, err)
	}
	if str("doc") == "" {
		return filepath.Join(s.Workspace, "work.smit.json"), settings.Workspace, 0
	}
	file, level, err := settings.DocFile(s.Workspace, str("doc"))
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return "", 0, 2
	}
	return file, level, 0
}

func takes(level settings.Level, key string) bool {
	for _, l := range settings.KeyLevels(key) {
		if l == level {
			return true
		}
	}
	return false
}

// filesOf names the files that take a setting, for a person who picked another one.
func filesOf(key string) string {
	name := map[settings.Level]string{settings.User: "your own user.smit.json (no --workspace and no --doc)", settings.Workspace: "work.smit.json (--workspace)",
		settings.Doc: "doc.smit.json (--doc <doc>)", settings.Manuscript: "manuscript.smit.json (--doc <doc>/<version>)"}
	var out []string
	for _, l := range settings.KeyLevels(key) {
		if n := name[l]; n != "" {
			out = append(out, n)
		}
	}
	return strings.Join(out, ", ")
}

func hasKey(b []byte, key string) bool {
	ms, err := ordjson.Members(b)
	return err == nil && ordjson.Find(ms, key) >= 0
}

// with is the settings file b with key set to value, or taken out when value is empty.
func with(b []byte, level settings.Level, key, value string) ([]byte, error) {
	var val json.RawMessage
	if value != "" {
		val = json.RawMessage(quoteJSON(value))
	}
	out, err := ordjson.Set(b, key, val)
	if err == nil && level == settings.User && key == "openCmdDefault" { // its old name would come back when the new one goes
		out, err = ordjson.Set(out, settings.OldOpen, nil)
	}
	return out, err
}

// points says what is wrong with a setting that names something which is not there, for the current
// version of a doc and the default workspace, which would stop every command after it, and for the folder of
// the smitten program, which would only fail later, in an agent that looks for it there.
func points(key, value, file, home string, l *settings.Layer) string {
	switch {
	case key == "current" && value == "":
		return "a doc needs a current version"
	case key == "current":
		if _, err := os.Stat(filepath.Join(filepath.Dir(file), value, "manuscript.smit.json")); err != nil {
			return fmt.Sprintf("the doc has no version %q", value)
		}
	case key == "install" && value != "":
		for _, name := range []string{"smitten", "smitten.exe"} {
			if st, err := os.Stat(filepath.Join(settings.ExpandHome(home, l.Install), name)); err == nil && !st.IsDir() {
				return ""
			}
		}
		return fmt.Sprintf("there is no smitten program in %s", l.Install)
	case key == "default" && value != "" && l.Workspaces[value] == "":
		return fmt.Sprintf("no workspace is called %q; smitten workspaces list shows them", value)
	}
	return ""
}

// quoteJSON is a JSON string with &, < and > as typed, so a person can read the file.
func quoteJSON(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSpace(b.String())
}
