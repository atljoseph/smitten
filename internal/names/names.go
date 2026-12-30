// Package names holds the naming rules for docs, versions and reviewers, so every
// command refuses the same names.
package names

import (
	"regexp"
	"strings"
)

var (
	nameRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	labelRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

// ValidName is true for lowercase letters, digits and hyphens, starting with a letter or digit:
// the rule for a doc and a reviewer, so it is a safe file name everywhere.
func ValidName(s string) bool { return nameRe.MatchString(s) }

// ValidLabel is true for letters, digits, dot, dash and underscore, starting with a letter or
// digit and not ending in a dot, so `..` is refused.
func ValidLabel(s string) bool { return labelRe.MatchString(s) && !strings.HasSuffix(s, ".") }

// WindowsDevice is true for a name Windows keeps for devices (con, prn, aux, nul, com1 to com9,
// lpt1 to lpt9), in any letter case and with any extension.
func WindowsDevice(s string) bool {
	base := strings.ToLower(s)
	if i := strings.Index(base, "."); i >= 0 {
		base = base[:i]
	}
	switch base {
	case "con", "prn", "aux", "nul":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "com") || strings.HasPrefix(base, "lpt")) {
		return base[3] >= '1' && base[3] <= '9'
	}
	return false
}

// ReservedLabels are the names a doc folder holds or will hold, lowercase.
var ReservedLabels = []string{"sources", "roles", "ABOUT.md", "changelog.md", "doc.smit.json"}

// ReservedDocs are the names a doc may not take, because a command reads the word after its own
// name as a verb: vet rules, export formats, and config list, show, set and man.
var ReservedDocs = []string{"list", "show", "set", "man", "rules", "formats"}

// In reports whether s is in list, ignoring letter case.
func In(s string, list []string) bool {
	for _, x := range list {
		if strings.EqualFold(s, x) {
			return true
		}
	}
	return false
}

var nonName = regexp.MustCompile(`[^a-z0-9]+`)

// SourceName turns a source file's base name into the name the doc and the copy in sources/
// take: the name without its extension, lowercased, anything but letters and digits turned
// into one hyphen, leading and trailing hyphens cut. When nothing is left, or what is left is a
// name docs new refuses for a doc (a device name, or one in reserved), it is "source". So
// "Guide (2019).pdf" gives "guide-2019".
func SourceName(base string, reserved []string) string {
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	n := strings.Trim(nonName.ReplaceAllString(strings.ToLower(base), "-"), "-")
	if n == "" || !ValidName(n) || WindowsDevice(n) || In(n, reserved) {
		return "source"
	}
	return n
}
