package export

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"docsmith/internal/testutil"
)

// chili-book of a copy of the sample workspace, with a second version v2 beside v1.
func twoVersions(t *testing.T) string {
	t.Helper()
	ws := copySample(t)
	docDir := filepath.Join(ws, "documents", "chili-book")
	testutil.CopyDir(t, filepath.Join(docDir, "v1"), filepath.Join(docDir, "v2"))
	return ws
}

func TestAllVersionsExportsEveryVersionOfADoc(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := twoVersions(t)
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--all-versions", "--format", "pdf", "--workspace", ws, "--out", out)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	for _, v := range []string{"v1", "v2"} {
		if _, err := os.Stat(filepath.Join(out, "chili-book", v, "chili-book.pdf")); err != nil {
			t.Errorf("no PDF for %s: %v (stdout %q)", v, err, r.out)
		}
	}
}

// One failing version does not stop the next; the exit code is 1 at the end.
func TestAllVersionsGoesOnAfterAFailedVersion(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := twoVersions(t)
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.typ"), []byte("#nosuchfunction(1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	r := call(t, env, cfg, "chili-book", "--all-versions", "--format", "pdf", "--workspace", ws, "--out", out)
	if r.code != 1 {
		t.Fatalf("exit %d, want 1: %s", r.code, r.errOut)
	}
	if _, err := os.Stat(filepath.Join(out, "chili-book", "v2", "chili-book.pdf")); err != nil {
		t.Errorf("v2 was not exported after v1 failed: %v", err)
	}
}

func TestAllVersionsConflictsExit2(t *testing.T) {
	env, cfg := setup(t)
	ws := testutil.Workspace()
	for name, c := range map[string]struct {
		args []string
		msg  string
	}{
		"version": {[]string{"chili-book", "v1", "--all-versions"}, "export: --all-versions and a <version> can't be used together"},
		"watch":   {[]string{"chili-book", "--all-versions", "--watch"}, "export: --watch follows one version; drop --all-versions"},
		"preview": {[]string{"chili-book", "--all-versions", "--preview"}, "export: --preview follows one version; drop --all-versions"},
	} {
		// a run that wrongly starts to watch ends at the deadline, so a lost check fails fast
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		io, so, se := ioFor(t, env)
		code := run(ctx, append([]string{"--config", cfg}, append(c.args, "--workspace", ws, "--out", t.TempDir())...), io)
		cancel()
		if code != 2 || !strings.Contains(se.String(), c.msg) || so.Len() != 0 {
			t.Errorf("%s: exit %d, stderr %q, stdout %q; want 2 and %q (--%s with --all-versions did not exit 2)", name, code, se.String(), so.String(), c.msg, name)
		}
	}
}
