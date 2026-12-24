package docsmith

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"docsmith/internal/testutil"
	"docsmith/internal/tools"
	"docsmith/internal/version"
)

var (
	buildOnce sync.Once
	binPath   string
	buildErr  error
)

// binary builds the dev binary once and returns its path. The tests run it, never `go run`,
// since go itself needs PATH.
func binary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "docsmith-bin-")
		if err != nil {
			buildErr = err
			return
		}
		binPath = filepath.Join(dir, tools.Exe("docsmith"))
		cmd := exec.Command("go", "build", "-tags", "dev", "-o", binPath, ".")
		cmd.Dir = testutil.Root()
		if b, err := cmd.CombinedOutput(); err != nil {
			buildErr = &buildFailure{err, string(b)}
		}
	})
	if buildErr != nil {
		t.Fatal(buildErr)
	}
	return binPath
}

type buildFailure struct {
	err error
	out string
}

func (b *buildFailure) Error() string { return "go build failed: " + b.err.Error() + "\n" + b.out }

func TestMain(m *testing.M) {
	code := m.Run()
	if binPath != "" {
		os.RemoveAll(filepath.Dir(binPath))
	}
	os.Exit(code)
}

// runBin runs the built binary with exactly this environment, and the command log off.
func runBin(t *testing.T, env []string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(binary(t), args...)
	cmd.Env = append(slices.Clone(env), logOff)
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return code, so.String(), se.String()
}

func exportArgs(t *testing.T) []string {
	return []string{"export", "chili-book", "--workspace", testutil.Workspace(), "--config", testutil.Config(t),
		"--format", "pdf", "--out", t.TempDir()}
}

func lowest(t *testing.T) map[string]tools.Spec {
	specs, err := tools.Specs()
	if err != nil {
		t.Fatal(err)
	}
	for n, s := range specs {
		if !regexp.MustCompile(`^\d+(\.\d+)*$`).MatchString(s.Version) {
			t.Skipf("skipping: tools.json has no version for %s yet (%q); the trial fills it", n, s.Version)
		}
	}
	return specs
}

// 1b: Program missing. PATH is an empty folder and DOCSMITH_HOME a folder with no pandoc or typst.
func TestMissingProgramStopsWithExit2(t *testing.T) {
	specs, err := tools.Specs()
	if err != nil {
		t.Fatal(err)
	}
	env := []string{"PATH=" + t.TempDir(), "DOCSMITH_HOME=" + t.TempDir(), "TMPDIR=" + t.TempDir()}
	// pdf needs only Typst and html only Pandoc, so each format names its own program
	for _, tc := range []struct{ format, prog string }{{"pdf", "typst"}, {"html", "pandoc"}} {
		code, _, stderr := runBin(t, env, append(exportArgs(t), "--format", tc.format)...)
		if code != 2 {
			t.Fatalf("%s: exit %d, stderr %q", tc.format, code, stderr)
		}
		for _, want := range []string{tc.prog, specs[tc.prog].Version, specs[tc.prog].Install} {
			if !strings.Contains(stderr, want) {
				t.Errorf("%s: the message should hold %q: %s", tc.format, want, stderr)
			}
		}
	}
}

// 1b: Program too old. DOCSMITH_HOME holds a stand-in program that prints a chosen version line.
func TestOldProgramStopsWithExit2(t *testing.T) {
	specs := lowest(t)
	for _, tc := range []struct{ old, ok, format string }{{"pandoc", "typst", "html"}, {"typst", "pandoc", "pdf"}} {
		home := t.TempDir()
		testutil.BuildProgram(t, testutil.StandIn(tc.old+" 0.0.1"), filepath.Join(home, tools.Exe(tc.old)))
		testutil.BuildProgram(t, testutil.StandIn(tc.ok+" 999.0.0"), filepath.Join(home, tools.Exe(tc.ok)))
		env := []string{"PATH=" + t.TempDir(), "DOCSMITH_HOME=" + home, "TMPDIR=" + t.TempDir()}
		code, _, stderr := runBin(t, env, append(exportArgs(t), "--format", tc.format)...)
		if code != 2 {
			t.Fatalf("%s too old: exit %d, stderr %q", tc.old, code, stderr)
		}
		for _, want := range []string{tc.old, "older than " + specs[tc.old].Version, specs[tc.old].Install} {
			if !strings.Contains(stderr, want) {
				t.Errorf("%s too old: the message should hold %q: %s", tc.old, want, stderr)
			}
		}
	}
}

