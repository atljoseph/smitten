// Package review holds the shared review frame that vet puts at the top of every prompt.
package review

import (
	_ "embed"
	"strings"
)

//go:embed frame.md
var frame string

// Frame is the frame text, without its final newline.
func Frame() string { return strings.TrimRight(frame, "\n") }
