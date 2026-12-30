package settings

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Every command lists versions through ListVersions, so the last one is the newest in all of them.
func TestVersionsAreInNumberOrder(t *testing.T) {
	dir := t.TempDir()
	want := []string{"v1", "v1.1", "v1.10", "v2", "v10", "draft"}
	for _, v := range want {
		if err := os.MkdirAll(filepath.Join(dir, v), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, v, "manuscript.smit.json"), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := ListVersions(dir); !slices.Equal(got, want) {
		t.Errorf("versions are %v, want %v", got, want)
	}
}
