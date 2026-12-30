// Package session is what the commands that read the settings share: the user's user.smit.json,
// the built-in defaults and the workspace. Export keeps its own copy of this start.
package session

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// Options says how Open behaves.
type Options struct {
	Workspace     string // the --workspace flag
	Config        string // the --config flag
	NeedWorkspace bool   // no workspace found is an error (exit 2); false lets config go on
	FromWorkspace string // the --from-workspace flag: where --from looks first; "" is the workspace itself
	Lenient       bool   // report errors in the user's user.smit.json as findings instead of stopping
}

// Session is one command's start.
type Session struct {
	C            cli.IO
	BuiltIn      *settings.Layer
	User         *settings.Layer
	UserPath     string
	UserFindings []rules.Finding
	Workspace    string // "" when none was found and Options.NeedWorkspace was false
	Donor        string // the workspace --from reads: Workspace unless --from-workspace names another folder
	Home         tools.Home
}

// Open reads the settings. An error means the command could not run: print it and exit 2.
func Open(c cli.IO, o Options) (*Session, error) {
	s := &Session{C: c, Home: tools.Home{Env: c.Env, Executable: c.Executable, Temp: c.TempDir}}
	var err error
	s.UserPath, err = settings.UserConfigPath(o.Config, c.HomeDir, c.WorkDir, c.ConfigDir)
	if err != nil {
		return nil, fmt.Errorf("cannot find the user's config folder: %v", err)
	}
	s.Home.Fonts = tools.UserFonts(s.UserPath)
	var fs []rules.Finding
	s.BuiltIn, fs = settings.LoadBuiltIn()
	if rules.HasErrors(fs) {
		return nil, fmt.Errorf("the built-in.smit.json has errors:\n%s", strings.TrimRight(rules.Lines(fs), "\n"))
	}
	s.User, s.UserFindings = settings.LoadUser(s.UserPath)
	if !o.Lenient && rules.HasErrors(s.UserFindings) {
		return nil, fmt.Errorf("cannot read %s:\n%s", s.UserPath, strings.TrimRight(rules.Lines(s.UserFindings), "\n"))
	}
	if c.WorkDir == "" {
		return nil, fmt.Errorf("cannot read the current folder")
	}
	s.Workspace, err = settings.FindWorkspace(o.Workspace, s.User, c.WorkDir, c.HomeDir)
	if err != nil {
		if !o.NeedWorkspace && o.Workspace == "" {
			return s, nil
		}
		return nil, err
	}
	s.Donor = s.Workspace
	if o.FromWorkspace != "" {
		d, err := settings.FindWorkspace(o.FromWorkspace, s.User, c.WorkDir, c.HomeDir)
		if err != nil {
			return nil, fmt.Errorf("%s", strings.Replace(err.Error(), "--workspace", "--from-workspace", 1))
		}
		if !sameFolder(d, s.Workspace) {
			s.Donor = d
		}
	}
	return s, nil
}

// sameFolder reports whether two paths are the same folder, links resolved when they can be.
func sameFolder(a, b string) bool {
	if x, err := filepath.EvalSymlinks(a); err == nil {
		a = x
	}
	if y, err := filepath.EvalSymlinks(b); err == nil {
		b = y
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// FromWorkspaceFlag is the --from-workspace flag of every new command that takes --from.
var FromWorkspaceFlag = cli.Flag{Name: "from-workspace", Type: "string", Default: "", Text: "look for --from in this workspace (a registered name or a folder), then the built-ins, instead of in the target workspace; the copy still goes into the target workspace; needs --from"}

// FromWorkspace is the --from-workspace value, and false with the message already printed when it
// is given without --from.
func FromWorkspace(c cli.IO, cmd string, fs *flag.FlagSet) (string, bool) {
	fw := fs.Lookup("from-workspace").Value.String()
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if set["from-workspace"] && (fw == "" || !set["from"]) {
		c.Errf("%s: --from-workspace names where --from looks, so give --from <name> with it", cmd)
		return "", false
	}
	return fw, true
}

// WorkspaceName is the name the user config gives the workspace folder, else the folder's base name.
func (s *Session) WorkspaceName() string {
	for name, dir := range s.User.Workspaces {
		if filepath.Clean(settings.AbsFrom(s.C.HomeDir, s.C.WorkDir, dir)) == filepath.Clean(s.Workspace) {
			return name
		}
	}
	return filepath.Base(s.Workspace)
}

// RegisteredNames lists the names of the workspaces the user config registers, sorted.
func (s *Session) RegisteredNames() []string {
	names := make([]string, 0, len(s.User.Workspaces))
	for n := range s.User.Workspaces {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// PreviewDir is the folder, inside the temp folder, that preview and export --preview write to
// and tidy removes.
const PreviewDir = "smitten-preview"

// GalleryDir is the temp folder the galleries and syntax try write to.
const GalleryDir = "smitten-gallery"

// GalleryOut is the help of --out of a gallery command.
const GalleryOut = "write the PDF to this .pdf file; a file that exists is left alone and the command exits 1. Without it the PDF goes to smitten-gallery/ in the temp folder"

// GalleryFile is where a gallery goes: the file --out names, or name in GalleryDir. A code that is not 0
// ends the command, which has said why.
func GalleryFile(c cli.IO, cmd, out, name string) (string, int) {
	if out == "" {
		dir := filepath.Join(TmpParent(c), GalleryDir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			c.Errf("%s: %v", cmd, err)
			return "", 2
		}
		return filepath.Join(dir, name), 0
	}
	dest := settings.AbsFrom(c.HomeDir, c.WorkDir, out)
	if !strings.EqualFold(filepath.Ext(dest), ".pdf") {
		c.Errf("%s: --out needs a .pdf file", cmd)
		return "", 2
	}
	if _, err := os.Lstat(dest); err == nil {
		c.Errf("%s: %s already exists; nothing was written", cmd, dest)
		return "", 1
	}
	return dest, 0
}

// TmpParent is the operating system's temp folder, read from the run's own environment.
func TmpParent(c cli.IO) string {
	for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
		if v := c.Getenv(k); v != "" {
			return v
		}
	}
	return c.TempDir
}

// Fail prints an error that stops a command and returns exit code 2.
func Fail(c cli.IO, err error) int {
	c.Errf("%s", err.Error())
	return 2
}
