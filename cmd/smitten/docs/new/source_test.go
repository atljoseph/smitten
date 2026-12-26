package new

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smitten/cmd/smitten/vet"
	"smitten/internal/assetmeta"
	"smitten/internal/cli"
	"smitten/internal/extract"
	"smitten/internal/testutil"
)

func data(name string) string { return filepath.Join(testutil.Root(), "testdata", "extract", name) }

func workspace(t *testing.T) string {
	ws := t.TempDir()
	os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte("{}\n"), 0o644)
	return ws
}

func newDocRun(t *testing.T, ws string, args ...string) (int, []string, string) {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
	code := Run(append(args, "--workspace", ws, "--config", testutil.Config(t)), c)
	var lines []string
	if s := strings.TrimSpace(so.String()); s != "" {
		lines = strings.Split(s, "\n")
	}
	return code, lines, se.String()
}

func tree(t *testing.T, ws string) []string {
	var out []string
	filepath.WalkDir(ws, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(ws, p)
		if rel != "." {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

// 4a: docs new --source on a PDF writes extracted/ and copies the images into assets/.
func TestSourcePDF(t *testing.T) {
	ws := workspace(t)
	src := filepath.Join(t.TempDir(), "Guide (2019).PDF")
	b, _ := os.ReadFile(data("hostile.pdf"))
	os.WriteFile(src, b, 0o644)
	code, lines, se := newDocRun(t, ws, "guide-2019", "--as", "v1", "--source", src)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	ver := filepath.Join(ws, "documents", "guide-2019", "v1")
	if len(lines) != 2 || lines[0] != ver || lines[1] != filepath.Join(ver, "extracted") {
		t.Fatalf("stdout %q", lines)
	}
	// the original is kept under a generated name, byte for byte
	kept, err := os.ReadFile(filepath.Join(ws, "documents", "guide-2019", "sources", "guide-2019.pdf"))
	if err != nil || !bytes.Equal(kept, b) {
		t.Errorf("sources: %v", err)
	}
	for _, f := range []string{"extract.json", "chunk-01.md", "images/page-02-1.png"} {
		if _, err := os.Stat(filepath.Join(ver, "extracted", f)); err != nil {
			t.Errorf("extracted/%s: %v", f, err)
		}
	}
	// page 3 holds the same picture as page 2, so it has no file of its own
	if _, err := os.Stat(filepath.Join(ver, "extracted", "images", "page-03-1.png")); err == nil {
		t.Error("a byte-identical image was written twice")
	}
	for _, f := range []string{"page-02-1.png"} {
		a, _ := os.ReadFile(filepath.Join(ver, "assets", f))
		e, _ := os.ReadFile(filepath.Join(ver, "extracted", "images", f))
		if len(a) == 0 || !bytes.Equal(a, e) {
			t.Errorf("assets/%s is not a copy of the extracted image", f)
		}
	}
	// one entry per saved image, each with an alt key, so vet has no missing-asset-entry warning
	am, fnd := assetmeta.Load(filepath.Join(ver, "assets", "assets.smit.json"), "assets.smit.json")
	if len(fnd) != 0 || len(am) != 1 || am["page-02-1.png"].Alt == nil {
		t.Errorf("assets.smit.json: %+v %+v", am, fnd)
	}
	// every name written is one the command made up, under the version's extracted/ and assets/,
	// the doc's sources/, and the files docs new always writes
	allowed := []string{"documents", "documents/guide-2019", "documents/guide-2019/ABOUT.md", "documents/guide-2019/doc.smit.json", "documents/guide-2019/sources", "documents/guide-2019/sources/guide-2019.pdf",
		"documents/guide-2019/v1", "documents/guide-2019/v1/manuscript.smit.json", "documents/guide-2019/v1/manuscript.typ", "documents/guide-2019/v1/sections",
		"documents/guide-2019/v1/assets", "documents/guide-2019/v1/extracted"}
	for _, p := range tree(t, ws) {
		if p == "work.smit.json" || strings.HasPrefix(p, "documents/guide-2019/v1/extracted/") ||
			(strings.HasPrefix(p, "documents/guide-2019/v1/assets/") && strings.HasSuffix(p, ".png")) || p == "documents/guide-2019/v1/assets/assets.smit.json" {
			continue
		}
		ok := false
		for _, a := range allowed {
			ok = ok || a == p
		}
		if !ok {
			t.Errorf("unexpected file written: %s", p)
		}
	}
}

func TestSourceLimitMakesNothing(t *testing.T) {
	old := extract.Defaults
	t.Cleanup(func() { extract.Defaults = old })
	extract.Defaults.Limits.MaxPages = 2
	ws := workspace(t)
	code, _, se := newDocRun(t, ws, "g", "--as", "v1", "--source", data("hostile.pdf"))
	if code != 1 || !strings.Contains(se, "limit") {
		t.Fatalf("exit %d: %s", code, se)
	}
	if got := tree(t, ws); len(got) != 1 {
		t.Errorf("a limit hit left %v", got)
	}
}

func TestSourceExitCodes(t *testing.T) {
	ws := workspace(t)
	if code, _, _ := newDocRun(t, ws, "g", "--as", "v1", "--source", filepath.Join(ws, "nope.pdf")); code != 2 {
		t.Errorf("missing file: %d", code)
	}
	bad := filepath.Join(t.TempDir(), "bad.pdf")
	os.WriteFile(bad, []byte("not a pdf"), 0o644)
	if code, _, _ := newDocRun(t, ws, "g", "--as", "v1", "--source", bad); code != 1 {
		t.Errorf("corrupt file: %d", code)
	}
	if code, _, _ := newDocRun(t, ws, "g", "--as", "v1", "--source", data("hostile.typ")); code != 2 {
		t.Errorf("a type it does not read: %d", code)
	}
	if got := tree(t, ws); len(got) != 1 {
		t.Errorf("left behind %v", got)
	}
	// --source goes with a new doc only
	newDocRun(t, ws, "g", "--as", "v1")
	if code, _, _ := newDocRun(t, ws, "g", "--as", "v2", "--from", "v1", "--source", data("plain.pdf")); code != 2 {
		t.Errorf("--from with --source: %d", code)
	}
}

func TestSourceTimeLimit(t *testing.T) {
	old := extract.Defaults
	t.Cleanup(func() { extract.Defaults = old })
	extract.Defaults.Limits.Timeout = time.Millisecond
	extract.Defaults.Limits.Hook = func() { time.Sleep(20 * time.Millisecond) }
	ws := workspace(t)
	if code, _, _ := newDocRun(t, ws, "g", "--as", "v1", "--source", data("plain.pdf")); code != 1 {
		t.Errorf("time limit: %d", code)
	}
}

func TestSourceDOCX(t *testing.T) {
	testutil.RequireTools(t)
	ws := workspace(t)
	code, lines, se := newDocRun(t, ws, "small", "--as", "v1", "--source", data("small.docx"))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	ver := lines[0]
	for _, f := range []string{"extracted/extract.json", "extracted/draft.typ", "extracted/images/image-1.png", "assets/image-1.png"} {
		if _, err := os.Stat(filepath.Join(ver, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if b, err := os.ReadFile(filepath.Join(ver, "extracted", "draft.typ")); err != nil || !strings.Contains(string(b), `pic("local/image-1.png"`) || strings.Contains(string(b), `image("images/`) {
		t.Errorf("draft.typ must call pic() on the saved image: %v\n%s", err, b)
	}
	if _, err := os.Stat(filepath.Join(ws, "documents", "small", "sources", "small.docx")); err != nil {
		t.Error(err)
	}
	// the new doc still vets (a dead image is a warning, never an error)
	var so, e2 bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &e2, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
	if code := vet.Run([]string{"small", "--workspace", ws, "--config", testutil.Config(t)}, c); code != 0 {
		t.Errorf("vet exit %d: %s%s", code, so.String(), e2.String())
	}
}

// A new doc lands in srcDir: documents/ by default, the folder work.smit.json names
// otherwise, and nowhere else in the workspace.
func TestNewDocWritesIntoSrcDir(t *testing.T) {
	ws := workspace(t)
	if code, lines, se := newDocRun(t, ws, "pamphlet", "--as", "v1"); code != 0 || len(lines) != 1 || lines[0] != filepath.Join(ws, "documents", "pamphlet", "v1") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, lines, se)
	}
	if _, err := os.Stat(filepath.Join(ws, "pamphlet")); err == nil {
		t.Error("the doc was also written at the top of the workspace")
	}
	ws2 := t.TempDir()
	os.WriteFile(filepath.Join(ws2, "work.smit.json"), []byte(`{"srcDir": "docs-here/deeper"}`), 0o644)
	if code, _, se := newDocRun(t, ws2, "pamphlet", "--as", "v1"); code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	if _, err := os.Stat(filepath.Join(ws2, "docs-here", "deeper", "pamphlet", "doc.smit.json")); err != nil {
		t.Error(err)
	}
	// a doc may not be named like one of the workspace's folders, as set
	os.WriteFile(filepath.Join(ws2, "work.smit.json"), []byte(`{"srcDir": "docs-here", "rolesDir": "readers"}`), 0o644)
	if code, _, _ := newDocRun(t, ws2, "readers", "--as", "v1"); code != 1 {
		t.Errorf("a doc named like rolesDir: exit %d", code)
	}
	// "." is the workspace folder itself; exports/ and the other folders keep their names
	ws3 := t.TempDir()
	os.WriteFile(filepath.Join(ws3, "work.smit.json"), []byte(`{"srcDir": "."}`), 0o644)
	if code, _, se := newDocRun(t, ws3, "pamphlet", "--as", "v1"); code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	if _, err := os.Stat(filepath.Join(ws3, "pamphlet", "doc.smit.json")); err != nil {
		t.Error(err)
	}
	if code, _, _ := newDocRun(t, ws3, "exports", "--as", "v1"); code != 1 {
		t.Errorf("a doc named exports beside exports/: exit %d", code)
	}
}
