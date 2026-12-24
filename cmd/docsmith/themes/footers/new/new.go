// Package new is the themes footers new command.
package new

import (
	"docsmith/internal/cli"
	"docsmith/internal/pagetext"
	"docsmith/internal/templatenew"
)

// Flags is the flag table.
var Flags = templatenew.Flags

// Run writes footers.<name> into the workspace's work.smith.json.
func Run(args []string, c cli.IO) int { return templatenew.Run(pagetext.Footers, args, c) }
