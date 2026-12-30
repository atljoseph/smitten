package export

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// FormatsFlags is the flag table of export formats list.
var FormatsFlags = []cli.Flag{
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON array of {format, program, themeFile, themes}, in export order; themes lists the built-in themes that make the format"},
}

// formatRow is one format: the program that makes it, the theme file it needs and the built-in
// themes that hold that file.
type formatRow struct {
	Format    string   `json:"format"`
	Program   string   `json:"program"`
	ThemeFile string   `json:"themeFile"`
	Themes    []string `json:"themes"`
}

// RunFormats is export formats list: one line per format, in export order.
func RunFormats(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("export formats list", FormatsFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("export formats list: takes only --json")
		return 2
	}
	dir, looked := tools.Home{Env: c.Env, Executable: c.Executable, Temp: c.TempDir}.FindItem("themes")
	if dir == "" {
		c.Errf("export formats list: the themes folder was not found. Looked in: %s", strings.Join(looked, "; "))
		return 2
	}
	made := map[string][]string{} // format to the built-in themes that make it
	themes := 0
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		themes++
		for _, f := range settings.ThemeFormats(filepath.Join(dir, e.Name())) {
			made[f] = append(made[f], e.Name())
		}
	}
	for _, f := range []string{settings.PDFBooklet, settings.PDFBookletSeq, settings.PNGBooklet, settings.PNGBookletSeq} {
		made[f] = []string{"smit-default"} // the others set their own page, wider than tall
	}
	rows := []formatRow{}
	for _, f := range settings.FormatOrder {
		prog := "Pandoc"
		if settings.TypstFormat(f) {
			prog = "Typst"
		}
		th := made[f]
		sort.Strings(th)
		if th == nil {
			th = []string{}
		}
		rows = append(rows, formatRow{f, prog, settings.ThemeFile(f), th})
	}
	if fs.Lookup("json").Value.String() == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rows); err != nil {
			c.Errf("export formats list: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	t := cli.Table{Head: []string{"FORMAT", "MADE BY", "THEME FILE", "THEMES"}}
	for _, r := range rows {
		file, in := r.ThemeFile, strings.Join(r.Themes, ", ")
		if len(r.Themes) > 1 && len(r.Themes) == themes {
			in = "all"
		}
		if file == "" {
			file = "none"
		}
		t.Rows = append(t.Rows, []string{r.Format, r.Program, file, in})
	}
	c.Table(t)
	c.Outf("\nPage size: see \"Which size do I set?\" in smitten export man.\n")
	return 0
}
