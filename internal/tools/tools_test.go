package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCompareIsNumeric(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"3.1.11", "3.1.9", 1},
		{"3.1", "3.1.0", 0},
		{"2.19.2", "3.0", -1},
		{"0.11.0", "0.11", 0},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Errorf("Compare(%s,%s)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestParseVersion(t *testing.T) {
	if got := ParseVersion("pandoc 3.1.11\nCompiled with ..."); got != "3.1.11" {
		t.Fatal(got)
	}
	if got := ParseVersion("typst 0.11.0 (abc123)"); got != "0.11.0" {
		t.Fatal(got)
	}
}

func TestFindProgramOrder(t *testing.T) {
	home, onPath := t.TempDir(), t.TempDir()
	for _, d := range []string{home, onPath} {
		if err := os.WriteFile(filepath.Join(d, Exe("pandoc")), []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env := []string{"SMITTEN_HOME=" + home, "PATH=" + onPath}
	got, _ := Home{Env: env, Executable: filepath.Join(t.TempDir(), "smitten")}.FindProgram("pandoc")
	if got != filepath.Join(home, Exe("pandoc")) {
		t.Fatalf("SMITTEN_HOME should win, got %s", got)
	}
	env = []string{"PATH=" + onPath}
	got, _ = Home{Env: env, Executable: filepath.Join(t.TempDir(), "smitten")}.FindProgram("pandoc")
	if got != filepath.Join(onPath, Exe("pandoc")) {
		t.Fatalf("PATH should be found, got %s", got)
	}
	got, looked := Home{Env: []string{"PATH=" + t.TempDir()}, Executable: filepath.Join(t.TempDir(), "smitten")}.FindProgram("typst")
	if got != "" || len(looked) < 2 {
		t.Fatalf("typst should be missing with every place named: %q %v", got, looked)
	}
}

func TestOldAndProblem(t *testing.T) {
	i := Info{Name: "pandoc", Path: "/x/pandoc", Version: "3.1.9", Lowest: "3.1.11", Install: "get it"}
	if !i.Old() || i.Problem() == "" {
		t.Fatal("3.1.9 is older than 3.1.11")
	}
	i.Version = "3.1.11"
	if i.Old() || i.Problem() != "" {
		t.Fatal("3.1.11 is fine")
	}
	i = Info{Name: "typst", Lowest: "0.11.0", Install: "get it", Looked: []string{"PATH"}}
	if p := i.Problem(); p == "" {
		t.Fatal("missing program needs a message")
	}
}

func isolateCache(t *testing.T) string {
	t.Helper()
	cache := t.TempDir()
	t.Setenv("HOME", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	return cache
}

func TestEmbeddedThemesFallback(t *testing.T) {
	cache := isolateCache(t)
	p, label := Home{}.embeddedThemes()
	if p == "" {
		t.Fatalf("no embedded themes folder: %s", label)
	}
	if rel, err := filepath.Rel(cache, p); err != nil || rel == "" || rel[0] == '.' {
		t.Fatalf("folder %s is not under the cache %s", p, cache)
	}
	for _, f := range []string{"smit-default/template.typ", "smit-default/reference.pptx", "smit-card/style.css", "smit-program/template.typ"} {
		if !isFile(filepath.Join(p, f)) {
			t.Errorf("missing %s in %s", f, p)
		}
	}
	again, _ := Home{}.embeddedThemes()
	if again != p {
		t.Errorf("second call gave %s, want %s", again, p)
	}
}

func TestFindItemThemesWithoutFolders(t *testing.T) {
	isolateCache(t)
	h := Home{Executable: filepath.Join(t.TempDir(), "smitten")}
	p, looked := h.FindItem("themes")
	if p == "" || !isFile(filepath.Join(p, "smit-default", "template.typ")) {
		t.Fatalf("FindItem(themes) = %q, looked %v", p, looked)
	}
	if q, _ := h.FindItem("fonts"); q != "" && !isDir(q) {
		t.Errorf("fonts = %q", q)
	}
}

// In a sandbox the user's cache folder cannot be written: the themes in the binary go to the temp folder,
// in a folder no one else can open, and a file a cleaner took from it comes back.
func TestThemesGoToTheTempFolderWhenTheCacheCannotBeWritten(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a-file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(k, filepath.Join(file, "home")) // no folder can be made under a file
	}
	h := Home{Temp: t.TempDir()}
	p, label := h.embeddedThemes()
	template := filepath.Join(p, "smit-default", "template.typ")
	if !strings.HasPrefix(p, h.Temp) || !isFile(template) {
		t.Fatalf("themes in %q, want them in %s: %s", p, h.Temp, label)
	}
	if err := os.Remove(template); err != nil {
		t.Fatal(err)
	}
	if again, label := h.embeddedThemes(); again != p || !isFile(template) {
		t.Errorf("a file that was cleaned away did not come back: %q, %s", again, label)
	}
	if runtime.GOOS == "windows" {
		return
	}
	own, _ := ownDir(h.Temp)
	if err := os.Chmod(own, 0o777); err != nil {
		t.Fatal(err)
	}
	if p, label := h.embeddedThemes(); p != "" || !strings.Contains(label, "open to other people") {
		t.Errorf("a folder others can write in was used: %q, %s", p, label)
	}
}
