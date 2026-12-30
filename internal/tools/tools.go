// Package tools finds, version-checks and runs Pandoc and Typst.
package tools

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"smitten/internal/cli"
	"smitten/internal/defaults"
	"smitten/internal/devpath"
	"smitten/internal/jsonc"
	"smitten/internal/themes"
)

// Spec is one program in tools.json: the lowest version smitten accepts, the short install
// hint and the install data copied from the official pages.
type Spec struct {
	Version  string   `json:"version"`
	Install  string   `json:"install"`
	Official string   `json:"official"`
	Releases string   `json:"releases"`
	Search   []string `json:"search"`
	Mac      []string `json:"mac"`
	Windows  []string `json:"windows"`
	Linux    string   `json:"linux"`
	Any      []string `json:"any"`
	Notes    []string `json:"notes"`
}

// Pair is one row of the version pairs table.
type Pair struct {
	Pandoc string `json:"pandoc"`
	Typst  string `json:"typst"`
	Basis  string `json:"basis"`
}

type file struct {
	Tools map[string]Spec `json:"tools"`
	Pairs []Pair          `json:"pairs"`
}

func readFile() (file, error) {
	var f file
	if err := jsonc.Unmarshal(defaults.ToolsJSON(), &f); err != nil {
		return f, fmt.Errorf("tools.json: %w", err)
	}
	return f, nil
}

// Specs reads the programs in tools.json.
func Specs() (map[string]Spec, error) {
	f, err := readFile()
	return f.Tools, err
}

// Pairs reads the version pairs in tools.json, newest first.
func Pairs() ([]Pair, error) {
	f, err := readFile()
	return f.Pairs, err
}

// Exe adds the .exe suffix on Windows.
func Exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// Home is where the lookup order starts: SMITTEN_HOME, then the folder beside the binary.
// Both are folders shaped like the download. Executable is the binary's path, which main reads.
type Home struct {
	Env        []string
	Executable string
	// Fonts is the user's fonts folder, which every workspace shares: smitten downloads fonts into it.
	Fonts string
	// Temp is the temp folder. The themes in the binary go there when the user's cache folder cannot be written, as in a sandbox.
	Temp string
}

// UserFonts is the user's fonts folder: the one beside the user's user.smit.json.
func UserFonts(userConfig string) string { return filepath.Join(filepath.Dir(userConfig), "fonts") }

// Dirs returns the download-shaped folders in lookup order, with a label for each, whether
// or not they exist.
func (h Home) Dirs() (dirs, labels []string) {
	if v, ok := (cli.IO{Env: h.Env}).Lookup("SMITTEN_HOME"); ok && v != "" {
		dirs = append(dirs, v)
		labels = append(labels, "SMITTEN_HOME "+v)
	}
	exe := h.Executable
	if exe != "" {
		if r, err := filepath.EvalSymlinks(exe); err == nil {
			exe = r
		}
		d := filepath.Dir(exe)
		dirs = append(dirs, d)
		labels = append(labels, "the folder beside the binary "+d)
	}
	return
}

// FindItem looks for a themes, fonts or assets folder: SMITTEN_HOME, beside the binary, then
// (dev build only) internal. It returns the folder, or "" and every place it looked.
func (h Home) FindItem(name string) (string, []string) {
	dirs, labels := h.Dirs()
	var looked []string
	for i, d := range dirs {
		p := filepath.Join(d, name)
		looked = append(looked, labels[i]+" ("+p+")")
		if isDir(p) {
			return p, looked
		}
	}
	if root := devpath.Root(); root != "" {
		p := filepath.Join(root, "internal", name)
		looked = append(looked, "the dev build's internal ("+p+")")
		if isDir(p) {
			return p, looked
		}
	}
	if name == "themes" {
		p, label := h.embeddedThemes()
		looked = append(looked, label)
		return p, looked
	}
	return "", looked
}

// embeddedThemes writes the themes bundled in the binary to the user cache folder, or to the temp
// folder when it cannot. It returns the folder ("" when neither works) and a label for the list of
// places looked.
func (h Home) embeddedThemes() (string, string) {
	root, err := os.UserCacheDir()
	p := ""
	if err == nil {
		p, err = themes.Extract(root)
	}
	if err != nil && h.Temp != "" {
		first := err
		if root, err = ownDir(h.Temp); err == nil {
			p, err = themes.Extract(root)
		}
		if err != nil {
			err = fmt.Errorf("%v; %w", first, err)
		}
	}
	if err != nil {
		return "", "the themes bundled in the binary (" + err.Error() + ")"
	}
	return p, "the themes bundled in the binary (" + p + ")"
}

// ownDir is a folder in temp that only this user can open, made when it is not there. Other people may
// write in a temp folder, so one they could have filled is refused.
func ownDir(temp string) (string, error) {
	d := filepath.Join(temp, fmt.Sprintf("smitten-cache-%d", os.Getuid()))
	if err := os.Mkdir(d, 0o700); err != nil && !os.IsExist(err) {
		return "", err
	}
	st, err := os.Lstat(d)
	if err != nil {
		return "", err
	}
	if !st.IsDir() || (runtime.GOOS != "windows" && st.Mode().Perm() != 0o700) { // on Windows the temp folder is the user's own
		return "", fmt.Errorf("%s is open to other people", d)
	}
	return d, nil
}

