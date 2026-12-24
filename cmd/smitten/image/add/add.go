// Package add is the image add command.
package add

import (
	"smitten/internal/cli"
	"smitten/internal/imageedit"
)

// Flags is the flag table.
var Flags = imageedit.AddFlags

// Run is image add.
func Run(args []string, c cli.IO) int { return imageedit.RunAdd(args, c) }
