package export

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/testutil"
)

// watchedPDF exports chili-book of a copy of the sample workspace to a PDF, as export --watch
// does first, and returns the watcher, the section file to edit and the PDF's path.
func watchedPDF(t *testing.T) (w *watcher, sec, pdf string, stdout, stderr func() string) {
	t.Helper()
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	writeManuscript(t, ws, "= One\n\n#pagebreak()\n\n#include \"sections/live.typ\"\n")
	sec = filepath.Join(ws, "documents", "chili-book", "v1", "sections", "live.typ")
	writeSection(t, sec, "Two\n")
	c, so, se := ioFor(t, env)
	out := t.TempDir()
	s, e := newSession(c, options{workspace: ws, config: cfg, format: "pdf", out: out, watch: true})
	if e != nil {
		t.Fatal(e.msg)
	}
	w = s.newWatcher("chili-book", "")
	if code := s.exportDoc("chili-book", ""); code != 0 {
		t.Fatalf("first export: exit %d, stderr %q", code, se.String())
	}
	return w, sec, filepath.Join(out, "chili-book", "v1", "chili-book.pdf"), so.String, se.String
}

func writeSection(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A change to a section makes the poll rerun the export, rewrite the file and print one line.
func TestWatchReexportsWhenASectionChanges(t *testing.T) {
	w, sec, pdf, stdout, _ := watchedPDF(t)
	if w.poll() {
		t.Fatal("a poll with no change reran the export")
	}
	before := readFile(t, pdf)
	writeSection(t, sec, "Two changed\n\n#pagebreak()\n\nThree\n")
	if !w.poll() {
		t.Fatal("a changed section did not rerun the export")
	}
	if readFile(t, pdf) == before {
		t.Error("the PDF did not change")
	}
	if !strings.Contains(stdout(), "rebuilt chili-book v1: pdf") {
		t.Errorf("no rebuild line in stdout %q", stdout())
	}
	if w.poll() {
		t.Error("a second poll with no change reran the export")
	}
}

// A Typst error prints the error, keeps the last good PDF and the watch goes on.
func TestWatchKeepsLastGoodFilesAfterATypstError(t *testing.T) {
	w, sec, pdf, stdout, stderr := watchedPDF(t)
	good := readFile(t, pdf)
	writeSection(t, sec, "Two\n\n#nosuchfunction(1)\n")
	if !w.poll() {
		t.Fatal("a changed section did not rerun the export")
	}
	if readFile(t, pdf) != good {
		t.Error("the last good PDF changed after the error")
	}
	if !strings.Contains(stderr(), "nosuchfunction") {
		t.Errorf("no Typst error in stderr %q", stderr())
	}
	if strings.Contains(stdout(), "rebuilt") {
		t.Errorf("a failed rebuild printed a rebuilt line: %q", stdout())
	}
	writeSection(t, sec, "Two fixed\n")
	if !w.poll() || !strings.Contains(stdout(), "rebuilt chili-book v1: pdf") {
		t.Errorf("the watch did not recover: stdout %q", stdout())
	}
}

// --watch watches one doc: with none the command exits 2 and says so.
func TestWatchWithNoDocExits2(t *testing.T) {
	env, cfg := setup(t)
	c, so, se := ioFor(t, env)
	args := []string{"--watch", "--workspace", testutil.Workspace(), "--config", cfg, "--out", t.TempDir()}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // a run that wrongly starts to watch ends at once
	if code := run(ctx, args, c); code != 2 {
		t.Fatalf("exit %d, want 2; stderr %q", code, se.String())
	}
	if !strings.Contains(se.String(), "--watch needs one <doc>") || so.Len() != 0 {
		t.Errorf("stderr %q, stdout %q", se.String(), so.String())
	}
}
