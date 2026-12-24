// Package defaults holds the built-in.smith.json (the root of the settings cascade) and
// tools.json (the lowest Pandoc and Typst versions docsmith accepts). Both are embedded; a
// dev build reads the repo's copy directly, so edits apply without rebuilding.
package defaults

import (
	_ "embed"
	"os"
	"path/filepath"

	"docsmith/internal/devpath"
)

//go:embed built-in.smith.json
var docsmithJSON []byte

//go:embed tools.json
var toolsJSON []byte

// DocsmithJSON returns the built-in.smith.json.
func DocsmithJSON() []byte { return read("built-in.smith.json", docsmithJSON) }

// ToolsJSON returns tools.json.
func ToolsJSON() []byte { return read("tools.json", toolsJSON) }

func read(name string, embedded []byte) []byte {
	if root := devpath.Root(); root != "" {
		if b, err := os.ReadFile(filepath.Join(root, "internal", "defaults", name)); err == nil {
			return b
		}
	}
	return embedded
}
