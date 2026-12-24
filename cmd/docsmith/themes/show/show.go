// Package show is the themes show command.
package show

import (
	"docsmith/internal/catalog"
	"docsmith/internal/cli"
	"docsmith/starters"
)

// Flags is the flag table.
var Flags = catalog.ShowFlags

// Run prints each themes item named in full, by tier, with the docs that use it.
func Run(args []string, c cli.IO) int {
	return catalog.RunShow("themes show", starters.Themes, args, c)
}
