package new

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/cli"
	"docsmith/internal/testutil"
)

// runOn2026 is newDocRun with SOURCE_DATE_EPOCH set to 2026-01-01 (UTC), so the stamp is known.
func runOn2026(t *testing.T, ws string, args ...string) int {
	t.Helper()
	var so, se bytes.Buffer
	env := append(testutil.Env(t, testutil.Home(t)), "SOURCE_DATE_EPOCH=1767225600")
	c := cli.IO{Stdout: &so, Stderr: &se, Env: env, WorkDir: t.TempDir()}
	code := Run(append(args, "--workspace", ws, "--config", testutil.Config(t)), c)
	if code != 0 {
		t.Logf("stderr: %s", se.String())
	}
	return code
}

func manuscript(t *testing.T, ws, doc, ver string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(ws, "documents", doc, ver, "manuscript.smith.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A new doc and a copy are stamped with today's date, so the key is visible and a person
// updates it at release; a copy replaces the date it carried and keeps its other keys.
func TestNewDocStampsTheDate(t *testing.T) {
	ws := workspace(t)
	if runOn2026(t, ws, "guide", "--as", "v1") != 0 {
		t.Fatal("new doc failed")
	}
	if got := manuscript(t, ws, "guide", "v1"); !strings.Contains(got, `"date": "2026-01-01"`) {
		t.Errorf("new doc: no date stamp in %s", got)
	}
	// an older release date in v1, and a comment that must survive the copy
	v1 := filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json")
	os.WriteFile(v1, []byte("// kept\n{\n  \"title\": \"G\",\n  \"date\": \"2020-05-05\"\n}\n"), 0o644)
	if runOn2026(t, ws, "guide", "--from", "v1", "--as", "v2") != 0 {
		t.Fatal("copy failed")
	}
	got := manuscript(t, ws, "guide", "v2")
	if !strings.Contains(got, `"date": "2026-01-01"`) || strings.Contains(got, "2020-05-05") || !strings.Contains(got, "// kept") || !strings.Contains(got, `"title": "G"`) {
		t.Errorf("copy with a date: %s", got)
	}
	// a copy of a manuscript with no date gets the key
	os.WriteFile(v1, []byte("{\"title\":\"G\"}\n"), 0o644)
	if runOn2026(t, ws, "guide", "--from", "v1", "--as", "v3") != 0 {
		t.Fatal("copy failed")
	}
	if got := manuscript(t, ws, "guide", "v3"); !strings.Contains(got, `"date": "2026-01-01"`) || !strings.Contains(got, `"title":"G"`) {
		t.Errorf("copy without a date: %s", got)
	}
}