// FontDirs are the folders Typst reads fonts from, in the order they win when two hold a family of
// one name: the workspace's own fonts folder (left out when ws is ""), the user's, then one in the
// download. A folder that is not there is left out. Typst looks in them before the fonts of the computer.
func (h Home) FontDirs(ws string) []string {
	dirs := []string{h.Fonts}
	if ws != "" {
		dirs = []string{filepath.Join(ws, WorkspaceFonts), h.Fonts}
	}
	download, _ := h.FindItem("fonts")
	var out []string
	for _, d := range append(dirs, download) {
		if d == "" || !isDir(d) {
			continue
		}
		if a, err := filepath.Abs(d); err == nil { // Typst runs in another folder
			d = a
		}
		out = append(out, d)
	}
	return out
}

// WorkspaceFonts is the folder of a workspace's own font files. No key renames it.
const WorkspaceFonts = "fonts"

// FontArgs are Typst's arguments for the folders FontDirs gives.
func FontArgs(dirs []string) []string {
	var out []string
	for _, d := range dirs {
		out = append(out, "--font-path", d)
	}
	return out
}

// FindProgram looks for pandoc or typst: SMITTEN_HOME, beside the binary, then PATH.
func (h Home) FindProgram(name string) (string, []string) {
	dirs, labels := h.Dirs()
	var looked []string
	for i, d := range dirs {
		p := filepath.Join(d, Exe(name))
		looked = append(looked, labels[i])
		if isFile(p) {
			return p, looked
		}
	}
	path := (cli.IO{Env: h.Env}).Getenv("PATH")
	looked = append(looked, "PATH ("+path+")")
	for _, d := range filepath.SplitList(path) {
		if d == "" {
			continue
		}
		p := filepath.Join(d, Exe(name))
		if isFile(p) {
			return p, looked
		}
	}
	return "", looked
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

var versionRe = regexp.MustCompile(`\d+(\.\d+)*`)

// ParseVersion reads the first run of digits and dots on the first line of --version output.
func ParseVersion(out string) string {
	line := out
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	return versionRe.FindString(line)
}

// Compare compares two dotted versions number by number: 3.1.11 is newer than 3.1.9, and a
// missing number counts as 0. It returns -1, 0 or 1.
func Compare(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(bs[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Info is what smitten knows about one program.
type Info struct {
	Name    string
	Path    string // "" when not found
	Version string
	Lowest  string
	Install string
	Looked  []string
}

// Inspect finds a program and reads its version. It never fails: a missing or older program
// shows in the result.
func Inspect(h Home, name string) Info {
	info := Info{Name: name}
	if specs, err := Specs(); err == nil {
		info.Lowest, info.Install = specs[name].Version, specs[name].Install
	}
	info.Path, info.Looked = h.FindProgram(name)
	if info.Path == "" {
		return info
	}
	out, _, err := RunWithin(min(RunLimit, time.Minute), info.Path, []string{"--version"}, "", h.Env, nil)
	if err == nil {
		info.Version = ParseVersion(string(out))
	}
	return info
}

// Old reports whether the program is older than the lowest version in tools.json. A lowest
// version that is not a number yet ("to fill") accepts any version.
func (i Info) Old() bool {
	if i.Lowest == "" || !versionRe.MatchString(i.Lowest) || !isNumeric(i.Lowest) {
		return false
	}
	return i.Version == "" || Compare(i.Version, i.Lowest) < 0
}

func isNumeric(s string) bool { return versionRe.FindString(s) == s }

// Problem returns the message for a missing or too old program, or "" when it is fine.
// It names the program, the lowest version smitten accepts and how to install it.
func (i Info) Problem() string {
	switch {
	case i.Path == "":
		return fmt.Sprintf("%s was not found. smitten needs %s, version %s or newer. To install it: %s. Looked in: %s.",
			i.Name, i.Name, i.Lowest, i.Install, strings.Join(i.Looked, "; "))
	case i.Old():
		have := i.Version
		if have == "" {
			have = "(version not readable)"
		}
		return fmt.Sprintf("%s %s is older than %s, the lowest version smitten accepts (%s). To install it: %s.",
			i.Name, have, i.Lowest, i.Path, i.Install)
	}
	return ""
}

// RunLimit is the longest smitten waits for one run of Typst or Pandoc. The largest documents take well
// under a minute, so a program that is still going after this is stuck. Tests lower it.
var RunLimit = 10 * time.Minute

// ErrTooLong is wrapped in the error of a program that was stopped at its limit.
var ErrTooLong = errors.New("it was stopped")

// Run starts a program with env as its whole environment and returns stdout and stderr.
// dir is the working folder ("" for the current one). It waits no longer than RunLimit.
func Run(path string, args []string, dir string, env []string, stdin []byte) (stdout, stderr []byte, err error) {
	return RunWithin(RunLimit, path, args, dir, env, stdin)
}

// RunWithin is Run with a limit of its own.
func RunWithin(limit time.Duration, path string, args []string, dir string, env []string, stdin []byte) (stdout, stderr []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	// A program that started another one leaves it holding the output, and Run would wait for that one too.
	cmd.WaitDelay = time.Second
	cmd.Dir = dir
	cmd.Env = env
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	if err = cmd.Run(); err != nil && ctx.Err() != nil {
		err = fmt.Errorf("%w, because it was still running after %s", ErrTooLong, limit)
	}
	return so.Bytes(), se.Bytes(), err
}
