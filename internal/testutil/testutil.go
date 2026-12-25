// Package testutil holds the helpers tests share. Only tests import it.
package testutil

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
)

// Root is the absolute path of the repo root.
func Root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// Workspace is the path of the test workspace, real docs copied into testdata. Tests never read
// examples/, so an example can change or move without breaking one.
func Workspace() string { return filepath.Join(Root(), "testdata", "workspace") }

// CopyDir copies a folder, never symlinks it, since Windows may refuse symlinks.
func CopyDir(t testing.TB, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dst := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Home makes a folder shaped like the download (themes, fonts, assets) in a temp folder.
func Home(t testing.TB) string {
	t.Helper()
	h := t.TempDir()
	for _, n := range []string{"themes", "assets"} {
		CopyDir(t, filepath.Join(Root(), "internal", n), filepath.Join(h, n))
	}
	if err := os.MkdirAll(filepath.Join(h, "fonts"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, b := range GoFont {
		if err := os.WriteFile(filepath.Join(h, "fonts", name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return h
}

// GoFont is the font the tests use, four files of the family "Go". It comes with a Go module, so no
// font file is in the repo and no test downloads one.
var GoFont = map[string][]byte{"Go-Regular.ttf": goregular.TTF, "Go-Bold.ttf": gobold.TTF, "Go-Italic.ttf": goitalic.TTF, "Go-BoldItalic.ttf": gobolditalic.TTF}

// Env builds the environment for one in-memory call: SMITTEN_HOME, the real PATH (Pandoc and
// Typst come from it), a fixed SOURCE_DATE_EPOCH and a TMPDIR of its own.
func Env(t testing.TB, home string) []string {
	t.Helper()
	tmp := t.TempDir()
	return []string{
		"SMITTEN_HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"SOURCE_DATE_EPOCH=1767225600",
		"TMPDIR=" + tmp, "TMP=" + tmp, "TEMP=" + tmp,
	}
}

// Config is a temp user user.smit.json path, so the real one is never touched.
func Config(t testing.TB) string { return filepath.Join(t.TempDir(), "user.smit.json") }

// RequireTools skips with a printed message when Pandoc or Typst is missing, and fails
// instead when SMITTEN_REQUIRE_TOOLS=1.
func RequireTools(t testing.TB) {
	t.Helper()
	for _, n := range []string{"pandoc", "typst"} {
		if _, err := exec.LookPath(n); err != nil {
			if os.Getenv("SMITTEN_REQUIRE_TOOLS") == "1" {
				t.Fatalf("%s is not on PATH and SMITTEN_REQUIRE_TOOLS=1", n)
			}
			t.Skipf("skipping: %s is not on PATH (set SMITTEN_REQUIRE_TOOLS=1 to fail instead)", n)
		}
	}
}

// Update is the -update flag: go test ./cmd/smitten/export -update rewrites the saved outputs after an
// intended change. Only packages that import testutil define it, so name that package.
var Update = flag.Bool("update", false, "rewrite saved test outputs")

// BuildProgram builds a tiny Go program from source into out, with no shell script, so the
// stand-ins and recorders also run on Windows. The program sits alone in its own folder.
func BuildProgram(t testing.TB, source, out string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", out, "main.go")
	cmd.Dir = dir
	// The helper has no go.mod, so module flags such as -modfile must not reach it.
	cmd.Env = append(os.Environ(), "GOFLAGS=")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build of the helper program failed: %v\n%s", err, b)
	}
}

// StandIn is a program that prints one chosen line for --version.
func StandIn(line string) string {
	return "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println(" + fmt.Sprintf("%q", line) + ") }\n"
}

// Recorder is a program that appends its arguments to the file named by RECORD_TO.
const Recorder = `package main

import (
	"os"
	"strings"
)

func main() {
	f, err := os.OpenFile(os.Getenv("RECORD_TO"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		os.Exit(1)
	}
	defer f.Close()
	f.WriteString(strings.Join(os.Args[1:], "|") + "\n")
}
`

// Cells is what a list prints with two spaces between the cells of a row, however wide the columns are.
func Cells(out string) string {
	return cellGap.ReplaceAllString(out, "  ")
}

var cellGap = regexp.MustCompile(` {2,}`)
