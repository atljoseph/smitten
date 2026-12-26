package settings

import (
	"path/filepath"
	"testing"
)

// Exports of every doc share one folder, so two docs whose names run into each other are caught.
func TestSameExportName(t *testing.T) {
	ws := wsWith(t, `{}`)
	for _, v := range []string{"menu/v1", "menu/kids-v1", "menu-kids/v1", "menu-kids/v2"} {
		write(t, filepath.Join(ws, "documents", filepath.Dir(v), "doc.smit.json"), "{}")
		write(t, filepath.Join(ws, "documents", v, "manuscript.smit.json"), "{}")
	}
	for v, want := range map[string]string{"menu/v1": "", "menu/kids-v1": "menu-kids/v1", "menu-kids/v1": "menu/kids-v1", "menu-kids/v2": ""} {
		if got := SameExportName(ws, filepath.Dir(v), filepath.Base(v)); got != want {
			t.Errorf("%s: %q, want %q", v, got, want)
		}
	}
}
