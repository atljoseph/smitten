// Package cli holds the small types every command shares, so no command imports another.
package cli

import (
	"flag"
	"fmt"
	"io"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// IO is what every command's Run takes. Env is a list of KEY=value strings; commands and
// the tools package read PATH and SOURCE_DATE_EPOCH from it, never from os.Getenv, so an
// in-memory test can set them for one call. The folder fields are filled by main only, so a
// test can set each one: no other package calls os.Getwd, os.TempDir, os.UserHomeDir,
// os.UserConfigDir or os.Executable.
type IO struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	Env    []string

	WorkDir    string // the working folder
	TempDir    string // the operating system's temp folder
	HomeDir    string // the user's home folder, for ~
	ConfigDir  string // the user's config folder
	Executable string // the path of the running binary

	Width int // how many characters fit on a line of the terminal; 0 when stdout is none, and then no list cuts its text
}

// Flag is one command flag: its name, type ("string" or "bool"), default and help text. A
// command's entry in the table holds its flags, and the command builds its FlagSet from them.
type Flag struct {
	Name    string
	Type    string
	Default string
	Text    string
}

// NewFlagSet builds a FlagSet from a command's flag table.
func NewFlagSet(name string, flags []Flag) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for _, f := range flags {
		if f.Type == "bool" {
			fs.Bool(f.Name, f.Default == "true", f.Text)
		} else {
			fs.String(f.Name, f.Default, f.Text)
		}
	}
	return fs
}

// Getenv returns the value of key in Env, or "" when it is not there. The last entry wins.
func (c IO) Getenv(key string) string {
	v, _ := c.Lookup(key)
	return v
}

// Lookup is Getenv with a found flag.
func (c IO) Lookup(key string) (string, bool) {
	val, found := "", false
	prefix := key + "="
	for _, kv := range c.Env {
		if strings.HasPrefix(kv, prefix) || (runtime.GOOS == "windows" && len(kv) >= len(prefix) && strings.EqualFold(kv[:len(prefix)], prefix)) {
			val, found = kv[len(prefix):], true
		}
	}
	return val, found
}

// Errf writes one line to stderr.
func (c IO) Errf(format string, a ...any) {
	fmt.Fprintf(c.Stderr, format+"\n", a...)
}

// Outf writes one line to stdout.
func (c IO) Outf(format string, a ...any) {
	fmt.Fprintf(c.Stdout, format+"\n", a...)
}

// Parse reads flags in any position, which Go's flag package alone does not: it returns the
// positional arguments left over. A flag that takes a value may be written --name value or
// --name=value. "--" ends flag reading.
func Parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if len(a) < 2 || a[0] != '-' {
			pos = append(pos, a)
			continue
		}
		flags = append(flags, a)
		name := strings.TrimLeft(a, "-")
		if strings.Contains(name, "=") {
			continue
		}
		f := fs.Lookup(name)
		if f == nil {
			continue // Parse below reports it
		}
		if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bf.IsBoolFlag() {
			continue
		}
		if i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	if err := fs.Parse(flags); err != nil {
		return nil, err
	}
	return pos, nil
}

// Today is the local date as YYYY-MM-DD, or the UTC date of SOURCE_DATE_EPOCH when it is set.
// ok is false when SOURCE_DATE_EPOCH is set but is not a whole number of seconds: the local
// date comes back and the caller says so.
func (c IO) Today() (date string, ok bool) {
	if v := c.Getenv("SOURCE_DATE_EPOCH"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			return time.Unix(n, 0).UTC().Format("2006-01-02"), true
		}
		return time.Now().Format("2006-01-02"), false
	}
	return time.Now().Format("2006-01-02"), true
}
