// Package remove is the image remove command.
package remove

import (
	"smitten/internal/cli"
	"smitten/internal/imageedit"
)

// Flags is the flag table.
var Flags = imageedit.RemoveFlags

// Run is image remove.
func Run(args []string, c cli.IO) int { return imageedit.RunRemove(args, c) }
