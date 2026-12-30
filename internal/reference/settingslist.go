package reference

import (
	"bytes"
	"encoding/json"

	"smitten/internal/cli"
	"smitten/internal/settings"
)

// settingRow is one setting of config list.
type settingRow struct {
	Name string `json:"name"`
	// ConfigSet says whether config set saves it.
	ConfigSet bool `json:"configSet"`
	// Levels are the settings files that take it, least local first.
	Levels  []string `json:"levels"`
	Holds   string   `json:"holds"`
	Summary string   `json:"summary"`
}

func settingRows() []settingRow {
	var out []settingRow
	for _, k := range settings.KeyDocs {
		r := settingRow{Name: k.Name, ConfigSet: k.OneValue(), Levels: []string{}, Holds: k.Type, Summary: firstSentence(k.Text)}
		for _, l := range settings.KeyLevels(k.Name) {
			if l != settings.BuiltIn { // inside the program: nobody can write it
				r.Levels = append(r.Levels, l.String())
			}
		}
		out = append(out, r)
	}
	return out
}

// RunSettingsList is config list: every setting, whether config set saves it, and the levels that take it.
func RunSettingsList(flags []cli.Flag, args []string, c cli.IO) int {
	fs := cli.NewFlagSet("config list", flags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("config list: takes only --json")
		return 2
	}
	rows := settingRows()
	if fs.Lookup("json").Value.String() == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rows); err != nil {
			c.Errf("config list: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	t := cli.Table{Head: []string{"SETTING", "CONFIG SET", "GOES IN", "HOLDS", "WHAT IT IS"}, Cut: true}
	for _, r := range rows {
		saves := "no"
		if r.ConfigSet {
			saves = "yes"
		}
		levels := ""
		for i, l := range r.Levels {
			if i > 0 {
				levels += ", "
			}
			levels += l
		}
		t.Rows = append(t.Rows, []string{r.Name, saves, levels, r.Holds, r.Summary})
	}
	c.Table(t)
	c.Outf("")
	c.Outf("CONFIG SET yes: smitten config set <setting> \"<value>\" saves it, for the level you pick:")
	c.Outf("  user        no flag: your own, for every workspace on this computer")
	c.Outf("  workspace   --workspace <name or folder>")
	c.Outf("  doc         --doc <doc>")
	c.Outf("  manuscript  --doc <doc>/<version>")
	c.Outf("CONFIG SET no: write it in the file. smitten config show <setting> has the shape, and every setting in full.")
	return 0
}
