package manual

import (
	_ "embed"
	"strings"
)

// firstRun is the first-run guide, printed in two places: by `smitten install deps` after the
// tool report, where setup lives with the installer, and by `smitten start-here` in place of the
// command tree while no workspace is found, so a person who never runs install deps still meets
// the steps. It was Joseph's setup skill, folded in so a new person meets the steps where the
// programs are checked. The text is his; the links to the dev docs became plain command names
// because this prints to a terminal, not a folder of markdown files.
//
//go:embed first-run.md
var firstRun string

// Setup is the guide to setting up a computer, which smitten man show setup prints.
//
//go:embed setup.md
var Setup string

// FirstRun is the first-run guide text, without a trailing newline.
func FirstRun() string {
	return strings.TrimRight(firstRun, "\n")
}
