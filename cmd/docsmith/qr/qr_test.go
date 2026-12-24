package qr

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/cli"
	"docsmith/internal/testutil"
)

func run(args ...string) (int, string, string) {
	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se}
	code := 2
	if len(args) > 0 {
		switch args[0] {
		case "decode":
			code = RunDecode(args[1:], c)
		case "encode":
			code = RunEncode(args[1:], c)
		}
	}
	return code, strings.TrimSpace(so.String()), se.String()
}

func TestDecode(t *testing.T) {
	dir := filepath.Join(testutil.Root(), "testdata", "extract")
	if code, so, se := run("decode", filepath.Join(dir, "qr.png")); code != 0 || so != "https://example.org/qr-target" {
		t.Errorf("exit %d, %q, %s", code, so, se)
	}
	if code, so, _ := run("decode", filepath.Join(dir, "blank.png")); code != 1 || so != "" {
		t.Errorf("blank image: exit %d, %q", code, so)
	}
	txt := filepath.Join(t.TempDir(), "x.png")
	os.WriteFile(txt, []byte("not an image"), 0o644)
	if code, _, _ := run("decode", txt); code != 1 {
		t.Errorf("not an image: exit %d", code)
	}
	if code, _, _ := run("decode", filepath.Join(dir, "gone.png")); code != 2 {
		t.Errorf("missing file: exit %d", code)
	}
	if code, _, _ := run("decode"); code != 2 {
		t.Errorf("decode with no image: exit %d", code)
	}
}

// What encode writes, decode reads back to the same text.
func TestEncodeThenDecodeRoundTrips(t *testing.T) {
	dir := t.TempDir()
	for _, text := range []string{"https://www.example.org", "plain words, not a link", "https://example.org/a?b=c&d=é"} {
		f := filepath.Join(dir, "x.png")
		if code, so, se := run("encode", text, "--out", f); code != 0 || so != f {
			t.Fatalf("encode %q: exit %d, %q, %s", text, code, so, se)
		}
		if code, so, se := run("decode", f); code != 0 || so != text {
			t.Errorf("round trip of %q gave exit %d, %q, %s", text, code, so, se)
		}
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 1 {
		t.Errorf("encode wrote %d files, want only x.png", len(ents))
	}
}

func TestEncodeRefusesWhatItCannotDraw(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.png")
	for name, args := range map[string][]string{
		"no --out":    {"encode", "https://www.example.org"},
		"empty --out": {"encode", "https://www.example.org", "--out", ""},
		"empty text":  {"encode", "", "--out", f},
		"too long":    {"encode", strings.Repeat("x", 5000), "--out", f},
		"no text":     {"encode", "--out", f},
		"two texts":   {"encode", "a", "b", "--out", f},
	} {
		code, so, se := run(args...)
		if code != 2 || so != "" || se == "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", name, code, so, se)
		}
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Errorf("a refused encode wrote %d files", len(ents))
	}
}