func TestVersionReportsAndNeverFails(t *testing.T) {
	home := t.TempDir()
	testutil.BuildProgram(t, testutil.StandIn("pandoc 999.0.0"), filepath.Join(home, tools.Exe("pandoc")))
	env := []string{"PATH=" + t.TempDir(), "DOCSMITH_HOME=" + home}
	versionLine := regexp.MustCompile(`^docsmith ` + regexp.QuoteMeta(version.String()) + ` built \d{4}-\d{2}-\d{2} \d{2}:\d{2} UTC ` + regexp.QuoteMeta(runtime.GOOS+"/"+runtime.GOARCH) + `$`)
	fi, err := os.Stat(binary(t))
	if err != nil {
		t.Fatal(err)
	}
	wantBuilt := fi.ModTime().UTC().Format("2006-01-02 15:04")
	for _, arg := range []string{"--version", "version"} {
		code, stdout, _ := runBin(t, env, arg)
		lines := strings.Split(strings.TrimSpace(stdout), "\n")
		if code != 0 || len(lines) != 3 {
			t.Fatalf("%s: exit %d, %q", arg, code, stdout)
		}
		if !versionLine.MatchString(lines[0]) {
			t.Fatalf("%s: first line %q", arg, lines[0])
		}
		if !strings.Contains(lines[0], " built "+wantBuilt+" UTC ") {
			t.Fatalf("%s: first line %q, want the binary's mtime %s", arg, lines[0], wantBuilt)
		}
		if !strings.HasPrefix(lines[1], "pandoc 999.0.0 "+home) || lines[2] != "typst not found" {
			t.Fatalf("%s: %q", arg, lines)
		}
	}
	if code, _, se := runBin(t, env, "version", "extra"); code != 2 || !strings.Contains(se, "version") {
		t.Fatalf("version extra: exit %d, %q", code, se)
	}
}

func TestUnknownCommandAndHelp(t *testing.T) {
	env := []string{"PATH=" + t.TempDir()}
	if code, _, se := runBin(t, env, "bogus"); code != 2 || !strings.Contains(se, "export") {
		t.Fatalf("%d %q", code, se)
	}
	if code, so, _ := runBin(t, env, "--help"); code != 0 || !strings.Contains(so, "export") {
		t.Fatalf("%d %q", code, so)
	}
	if code, _, _ := runBin(t, env); code != 2 {
		t.Fatalf("no command: %d", code)
	}
}

// With both real programs installed, the binary exports.
func TestBinaryExportsWithRealPrograms(t *testing.T) {
	testutil.RequireTools(t)
	args := exportArgs(t)
	env := testutil.Env(t, testutil.Home(t))
	code, stdout, stderr := runBin(t, env, args...)
	if code != 0 {
		t.Fatalf("exit %d\n%s", code, stderr)
	}
	b, err := os.ReadFile(strings.TrimSpace(stdout))
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatalf("%v %q", err, stdout)
	}
}

// A program that is found but prints no version is reported on its own line, never as
// "pandoc  is older than ...".
func TestVersionWhenTheVersionCannotBeRead(t *testing.T) {
	home := t.TempDir()
	testutil.BuildProgram(t, testutil.StandIn("no digits here"), filepath.Join(home, tools.Exe("pandoc")))
	env := []string{"PATH=" + t.TempDir(), "DOCSMITH_HOME=" + home}
	code, stdout, _ := runBin(t, env, "--version")
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if code != 0 || len(lines) != 3 || !strings.HasPrefix(lines[1], "pandoc version not readable "+home) {
		t.Fatalf("exit %d, %q", code, stdout)
	}
}

func TestAbsPathMakesRelativeProgramPathsAbsolute(t *testing.T) {
	got := absPath(filepath.Join("rel", "pandoc"))
	if !filepath.IsAbs(got) || !strings.HasSuffix(got, filepath.Join("rel", "pandoc")) {
		t.Fatalf("%q", got)
	}
}
