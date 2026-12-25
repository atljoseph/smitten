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

// setOpenCmd is config --set-open-cmd: it saves the command open runs in the user's user.smit.json and leaves the
// rest of the file as it is, comments too. "" takes the key out, which is the default again.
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
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		b, err = []byte("{}\n"), nil
		if command == "" {
			return nil
		}
	}
	if err != nil {
		return err
	}
	var val json.RawMessage
	if command != "" {
		val = json.RawMessage(quoteJSON(command))
	}
	if b, err = ordjson.Set(b, "open", val); err != nil {
		return err
	}
	if _, err := ordjson.Members(b); err != nil { // never save a file smitten could not read back
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return fsutil.WriteAtomic(path, b)
}

// quoteJSON is a JSON string with &, < and > as typed, so a person can read the file.
func quoteJSON(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.TrimSpace(b.String())
}
