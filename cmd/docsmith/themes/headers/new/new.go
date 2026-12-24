// Package new is the themes headers new command.
package new

import (
	"docsmith/internal/cli"
	"docsmith/internal/pagetext"
	"docsmith/internal/templatenew"
)

// Flags is the flag table.
var Flags = templatenew.Flags

// Run writes headers.<name> into the workspace's work.smith.json.
func Run(args []string, c cli.IO) int { return templatenew.Run(pagetext.Headers, args, c) }
