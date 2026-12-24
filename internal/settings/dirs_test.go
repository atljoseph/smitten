package settings

import (
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/rules"
)

func wsWith(t *testing.T, workspaceJSON string) string {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "work.smith.json"), workspaceJSON)
	return ws
}

// srcDir moves the docs: ListDocs reads the configured folder and no other.
func TestSrcDirIsHonouredByListDocs(t *testing.T) {
	ws := wsWith(t, `{"srcDir": "docs-here"}`)
	write(t, filepath.Join(ws, "docs-here", "a", "doc.smith.json"), "{}")
	write(t, filepath.Join(ws, "documents", "not-listed", "doc.smith.json"), "{}")
	if got := ListDocs(ws); len(got) != 1 || got[0] != "a" {
		t.Fatalf("ListDocs: %v", got)
	}
	if got, want := DocDir(ws, "a"), filepath.Join(ws, "docs-here", "a"); got != want {
		t.Errorf("DocDir %s, want %s", got, want)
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
	if want := (Dirs{"s", "o", "r", "t", "feedback"}); d != want {
		t.Errorf("%+v", d)
	}
}

func TestDirKeysThatAreNotAWorkspacePathAreBadOption(t *testing.T) {
	abs := filepath.ToSlash(t.TempDir())
	for name, body := range map[string]string{
		"absolute srcDir":      `{"srcDir": "` + abs + `"}`,
		"leaves the workspace": `{"rolesDir": "../elsewhere"}`,
		"leaves by a detour":   `{"rolesDir": "a/../../x"}`,
		"the workspace itself": `{"srcDir": "."}`,
		"empty":                `{"srcDir": ""}`,
		"same as feedback":     `{"srcDir": "feedback"}`,
		"same folder twice":    `{"srcDir": "pool", "outDir": "pool"}`,
		"same by letter case":  `{"srcDir": "Exports"}`,
		"same as the default":  `{"srcDir": "exports"}`,
		"outDir is a dir key":  `{"outDir": "documents"}`,
	} {
		ws := wsWith(t, body)
		_, fs := Read(filepath.Join(ws, "work.smith.json"), Workspace, "w")
		if len(fs) == 0 || fs[0].Rule != rules.BadOption {
			t.Errorf("%s: %+v", name, fs)
		}
	}
	ws := wsWith(t, `{"srcDir": "a", "outDir": "~/pubs", "rolesDir": "c"}`)
	if _, fs := Read(filepath.Join(ws, "work.smith.json"), Workspace, "w"); len(fs) != 0 {
		t.Errorf("a good set: %+v", fs)
	}
}

func TestFeedbackKeyIsUnknownField(t *testing.T) {
	ws := wsWith(t, `{"feedbackDir": "docsmith-feedback"}`)
	_, fs := Read(filepath.Join(ws, "work.smith.json"), Workspace, "w")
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
	write(t, filepath.Join(ws, "reading-list", "doc.smith.json"), "{}")
	write(t, filepath.Join(ws, "documents", "fine", "doc.smith.json"), "{}")
	if got := StrayDocs(ws); len(got) != 1 || got[0] != "reading-list" {
		t.Fatalf("%v", got)
	}
}
