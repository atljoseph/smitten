// Package list is the themes list command.
package list

import (
	"smitten/internal/catalog"
	"smitten/internal/cli"
	"smitten/starters"
)

// Flags is the flag table.
var Flags = catalog.Flags

// Run prints the built-in themes, and a workspace's own with --workspace or --all-workspaces.
func Run(args []string, c cli.IO) int {
	return catalog.Run("themes list", starters.Themes, args, c)
}
