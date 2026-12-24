//go:build dev

// Package devpath answers where the repo root is, but only in a dev build
// (go build -tags dev); a release build has no such folder and answers "".
package devpath

import (
	"path/filepath"
	"runtime"
)

// Root is the absolute path of the repo root, found from this file's own path.
func Root() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}
