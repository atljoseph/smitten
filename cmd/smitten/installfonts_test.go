package smitten

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/fonts"
)

// install fonts puts a font in the user's folder, or with --workspace in the workspace's. A font it
// cannot get exits 1, and a name that is no name exits 2.
func TestInstallFonts(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "w", "smit-default")
	old := fonts.Fetch
	t.Cleanup(func() { fonts.Fetch = old })
	fonts.Fetch = func(u string) ([]byte, error) {
		switch {
		case strings.Contains(u, "css2?family=Lato:ital"):
			return []byte("@font-face {\n font-style: normal;\n font-weight: 400;\n src: url(https://fonts.gstatic.com/s/lato/a.ttf) format('truetype');\n}"), nil
		case strings.HasSuffix(u, "a.ttf"):
			return []byte("\x00\x01\x00\x00font"), nil
		}
		return nil, os.ErrDeadlineExceeded
	}
	for dir, args := range map[string][]string{
		filepath.Join(filepath.Dir(e.config), "fonts"): {"install", "fonts", "Lato", "--config", e.config},
		filepath.Join(ws, "fonts"):                     {"install", "fonts", "Lato", "--workspace", ws, "--config", e.config},
	} {
		code, out, se := e.run(args...)
		if _, err := os.Stat(filepath.Join(dir, "lato", "Lato-400.ttf")); code != 0 || err != nil || !strings.Contains(out, "Lato is ready: ") {
			t.Errorf("%v: %d %v\n%s%s", args, code, err, out, se)
		}
	}
	if code, _, se := e.run("install", "fonts", "--config", e.config); code != 1 || strings.Count(se, "could not download") != len(fonts.Set) {
		t.Errorf("no network: %d\n%s", code, se)
	}
	if code, _, se := e.run("install", "fonts", "--extra", "--workspace", ws, "--config", e.config); code != 1 || strings.Count(se, "could not download") != len(fonts.Set)+len(fonts.Extra)-1 {
		t.Errorf("--extra is the basic set and the extra fonts, and Lato is there already: %d\n%s", code, se)
	}
	if code, _, _ := e.run("install", "fonts", `a"b`, "--config", e.config); code != 2 {
		t.Errorf("a bad name: %d, want 2", code)
	}
}
