package smitten

import (
	"regexp"
	"strings"
	"testing"
)

// A man page that links to a file names a file the reader cannot open. The binary carries the man
// pages and the skills, and nothing copies guides/reference/ into a workspace (DEVELOPING.md), so a page that
// says "see roles.md" sends the reader to a path that does not exist for them. The
// skills hold no markdown links, and TestSkillLinks checks that; this holds the same class out
// of the man pages, which no other test reads link by link.
func TestManPagesHoldNoMarkdownLinks(t *testing.T) {
	e := newEnv(t)
	link := regexp.MustCompile(`\[[^]]*\]\([^)]*\)`)
	var bad []string
	for _, topic := range topics() {
		_, out, _ := manText(e, topic)
		for _, m := range link.FindAllString(out, -1) {
			if strings.Contains(m, "](http") || strings.Contains(m, "](mailto:") {
				continue
			}
			bad = append(bad, topic+": "+m)
		}
	}
	if len(bad) > 0 {
		t.Errorf("man pages hold %d markdown link(s) to a file the reader cannot open: %s", len(bad), strings.Join(bad, "; "))
	}
}
