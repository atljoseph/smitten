// Package list is the image list command.
package list

import (
	"smitten/internal/assetlist"
	"smitten/internal/cli"
)

// Flags is the flag table.
var Flags = assetlist.Flags

// Run lists the pictures.
func Run(args []string, c cli.IO) int { return assetlist.RunImages(args, c) }
