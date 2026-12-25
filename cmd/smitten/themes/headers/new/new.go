// Package new is the themes headers new command.
package new

import (
	"smitten/internal/cli"
	"smitten/internal/pagetext"
	"smitten/internal/templatenew"
)

// Flags is the flag table.
var Flags = templatenew.Flags(pagetext.Headers)

// Run writes headers.<name> into the workspace's work.smit.json.
func Run(args []string, c cli.IO) int { return templatenew.Run(pagetext.Headers, args, c) }
