// Package defaults holds the built-in.smit.json (the root of the settings cascade) and
// tools.json (the lowest Pandoc and Typst versions smitten accepts). Both are embedded; a
// dev build reads the repo's copy directly, so edits apply without rebuilding.
package defaults

import (
	_ "embed"
	"os"
	"path/filepath"

	"smitten/internal/devpath"
)

//go:embed built-in.smit.json
var smittenJSON []byte

//go:embed tools.json
var toolsJSON []byte

// SmittenJSON returns the built-in.smit.json.
func SmittenJSON() []byte { return read("built-in.smit.json", smittenJSON) }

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
