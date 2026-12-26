package settings

import (
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/rules"
)

func wsWith(t *testing.T, workspaceJSON string) string {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "work.smit.json"), workspaceJSON)
	return ws
}

// srcDir moves the docs: ListDocs reads the configured folder and no other.
func TestSrcDirIsHonouredByListDocs(t *testing.T) {
	ws := wsWith(t, `{"srcDir": "docs-here"}`)
	write(t, filepath.Join(ws, "docs-here", "a", "doc.smit.json"), "{}")
	write(t, filepath.Join(ws, "documents", "not-listed", "doc.smit.json"), "{}")
	if got := ListDocs(ws); len(got) != 1 || got[0] != "a" {
		t.Fatalf("ListDocs: %v", got)
	}
	if got, want := DocDir(ws, "a"), filepath.Join(ws, "docs-here", "a"); got != want {
		t.Errorf("DocDir %s, want %s", got, want)
	}
}

// srcDir "." puts the docs at the top of the workspace, beside exports/: they are found, none is
// stray, and an export can go to exports/ but not into a doc.
func TestSrcDirCanBeTheWorkspaceItself(t *testing.T) {
	for _, dot := range []string{".", "./"} {
		ws := wsWith(t, `{"srcDir": "`+dot+`"}`)
		write(t, filepath.Join(ws, "a", "doc.smit.json"), "{}")
		write(t, filepath.Join(ws, "exports", "a", "v1", "a.pdf"), "")
		if _, fs := Read(filepath.Join(ws, "work.smit.json"), Workspace, "w"); len(fs) != 0 {
			t.Errorf("%q: %+v", dot, fs)
		}
		if got := ListDocs(ws); len(got) != 1 || got[0] != "a" {
			t.Errorf("%q: ListDocs %v", dot, got)
		}
		if got := StrayDocs(ws); len(got) != 0 {
			t.Errorf("%q: StrayDocs %v", dot, got)
		}
		for p, bad := range map[string]bool{"": true, "a": true, "A/v1": true, "roles/x": true, "exports": false, "../elsewhere": false} {
			if got := OutDirProblem(ws, filepath.Join(ws, filepath.FromSlash(p))) != ""; got != bad {
				t.Errorf("%q: export to %q: problem %v, want %v", dot, p, got, bad)
			}
		}
	}
}

func TestFeedbackFolderIsFixed(t *testing.T) {
	if DefaultDirs.Feedback != "feedback" || LoadDirs(wsWith(t, `{}`)).Feedback != "feedback" {
		t.Errorf("default feedback dir: %q", DefaultDirs.Feedback)
	}
}

func TestDirsDefaultsWhenTheFileSetsNone(t *testing.T) {
	if got := LoadDirs(wsWith(t, `{}`)); got != DefaultDirs {
		t.Errorf("%+v", got)
	}
	d := LoadDirs(wsWith(t, `{"srcDir":"s","outDir":"o","rolesDir":"r","themesDir":"t"}`))
	if want := (Dirs{"s", "o", "r", "t", "feedback", "fonts"}); d != want {
		t.Errorf("%+v", d)
	}
}

func TestDirKeysThatAreNotAWorkspacePathAreBadOption(t *testing.T) {
	abs := filepath.ToSlash(t.TempDir())
	for name, body := range map[string]string{
		"absolute srcDir":      `{"srcDir": "` + abs + `"}`,
		"leaves the workspace": `{"rolesDir": "../elsewhere"}`,
		"leaves by a detour":   `{"rolesDir": "a/../../x"}`,
		"the workspace itself": `{"rolesDir": "."}`,
		"exports at the top":   `{"srcDir": ".", "outDir": "."}`,
		"empty":                `{"srcDir": ""}`,
		"same as feedback":     `{"srcDir": "feedback"}`,
		"same folder twice":    `{"srcDir": "pool", "outDir": "pool"}`,
		"same by letter case":  `{"srcDir": "Exports"}`,
		"same as the default":  `{"srcDir": "exports"}`,
		"outDir is a dir key":  `{"outDir": "documents"}`,
	} {
		ws := wsWith(t, body)
		_, fs := Read(filepath.Join(ws, "work.smit.json"), Workspace, "w")
		if len(fs) == 0 || fs[0].Rule != rules.BadOption {
			t.Errorf("%s: %+v", name, fs)
		}
	}
	ws := wsWith(t, `{"srcDir": "a", "outDir": "~/pubs", "rolesDir": "c"}`)
	if _, fs := Read(filepath.Join(ws, "work.smit.json"), Workspace, "w"); len(fs) != 0 {
		t.Errorf("a good set: %+v", fs)
	}
}

func TestFeedbackKeyIsUnknownField(t *testing.T) {
	ws := wsWith(t, `{"feedbackDir": "smitten-feedback"}`)
	_, fs := Read(filepath.Join(ws, "work.smit.json"), Workspace, "w")
	if len(fs) == 0 || fs[0].Rule != rules.UnknownField || !strings.Contains(fs[0].Message, "feedbackDir") {
		t.Errorf("%+v", fs)
	}
	if got := LoadDirs(ws).Feedback; got != "feedback" {
		t.Errorf("feedback folder: %q", got)
	}
	if got := Join(ws, LoadDirs(ws).Feedback); got != filepath.Join(ws, "feedback") {
		t.Errorf("feedback path: %q", got)
	}
}

func TestDirKeysAreUnknownFieldBelowTheWorkspace(t *testing.T) {
	for _, level := range []Level{User, Doc, Manuscript} {
		for _, k := range []string{"srcDir", "rolesDir", "feedbackDir"} {
			_, fs := ReadBytes([]byte(`{"`+k+`": "x"}`), level, "f", "")
			if len(fs) == 0 || fs[0].Rule != rules.UnknownField || !strings.Contains(fs[0].Message, k) {
				t.Errorf("%s at %s: %+v", k, level, fs)
			}
		}
	}
}

func TestStrayDocsAreTheTopLevelFoldersWithTheDocMarker(t *testing.T) {
	ws := wsWith(t, `{}`)
	write(t, filepath.Join(ws, "reading-list", "doc.smit.json"), "{}")
	write(t, filepath.Join(ws, "documents", "fine", "doc.smit.json"), "{}")
	if got := StrayDocs(ws); len(got) != 1 || got[0] != "reading-list" {
		t.Fatalf("%v", got)
	}
}
