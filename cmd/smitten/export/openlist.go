package export

import (
	"bytes"
	"encoding/json"
	"runtime"
	"slices"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/settings"
)

// OpenListFlags is the flag table of open list.
var OpenListFlags = []cli.Flag{
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON array of {system, command, opens}"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
}

type openExample struct {
	System  string `json:"system"`
	Command string `json:"command"`
	Opens   string `json:"opens"`
}

const anySystem = "any"

// openExamples are commands to start from. open list and guides/reference/commands.md print them.
var openExamples = []openExample{
	{anySystem, "code {file}", "VS Code"},
	{anySystem, "cursor {file}", "Cursor"},
	{anySystem, "zed {file}", "Zed"},
	{anySystem, "soffice {file}", "LibreOffice or OpenOffice"},
	{"mac", "open {file}", "the app the Mac uses for the file"},
	{"mac", "open -a Preview {file}", "Preview, or any app by its name"},
	{"mac", "open -a 'Visual Studio Code' {file}", "VS Code when code is not on the PATH"},
	{"mac", "open -R {file}", "the file's folder in Finder"},
	{"windows", "explorer {file}", "the app Windows uses for the file"},
	{"windows", "explorer /select,{file}", "the file's folder"},
	{"linux", "xdg-open {file}", "the app the desktop uses for the file"},
	{"linux", "evince {file}", "the GNOME document viewer"},
	{"linux", "okular {file}", "the KDE document viewer"},
}

// OpenExamplesText is every example as a markdown table, for the docs.
func OpenExamplesText() string {
	var b strings.Builder
	b.WriteString("| system | command | opens |\n| --- | --- | --- |\n")
	for _, e := range openExamples {
		b.WriteString("| " + e.System + " | `" + e.Command + "` | " + e.Opens + " |\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// systemName is the name open list has for a system; every other Unix is near enough to linux.
func systemName(goos string) string {
	switch goos {
	case "darwin", "macos", "mac":
		return "mac"
	case "windows":
		return "windows"
	default:
		return "linux"
	}
}

// RunOpenList is open list: the examples for this computer, or for the system named, or for all.
func RunOpenList(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("open list", OpenListFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("open list: %v", err)
		return 2
	}
	system := systemName(runtime.GOOS)
	if len(pos) > 0 {
		system = strings.ToLower(pos[0])
		if len(pos) > 1 || !slices.Contains([]string{"mac", "macos", "darwin", "windows", "linux", "all"}, system) {
			c.Errf("open list: use open list [mac|windows|linux|all]")
			return 2
		}
		if system != "all" {
			system = systemName(system)
		}
	}
	rows := []openExample{}
	t := cli.Table{Head: []string{"SYSTEM", "COMMAND", "OPENS"}}
	for _, e := range openExamples {
		if system == "all" || e.System == anySystem || e.System == system {
			rows = append(rows, e)
			t.Rows = append(t.Rows, []string{e.System, e.Command, e.Opens})
		}
	}
	if fs.Lookup("json").Value.String() == "true" {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rows); err != nil {
			c.Errf("open list: %v", err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	cfg, err := settings.UserConfigPath(fs.Lookup("config").Value.String(), c.HomeDir, c.WorkDir, c.ConfigDir)
	if err != nil {
		c.Errf("open list: cannot find the user's config folder: %v", err)
		return 2
	}
	user, _ := settings.LoadUser(cfg)
	now := user.OpenCmdDefault
	if now == "" {
		now = "the default"
	}
	c.Table(t)
	c.Outf("\nYours now: %s. To change it: smitten config set openCmdDefault \"<command>\"", now)
	return 0
}
