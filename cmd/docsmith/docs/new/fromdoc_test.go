package new

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func donor(t *testing.T) string {
	t.Helper()
	ws := workspace(t)
	if runOn2026(t, ws, "field-guide", "--as", "v1", "--title", `The "Field" Guide`) != 0 {
		t.Fatal("donor failed")
	}
	v1 := filepath.Join(ws, "documents", "field-guide", "v1")
	os.WriteFile(filepath.Join(v1, "manuscript.smith.json"), []byte("// kept\n{\n  \"title\": \"The \\\"Field\\\" Guide\",\n  \"date\": \"2020-05-05\"\n}\n"), 0o644)
	os.MkdirAll(filepath.Join(v1, "sections"), 0o755)
	os.WriteFile(filepath.Join(v1, "sections", "010-a.typ"), []byte("hello\n"), 0o644)
	os.MkdirAll(filepath.Join(v1, "reviews"), 0o755)
	os.WriteFile(filepath.Join(v1, "reviews", "r.md"), []byte("x"), 0o644)
	return ws
}

// --from <doc>/<version> starts a new doc as a copy of another doc's version: same files as a new
// draft copies, today's date, the donor's title unless --title is given.
func TestFromDocCopiesAnotherDocsVersion(t *testing.T) {
	ws := donor(t)
	if code, _, e := newDocRun(t, ws, "field-guide-2", "--as", "v1", "--from", "field-guide/v1"); code != 0 {
		t.Fatalf("exit %d: %s", code, e)
	}
	dst := filepath.Join(ws, "documents", "field-guide-2")
	if b, _ := os.ReadFile(filepath.Join(dst, "doc.smith.json")); !strings.Contains(string(b), `"current": "v1"`) {
		t.Errorf("doc.smith.json: %s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "v1", "sections", "010-a.typ")); string(b) != "hello\n" {
		t.Errorf("section not copied: %q", b)
	}
	if _, err := os.Stat(filepath.Join(dst, "v1", "reviews")); err == nil {
		t.Error("reviews/ was copied")
	}
	ms := manuscript(t, ws, "field-guide-2", "v1")
	if !strings.Contains(ms, `"date"`) || strings.Contains(ms, "2020-05-05") || !strings.Contains(ms, `"title": "The \"Field\" Guide"`) || !strings.Contains(ms, "// kept") {
		t.Errorf("manuscript: %s", ms)
	}
	if code, _, _ := newDocRun(t, ws, "field-guide-2", "--as", "v1", "--from", "field-guide/v1"); code != 1 {
		t.Errorf("an existing doc: exit %d", code)
	}
}

func TestFromDocTitleAndRefusals(t *testing.T) {
	ws := donor(t)
	if code, _, e := newDocRun(t, ws, "other", "--as", "v1", "--from", "field-guide/v1", "--title", `Say "hi" & bye`); code != 0 {
		t.Fatalf("exit %d: %s", code, e)
	}
	if ms := manuscript(t, ws, "other", "v1"); !strings.Contains(ms, `"title": "Say \"hi\" & bye"`) || !strings.Contains(ms, `"date"`) {
		t.Errorf("manuscript: %s", ms)
	}
	for name, args := range map[string][]string{
		"reserved name":   {"formats", "--as", "v1", "--from", "field-guide/v1"},
		"bad name":        {"Bad", "--as", "v1", "--from", "field-guide/v1"},
		"missing doc":     {"x", "--as", "v1", "--from", "nope/v1"},
		"missing version": {"x", "--as", "v1", "--from", "field-guide/v9"},
		"empty version":   {"x", "--as", "v1", "--from", "field-guide/"},
	} {
		code, _, _ := newDocRun(t, ws, args...)
		if code == 0 {
			t.Errorf("%s: exit 0", name)
		}
		if _, err := os.Stat(filepath.Join(ws, "documents", args[0])); err == nil {
			t.Errorf("%s: wrote a folder", name)
		}
	}
	// a draft of the same doc still refuses --title
	if code, _, _ := newDocRun(t, ws, "field-guide", "--as", "v2", "--from", "v1", "--title", "T"); code != 2 {
		t.Errorf("--title with --from <version>: exit %d", code)
	}
}
