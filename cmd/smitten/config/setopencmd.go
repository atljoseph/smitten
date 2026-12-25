package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/ordjson"
	"smitten/internal/settings"
)

// setOpenCmd is config --set-open-cmd: it saves the command open runs in the user's user.smit.json and keeps the
// file's other keys. "" takes the key out, which is the default again.
func setOpenCmd(command, config string, c cli.IO) int {
	path, err := settings.UserConfigPath(config, c.HomeDir, c.WorkDir, c.ConfigDir)
	if err != nil {
		c.Errf("config: cannot find the user's config folder: %v", err)
		return 2
	}
	command = strings.TrimSpace(command)
	if command != "" && !strings.Contains(command, "{file}") {
		command += " {file}"
	}
	if err := saveOpen(path, command); err != nil {
		c.Errf("config: %s was not changed: %v", path, err)
		return 1
	}
	if command == "" {
		c.Outf("open uses the default again (%s)", path)
	} else {
		c.Outf("open now runs: %s (%s)", command, path)
	}
	return 0
}

func saveOpen(path, command string) error {
	var top []ordjson.Member
	b, err := os.ReadFile(path)
	if err == nil {
		if top, err = ordjson.Members(b); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	i := ordjson.Find(top, "open")
	val := json.RawMessage(quoteJSON(command))
	switch {
	case command == "" && i < 0:
		return nil
	case command == "":
		top = append(top[:i], top[i+1:]...)
	case i < 0:
		top = append(top, ordjson.Member{Key: "open", Val: val})
	default:
		top[i].Val = val
	}
	out, err := ordjson.Object(top, "")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return fsutil.WriteAtomic(path, append(out, '\n'))
}

// quoteJSON is a JSON string with &, < and > as typed, so a person can read the file.
func quoteJSON(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSpace(b.String())
}
