// Package update is the image update command.
package update

import (
	"docsmith/internal/cli"
	"docsmith/internal/imageedit"
)

// Flags is the flag table.
var Flags = imageedit.UpdateFlags

// Run is image update.
func Run(args []string, c cli.IO) int { return imageedit.RunUpdate(args, c) }
