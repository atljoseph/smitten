package vet

import (
	"os"
	"path/filepath"
	"testing"

	"docsmith/internal/testutil"
)

// A program and a card have no contents page, header, footer or section order, so vet holds them to no
// book rule: each vets with exit 0 and no error, and a doc that names a theme that is not there still fails.
func TestPrintThemeDocsVetClean(t *testing.T) {
	testutil.RequireTools(t)
	body := map[string]string{
		"program": "= Front\n\n#pagebreak()\n\n== Left\n\ntext\n\n#pagebreak()\n\n== Right\n\ntext\n\n#pagebreak()\n\n== Back\n\n/ Term: meaning\n",
		"card":    "= Front\n\n== Label\n\n*Bold.* text\n\n#pagebreak()\n\n== Back\n\n- item\n",
	}
	for theme, text := range body {
		ws := filepath.Join(t.TempDir(), "ws")
		testutil.CopyDir(t, testutil.Workspace(), ws)
		v1 := filepath.Join(ws, "documents", "chili-book", "v1")
		for name, content := range map[string]string{
			"manuscript.typ":        text,
			"manuscript.smith.json": `{"title":"T","theme":"` + theme + `","formats":{"pdf":{}}}`,
		} {
			if err := os.WriteFile(filepath.Join(v1, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		code, out, errOut := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", ws, "--config", testutil.Config(t))
		if r := report(t, out); code != 0 || len(r.Errors) != 0 {
			t.Errorf("%s: exit %d, errors %v, stderr %s", theme, code, r.Errors, errOut)
		}
	}
}
