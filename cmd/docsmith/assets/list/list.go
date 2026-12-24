// Package list is the assets list command.
package list

import (
	"docsmith/internal/assetlist"
	"docsmith/internal/cli"
)

// Flags is the flag table.
var Flags = assetlist.Flags

// Run lists the assets folders by tier.
func Run(args []string, c cli.IO) int { return assetlist.RunAssets(args, c) }
