// Package list is the qr list command.
package list

import (
	"smitten/internal/assetlist"
	"smitten/internal/cli"
)

// Flags is the flag table.
var Flags = assetlist.Flags

// Run lists the QR codes of the manuscripts.
func Run(args []string, c cli.IO) int { return assetlist.RunQR(args, c) }
