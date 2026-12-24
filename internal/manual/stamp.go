package manual

import (
	"strings"

	"docsmith/internal/version"
)

// VersionLine is the line under the title of every generated page and every man.
func VersionLine() string { return "docsmith " + version.String() }

// Stamp puts the version line directly under the title (the first line, "# Title"). A text that
// already has it is returned as it is, so a page and the man it holds can both be stamped.
func Stamp(text string) string {
	title, rest, ok := strings.Cut(text, "\n")
	if !ok || !strings.HasPrefix(title, "# ") {
		return text
	}
	if strings.HasPrefix(strings.TrimLeft(rest, "\n"), VersionLine()+"\n") {
		return text
	}
	return title + "\n\n" + VersionLine() + "\n" + rest
}
