package export

import (
	"cmp"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"smitten/internal/assemble"
	"smitten/internal/cli"
	"smitten/internal/settings"
)

// OpenFlags is the open flag table.
var OpenFlags = []cli.Flag{
	{Name: "format", Type: "string", Default: "", Text: "which file of the doc: " + settings.FormatChoice() + ", or source for its " + assemble.Manuscript},
	{Name: "file", Type: "string", Default: "", Text: "open this file instead of a doc"},
	{Name: "print", Type: "bool", Default: "false", Text: "only print the command that would open it"},
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
}

const sourceFormat = "source"

// startApp runs a command. A test replaces it, so no test opens a window.
var startApp = runCommand

// RunOpen is the open command: it opens a doc's finished file, or any file, and makes nothing.
func RunOpen(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("open", OpenFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("open: %v", err)
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	given := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { given[f.Name] = true })
	switch {
	case given["file"]:
		if len(pos) > 0 || given["format"] || str("file") == "" {
			c.Errf("open: --file takes one file, with no doc and no --format")
			return 2
		}
		return openFile(str("file"), str("config"), str("print") == "true", c)
	case len(pos) == 0 || pos[0] == "":
		c.Errf("open: use open <doc> [<version>] or open --file <path>; open list shows commands to choose from")
		return 2
	case strings.ContainsAny(pos[0], `/\.`): // a doc's name has none of these
		c.Errf("open: %s is not a doc's name; for a file use open --file %s", pos[0], quote(runtime.GOOS, pos[0]))
		return 2
	}
	return openDoc(pos, options{workspace: str("workspace"), config: str("config"), format: str("format")}, str("print") == "true", c)
}

func openFile(name, config string, only bool, c cli.IO) int {
	cfg, err := settings.UserConfigPath(config, c.HomeDir, c.WorkDir, c.ConfigDir)
	if err != nil {
		c.Errf("open: cannot find the user's config folder: %v", err)
		return 2
	}
	user, fs := settings.LoadUser(cfg)
	for _, f := range fs { // the default still works when the user's settings cannot be read
		fmt.Fprintln(c.Stderr, f.Line())
	}
	path := settings.AbsFrom(c.HomeDir, c.WorkDir, name)
	if _, err := os.Stat(path); err != nil {
		c.Errf("open: no file at %s", path)
		return 1
	}
	return openPath(strings.ToLower(strings.TrimPrefix(filepath.Ext(path), ".")), path, user, only, c)
}

func openDoc(pos []string, o options, only bool, c cli.IO) int {
	if len(pos) > 2 {
		c.Errf("open: too many arguments; use open <doc> [<version>]")
		return 2
	}
	if o.format != "" && o.format != sourceFormat && !settings.ValidFormat(o.format) {
		c.Errf("open: --format must be %s, or %s, not %q%s", settings.FormatChoice(), sourceFormat, o.format, settings.WhyNoFormat(o.format))
		return 2
	}
	s, e := newSession(c, o)
	if e != nil {
		return fail(c, e)
	}
	version := ""
	if len(pos) == 2 {
		version = pos[1]
	}
	res, err := s.resolve(pos[0], version)
	if err != nil {
		c.Errf("open: %v", err)
		return 2
	}
	if res.Version == "" {
		return fail(c, &exitErr{code: 1, findings: res.Findings})
	}
	if o.format == sourceFormat {
		return openPath(sourceFormat, filepath.Join(res.VersionDir, assemble.Manuscript), s.user, only, c)
	}
	dir := settings.ExportDir(settings.AbsFrom(c.HomeDir, s.ws, res.Settings.OutDir), res.Doc)
	formats := settings.FormatOrder // pdf is first
	if o.format != "" {
		formats = []string{o.format}
	}
	for _, f := range formats {
		name := settings.ExportName(res.Doc, res.Version)
		if f == "pdf" {
			sheet, _ := res.Settings.OptionsFor(f)["sheet"].(string)
			name = settings.PDFName(name, sheet)
		}
		if path := exported(dir, name, f); path != "" {
			return openPath(f, path, s.user, only, c)
		}
	}
	hint := "smitten export " + res.Doc + " " + res.Version
	if o.format != "" {
		hint += " --format " + o.format
	}
	if o.workspace != "" {
		hint += fmt.Sprintf(" --workspace %q", o.workspace)
	}
	c.Errf("open: %s has no finished file in %s. To make it: %s", strings.TrimSpace(res.Doc+" "+res.Version+" "+o.format), dir, hint)
	return 1
}

