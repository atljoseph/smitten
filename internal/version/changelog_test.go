package version

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// CHANGELOG.md starts with an entry for the version in VERSION, so a new number never goes out
// without a word on what changed.
func TestChangelogStartsWithThisVersion(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^## (\S+)`).FindSubmatch(b)
	if m == nil || string(m[1]) != String() {
		t.Errorf("the first entry of CHANGELOG.md is %q, want %s: add what changed in this version", m, String())
	}
}
