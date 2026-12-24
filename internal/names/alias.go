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

// oldNames maps each built-in's name before it was renamed to its current name: before
// every built-in name started with smith-, and before reviewers and proofreaders became roles
// (smith-role-<type>-<name>). It is the one table behind every lookup: documents
// written with an old name keep working.
var oldNames = map[string]map[string]string{
	KindRoles: {
		"fact-check":               "smith-role-reviewer-fact-checker",
		"smith-fact-checker":       "smith-role-reviewer-fact-checker",
		"edit":                     "smith-role-proofreader-edit",
		"intake":                   "smith-role-proofreader-intake",
		"update":                   "smith-role-proofreader-update",
		"smith-proofreader-edit":   "smith-role-proofreader-edit",
		"smith-proofreader-intake": "smith-role-proofreader-intake",
		"smith-proofreader-update": "smith-role-proofreader-update",
	},
	KindThemes:  {"card": "smith-card", "default": "smith-default", "program": "smith-program"},
	KindHeaders: {"navigation": "smith-navigation"},
	KindFooters: {"navigation": "smith-navigation"},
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