// exported is the file export wrote for the format, the first page when it writes one file for each, or ""
// when there is none.
func exported(dir, name, format string) string {
	path := settings.ExportFile(dir, name, format)
	if ext := settings.PageFiles(format); ext != "" {
		path = filepath.Join(settings.ExportFolder(dir, name, format), settings.PageName(name, format)+"-1."+ext)
	}
	if !fileExists(path) {
		return ""
	}
	return path
}

// openCommand is the command that opens a file. Only the user's own settings count, so a workspace
// from someone else cannot pick a program to run.
func openCommand(format, path string, user *settings.Layer, c cli.IO) string {
	app := strings.TrimSpace(user.Preview[format])
	if app == "" && settings.BookletPages(format) { // it is a PDF, or a picture of one
		app = strings.TrimSpace(user.Preview[cmp.Or(settings.PageFiles(format), "pdf")])
	}
	if app == "" {
		app = strings.TrimSpace(user.OpenCmdDefault)
	}
	if app == "" {
		app = defaultApp(runtime.GOOS, format, func(command string) bool {
			_, err := exec.LookPath(command)
			return err == nil
		}, func(app string) bool {
			return isDir("/Applications/"+app) || isDir(filepath.Join(c.HomeDir, "Applications", app))
		})
	}
	return fillFile(runtime.GOOS, app, path)
}

// openPath opens one file, or with only prints the command and runs nothing.
func openPath(format, path string, user *settings.Layer, only bool, c cli.IO) int {
	command := openCommand(format, path, user, c)
	if only {
		c.Outf("%s", command)
		return 0
	}
	if err := startApp(command, c.Env); err != nil {
		c.Errf("open: this did not work (%v): %s\nAn AI's sandbox may have blocked it. Run smitten open again as the whole command, with nothing before or after it: no pipe, no cd, no &&. If it fails again, stop and give the person the command above.", err, command)
		return 1
	}
	c.Outf("ran: %s", command)
	return 0
}

// openWait is how long a program gets to fail. One that is still running then has opened the file,
// and it stays open when smitten ends.
const openWait = 2 * time.Second

func runCommand(command string, env []string) error {
	cmd := shell(command)
	cmd.Env = env
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if runtime.GOOS == "windows" && strings.HasPrefix(command, "explorer") {
			return nil // explorer exits 1 when it worked
		}
		return err
	case <-time.After(openWait):
		return nil
	}
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// officeFiles are the files soffice, which is LibreOffice or OpenOffice, is for.
var officeFiles = []string{"docx", "doc", "odt", "rtf", "pptx", "ppt", "odp", "xlsx", "xls", "ods"}

// defaultApp is the command when the user set none: VS Code, else soffice for an office file, else
// the computer's own app for the file. A Mac often has the apps without their commands on the PATH.
func defaultApp(goos, format string, hasCommand, hasMacApp func(string) bool) string {
	type app struct {
		command string
		mac     []string
	}
	apps := []app{{"code", []string{"Visual Studio Code"}}}
	if slices.Contains(officeFiles, format) {
		apps = append(apps, app{"soffice", []string{"LibreOffice", "OpenOffice"}})
	}
	for _, a := range apps {
		if hasCommand(a.command) {
			return a.command + " {file}"
		}
		for _, name := range a.mac {
			if goos == "darwin" && hasMacApp(name+".app") {
				return "open -a " + quote(goos, name) + " {file}"
			}
		}
	}
	switch goos {
	case "darwin":
		return "open {file}"
	case "windows":
		return "explorer {file}"
	default:
		return "xdg-open {file}"
	}
}

// fillFile puts the path in place of {file}, or at the end, quoted for a shell.
func fillFile(goos, command, path string) string {
	command = strings.NewReplacer(`"{file}"`, "{file}", "'{file}'", "{file}").Replace(command)
	if !strings.Contains(command, "{file}") {
		command += " {file}"
	}
	return strings.ReplaceAll(command, "{file}", quote(goos, path))
}

var plainWord = regexp.MustCompile(`^[\p{L}\p{N}_./:\\-]+$`)

// quote writes a word so that a shell reads it as one. A Windows path cannot hold a ".
func quote(goos, s string) string {
	switch {
	case goos == "windows" && !plainWord.MatchString(s):
		return `"` + s + `"`
	case goos == "windows", plainWord.MatchString(s) && !strings.Contains(s, `\`):
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
