// Package show is the roles show command.
package show

import (
	"smitten/internal/catalog"
	"smitten/internal/cli"
	"smitten/starters"
)

// Flags is the flag table.
var Flags = catalog.ShowFlags

// Run prints each role named in full, by tier, with the docs that use it.
func Run(args []string, c cli.IO) int {
	return catalog.RunShow("roles show", starters.Roles, args, c)
}
