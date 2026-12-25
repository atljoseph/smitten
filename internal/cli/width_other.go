//go:build !darwin && !linux

package cli

import "os"

// TerminalWidth is 0, not known, on this system: a list then prints its text in full.
func TerminalWidth(*os.File) int { return 0 }
