package new

import (
	"os"
	"path/filepath"
	"testing"
)

// about is the text of a doc's ABOUT.md, or "" when there is none.
func about(t *testing.T, ws, doc string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ws, "documents", doc, "ABOUT.md"))
	if err != nil {
		return ""
	}
	return string(b)
}

const aboutStub = "# About this document\n\n" +
	"## Who reads it\n\n<!-- A line or two: who it is for, and what they need from it. -->\n\n" +
	"## How they read it\n\n<!-- Printed, on a phone, on a screen in a meeting. -->\n\n" +
	"## Author's choices\n\n<!-- A line with its date for each choice that should stay, such as a word never to use. -->\n"

// A new doc carries an ABOUT.md holding the three headings a person can read without a guide,
// left for the author to fill in. A doc that already has one keeps it: the file
// is the author's, and a new version is not a licence to overwrite it.
func TestNewDocWritesAbout(t *testing.T) {
	ws := workspace(t)
	if runOn2026(t, ws, "guide", "--as", "v1") != 0 {
		t.Fatal("new doc failed")
	}
	if got := about(t, ws, "guide"); got != aboutStub {
		t.Errorf("a new doc's ABOUT.md is not the stub:\n%q", got)
	}

	// A second version of the doc leaves the person's ABOUT.md alone.
	mine := "# About this document\n\nguide\n\n## Who reads it\nMine, and not to be touched.\n"
	if err := os.WriteFile(filepath.Join(ws, "documents", "guide", "ABOUT.md"), []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}
	if runOn2026(t, ws, "guide", "--from", "v1", "--as", "v2") != 0 {
		t.Fatal("copy failed")
	}
	if again := about(t, ws, "guide"); again != mine {
		t.Errorf("a new version overwrote ABOUT.md:\n%q", again)
	}
}

// A doc copied from another doc's version is a new doc, so it gets its own stub. The donor's
// ABOUT.md is not copied: its Author's choices are the donor's decisions, not this doc's.
func TestCopyFromDocWritesItsOwnAbout(t *testing.T) {
	ws := workspace(t)
	if runOn2026(t, ws, "guide", "--as", "v1") != 0 {
		t.Fatal("new doc failed")
	}
	if runOn2026(t, ws, "other", "--from", "guide/v1", "--as", "v1") != 0 {
		t.Fatal("copy from another doc failed")
	}
	if got := about(t, ws, "other"); got != aboutStub {
		t.Errorf("a doc copied from another has no stub of its own:\n%q", got)
	}
}
