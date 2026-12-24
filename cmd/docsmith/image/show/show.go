// Package show is the image show command.
package show

import (
	"docsmith/internal/cli"
	"docsmith/internal/imageedit"
)

// Flags is the flag table.
var Flags = imageedit.ShowFlags

// Run is image show.
func Run(args []string, c cli.IO) int { return imageedit.RunShow(args, c) }
