package settings

import (
	"path/filepath"
	"testing"
)

// A doc has one folder of finished files with all its versions flat in it, so a version is found by
// its name there, and another doc's files are never taken for it.
func TestExportsAreFlatInTheDocsFolder(t *testing.T) {
	out := t.TempDir()
	write(t, filepath.Join(out, "menu", "menu-v1.pdf"), "")
	write(t, filepath.Join(out, "menu", "menu-v2-png", "menu-v2-1.png"), "")
	write(t, filepath.Join(out, "menu", "menu-v4-png-booklet-6-per-image", "menu-v4-booklet-6-per-image-1.png"), "")
	write(t, filepath.Join(out, "menu-kids", "menu-kids-v3.pdf"), "")
	for _, c := range []struct {
		doc, version string
		want         bool
	}{{"menu", "v1", true}, {"menu", "v2", true}, {"menu", "v3", false}, {"menu", "v4", true}, {"menu", "kids-v3", false}, {"menu-kids", "v3", true}} {
		if got := HasExports(ExportDir(out, c.doc), c.doc, c.version); got != c.want {
			t.Errorf("%s/%s: %v, want %v", c.doc, c.version, got, c.want)
		}
	}
}
