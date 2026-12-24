// Package version holds the version number, embedded at build.
package version

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed VERSION
var raw string

// String is the version, trimmed of whitespace.
func String() string { return strings.TrimSpace(raw) }

// BuildTime is the modification time of the running binary, in UTC: go install and go run write
// the binary when they build it. It reports false when the path or the time cannot be read.
func BuildTime(executable string) (time.Time, bool) {
	if executable == "" {
		return time.Time{}, false
	}
	if p, err := filepath.EvalSymlinks(executable); err == nil {
		executable = p
	}
	fi, err := os.Stat(executable)
	if err != nil {
		return time.Time{}, false
	}
	return fi.ModTime().UTC(), true
}
