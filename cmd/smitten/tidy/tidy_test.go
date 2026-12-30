package tidy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

func write(t *testing.T, p string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func TestTidy(t *testing.T) {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "work.smit.json"))
	os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte("{}"), 0o644)
	doc := filepath.Join(ws, "documents", "guide")
	keep := []string{
		filepath.Join(doc, "doc.smit.json"), filepath.Join(doc, "v1", "manuscript.smit.json"),
		filepath.Join(doc, "v1", "manuscript.typ"), filepath.Join(doc, "sources", "guide.pdf"),
		filepath.Join(doc, "v1", "reviews", "r1", "x.json"), filepath.Join(doc, "v1", "iterations", "i.json"),
		filepath.Join(ws, "feedback", "a.json"), filepath.Join(ws, "exports", "guide", "guide-v1.pdf"),
		filepath.Join(ws, "exports", "guide", "deeper", ".smit-tmp-deep"),
	}
	gone := []string{
		filepath.Join(doc, "v1", "extracted", "extract.json"),
		filepath.Join(ws, ".smit-tmp-aaaa", "x"), filepath.Join(doc, ".smit-tmp-bbbb", "x"),
		filepath.Join(ws, "exports", "guide", ".smit-tmp-cccc.pdf"),
		filepath.Join(ws, "exports", "guide", "guide-v1-assets", ".smit-tmp-dddd", "pot.png"),
		filepath.Join(ws, "exports", "guide", "guide-v1-svg", ".smit-tmp-eeee", "pot.png"),
		filepath.Join(ws, "exports", "guide", "guide-v1-png", ".smit-tmp-eeee.png"),
		filepath.Join(ws, "exports", "guide", "guide-v1-png-booklet", ".smit-tmp-ffff.png"),
		filepath.Join(ws, "exports", ".smit-old-guide-x", "x"),
	}
	for _, p := range append(append([]string{}, keep...), gone...) {
		write(t, p)
	}
	env := testutil.Env(t, testutil.Home(t))
	tmp := ""
	for _, kv := range env {
		if strings.HasPrefix(kv, "TMPDIR=") {
			tmp = strings.TrimPrefix(kv, "TMPDIR=")
		}
	}
	for _, p := range []string{"smitten-preview/guide/v1/guide.pdf", "smitten-extract/guide/extract.json", "smitten-work-123/a"} {
		write(t, filepath.Join(tmp, p))
	}
	write(t, filepath.Join(tmp, "other-folder", "file"))
	for name, done := range map[string]string{"finished": "true", "stopped": "false"} {
		p := filepath.Join(tmp, "smitten-website", name, "website.json")
		write(t, p)
		os.WriteFile(p, []byte(`{"done": `+done+`}`), 0o644)
	}
	runIt := func(args ...string) (int, string, string) {
		var so, se bytes.Buffer
		c := cli.IO{Stdout: &so, Stderr: &se, Env: env, WorkDir: t.TempDir()}
		code := Run(append(args, "--workspace", ws, "--config", testutil.Config(t)), c)
		return code, so.String(), se.String()
	}
	code, out, se := runIt("--dry-run")
	if code != 0 || !strings.Contains(out, "would remove") || !strings.Contains(out, filepath.Join(doc, "v1", "extracted")) {
		t.Fatalf("dry run: %d %s %s", code, out, se)
	}
	for _, p := range gone {
		if !exists(p) {
			t.Errorf("--dry-run removed %s", p)
		}
	}
	code, out, se = runIt()
	if code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	for _, p := range gone {
		if exists(p) {
			t.Errorf("%s was left", p)
		}
	}
	for _, p := range keep {
		if !exists(p) {
			t.Errorf("tidy removed %s", p)
		}
	}
	if !exists(filepath.Join(tmp, "smitten-website", "stopped")) {
		t.Error("tidy removed a website that is not finished")
	}
	for _, p := range []string{"smitten-preview", "smitten-extract", "smitten-work-123", "smitten-website/finished"} {
		if exists(filepath.Join(tmp, p)) {
			t.Errorf("%s was left in the temp folder", p)
		}
	}
	if !exists(filepath.Join(tmp, "other-folder", "file")) {
		t.Error("tidy removed a folder that is not its own")
	}
	// nothing to remove is still exit 0
	if code, _, se := runIt(); code != 0 {
		t.Errorf("nothing to remove: exit %d %s", code, se)
	}
	// no workspace is exit 2
	var so, e2 bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &e2, Env: env, WorkDir: t.TempDir(), HomeDir: t.TempDir()}
	if code := Run([]string{"--config", testutil.Config(t)}, c); code != 2 {
		t.Errorf("no workspace: exit %d", code)
	}
}
