package export

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"docsmith/internal/cli"
	"docsmith/internal/testutil"
)

// editManuscriptJSON rewrites chili-book's manuscript.smith.json through fn.
func editManuscriptJSON(t *testing.T, ws string, fn func(m map[string]any)) {
	t.Helper()
	editJSON(t, filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.smith.json"), fn)
}

// editJSON rewrites the JSON object in path through fn.
func editJSON(t *testing.T, path string, fn func(m map[string]any)) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	fn(m)
	if b, err = json.Marshal(m); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func ioFor(t *testing.T, env []string) (cli.IO, *bytes.Buffer, *bytes.Buffer) {
	var so, se bytes.Buffer
	return cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: env, WorkDir: wd(t), TempDir: t.TempDir()}, &so, &se
}

// A pdf-only doc: preview still writes the html, under <temp>/docsmith-preview/<doc>/<version>/,
// prints the file URL first and the path second, and leaves the folder in place on exit.
func TestPreviewWritesHTMLUnderTheStableTempFolderForAPDFOnlyDoc(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	pdfOnly := func(m map[string]any) { m["formats"] = map[string]any{"pdf": map[string]any{}} }
	editManuscriptJSON(t, ws, pdfOnly)
	editJSON(t, filepath.Join(ws, "work.smith.json"), pdfOnly) // the workspace lists html too
	c, so, se := ioFor(t, env)
	want := filepath.Join(c.TempDir, "docsmith-preview", "chili-book", "v1", "chili-book.html")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int)
	go func() {
		done <- runPreview(ctx, []string{"chili-book", "--watch", "--workspace", ws, "--config", cfg}, c)
	}()
	deadline := time.After(15 * time.Second)
	for {
		if _, err := os.Stat(want); err == nil {
			break
		}
		select {
		case code := <-done:
			t.Fatalf("preview ended with %d before writing html: %s", code, se.String())
		case <-deadline:
			t.Fatal("no html written")
		case <-time.After(50 * time.Millisecond):
		}
	}
	cancel()
	if code := <-done; code != 0 {
		t.Fatalf("exit %d, stderr %q", code, se.String())
	}
	lines := strings.Split(strings.TrimSpace(so.String()), "\n")
	if len(lines) != 2 || lines[0] != "file://"+want || lines[1] != want {
		t.Errorf("stdout %q, want the file URL then %s", lines, want)
	}
	if b, err := os.ReadFile(want); err != nil || !strings.Contains(string(b), "<html") {
		t.Errorf("html file not kept or not html: %v", err)
	}
}

// With no --watch, preview writes the html once, prints the URL and the path, and ends with 0
// while its context is still live.
func TestPreviewWithoutWatchBuildsOnceAndExits(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	c, so, se := ioFor(t, env)
	want := filepath.Join(c.TempDir, "docsmith-preview", "chili-book", "v1", "chili-book.html")
	done := make(chan int)
	go func() {
		done <- runPreview(context.Background(), []string{"chili-book", "--workspace", ws, "--config", cfg}, c)
	}()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("exit %d, stderr %q", code, se.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("preview with no --watch is still running")
	}
	lines := strings.Split(strings.TrimSpace(so.String()), "\n")
	if len(lines) != 2 || lines[0] != "file://"+want || lines[1] != want {
		t.Errorf("stdout %q, want the file URL then %s", lines, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Errorf("no html: %v", err)
	}
}

// A theme with no style.css cannot make html: exit 2, and the message names the PDF route. The
// theme is built here (only template.typ), so no shipped theme decides the test.
func TestPreviewOfAThemeWithNoStyleCSSExits2NamingExportWatch(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	bare := filepath.Join(home, "themes", "bare")
	if err := os.MkdirAll(bare, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bare, "template.typ"), []byte(readFile(t, filepath.Join(home, "themes", "smith-default", "template.typ"))), 0o644); err != nil {
		t.Fatal(err)
	}
	env, cfg := testutil.Env(t, home), testutil.Config(t)
	ws := copySample(t)
	editManuscriptJSON(t, ws, func(m map[string]any) { m["theme"] = "bare" })
	c, so, se := ioFor(t, env)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // a run that wrongly starts to watch ends at once
	if code := runPreview(ctx, []string{"chili-book", "--workspace", ws, "--config", cfg}, c); code != 2 {
		t.Fatalf("exit %d, want 2; stderr %q", code, se.String())
	}
	if !strings.Contains(se.String(), "export chili-book --watch") {
		t.Errorf("stderr %q does not name export chili-book --watch", se.String())
	}
	if so.Len() != 0 {
		t.Errorf("stdout %q, want empty", so.String())
	}
}

func TestPreviewHasNoPortFlag(t *testing.T) {
	if _, err := cli.Parse(cli.NewFlagSet("preview", PreviewFlags), []string{"chili-book", "--port", "0"}); err == nil {
		t.Error("--port is still a known flag")
	}
}

func TestPreviewBadArgumentsExit2(t *testing.T) {
	env, cfg := setup(t)
	for name, args := range map[string][]string{
		"no doc":   {},
		"port":     {"chili-book", "--port", "0"},
		"too many": {"chili-book", "v1", "extra"},
		"unknown":  {"nope", "--workspace", testutil.Workspace()},
	} {
		c, so, se := ioFor(t, env)
		if code := RunPreview(append([]string{"--config", cfg}, args...), c); code != 2 {
			t.Errorf("%s: exit %d, stderr %q", name, code, se.String())
		}
		if so.Len() != 0 {
			t.Errorf("%s: stdout %q, want empty", name, so.String())
		}
	}
}
