package names

import (
	"fmt"
	"io"
	"sync"
)

// The kinds of built-in a name can be looked up in. They are the folder names the pool, the
// themes and the page templates already use.
const (
	KindRoles   = "roles"
	KindThemes  = "themes"
	KindHeaders = "headers"
	KindFooters = "footers"
)

// oldNames maps each name a built-in had before to its current name. The built-ins had plain
// names first, then smith- names, then smith-role-<type>-<name> for the roles; now every one
// starts with smit-, and a role is smit-<type>-<name>. It is the one table behind every lookup:
// documents written with an old name keep working.
var oldNames = map[string]map[string]string{
	KindRoles: {
		"fact-check":                           "smit-reviewer-fact-checker",
		"smith-fact-checker":                   "smit-reviewer-fact-checker",
		"smith-role-reviewer-fact-checker":     "smit-reviewer-fact-checker",
		"edit":                                 "smit-proofreader-edit",
		"smith-proofreader-edit":               "smit-proofreader-edit",
		"smith-role-proofreader-edit":          "smit-proofreader-edit",
		"intake":                               "smit-proofreader-intake",
		"smith-proofreader-intake":             "smit-proofreader-intake",
		"smith-role-proofreader-intake":        "smit-proofreader-intake",
		"update":                               "smit-proofreader-update",
		"smith-proofreader-update":             "smit-proofreader-update",
		"smith-role-proofreader-update":        "smit-proofreader-update",
		"smith-role-iterator-plain-spoken":     "smit-iterator-plain-spoken",
		"smith-role-iterator-strunk-and-white": "smit-iterator-strunk-and-white",
	},
	KindThemes: {
		"card": "smit-card", "default": "smit-default", "program": "smit-program",
		"smith-card": "smit-card", "smith-default": "smit-default", "smith-program": "smit-program",
	},
	KindHeaders: {"navigation": "smit-header-nav", "smith-navigation": "smit-header-nav", "smit-navigation": "smit-header-nav"},
	KindFooters: {"navigation": "smit-footer-nav", "smith-navigation": "smit-footer-nav", "smit-navigation": "smit-footer-nav"},
}

var notice struct {
	mu   sync.Mutex
	w    io.Writer
	seen map[string]bool
}

// StartRun sets where the alias notices of one command run go (its stderr) and forgets the names
// already noted, so each old name is noted once per run.
func StartRun(w io.Writer) {
	notice.mu.Lock()
	defer notice.mu.Unlock()
	notice.w, notice.seen = w, map[string]bool{}
}

// Current is the built-in name an old name stands for, or name itself when it is not an old name.
// A caller asks only after it found no user item of that name, so a user's file or folder called
// like an old built-in wins. A name that was changed is noted on stderr, once per run.
func Current(kind, name string) string {
	to, ok := oldNames[kind][name]
	if !ok {
		return name
	}
	notice.mu.Lock()
	defer notice.mu.Unlock()
	if notice.w != nil && !notice.seen[name+" "+to] {
		notice.seen[name+" "+to] = true
		fmt.Fprintf(notice.w, "note: %q is now %q\n", name, to)
	}
	return to
}
