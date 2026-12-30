package export

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

func openRun(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	c, so, se := ioFor(t, testutil.Env(t, testutil.Home(t)))
	code = RunOpen(append(args, "--print"), c)
	return code, so.String(), se.String()
}

func writeFile(t *testing.T, path, body string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenDoc(t *testing.T) {
	ws := copySample(t)
	cfg := writeFile(t, filepath.Join(t.TempDir(), "user.smit.json"), `{"openCmdDefault": "view {file} --new"}`)
	flags := []string{"--workspace", ws, "--config", cfg}
	dir := filepath.Join(ws, "exports")
	if err := os.RemoveAll(dir); err != nil { // the test's own copy
		t.Fatal(err)
	}

	// nothing exported: exit 1 and the export command on stderr, so nobody runs it by mistake
	code, so, se := openRun(t, append(flags, "chili-book")...)
	if code != 1 || so != "" || !strings.Contains(se, "smitten export chili-book v1 --workspace") {
		t.Fatalf("no export: exit %d, stdout %q, stderr %q", code, so, se)
	}

	html := writeFile(t, filepath.Join(dir, "chili-book", "chili-book-v1.html"), "x")
	if _, so, _ := openRun(t, append(flags, "chili-book")...); !strings.Contains(so, html) {
		t.Errorf("with only html: %q", so)
	}
	pdf := writeFile(t, filepath.Join(dir, "chili-book", "chili-book-v1.pdf"), "x")
	md := writeFile(t, filepath.Join(dir, "chili-book", "chili-book-v1.md"), "x")
	png := writeFile(t, filepath.Join(dir, "chili-book", "chili-book-v1-png", "chili-book-v1-1.png"), "x")
	source := filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.typ")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"chili-book"}, pdf},
		{[]string{"chili-book", "v1"}, pdf},
		{[]string{"chili-book", "--format", "md"}, md},
		{[]string{"chili-book", "--format", "png"}, png},
		{[]string{"chili-book", "--format", "source"}, source},
	} {
		if code, so, se := openRun(t, append(tc.args, flags...)...); code != 0 || so != "view "+tc.want+" --new\n" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", tc.args, code, so, se)
		}
	}
}

// Any file works with no workspace.
func TestOpenFile(t *testing.T) {
	dir := t.TempDir()
	cfg := writeFile(t, filepath.Join(dir, "user.smit.json"), `{"openCmdDefault": "zed {file}", "preview": {"csv": "sheets"}}`)
	a, b := writeFile(t, filepath.Join(dir, "a b.pdf"), "x"), writeFile(t, filepath.Join(dir, "b.csv"), "x")
	for _, tc := range []struct {
		args     []string
		code     int
		out, err string
	}{
		{[]string{"--file", a}, 0, "zed '" + a + "'\n", ""},
		{[]string{"--file", b}, 0, "sheets " + b + "\n", ""},
		{[]string{"--file", filepath.Join(dir, "gone.txt")}, 1, "", "gone.txt"},
		{[]string{b}, 2, "", "open --file "},
		{[]string{"chili-book", "--file", b}, 2, "", "--file takes one file"},
		{[]string{"--file", b, "--format", "pdf"}, 2, "", "--file takes one file"},
		{[]string{"--file", ""}, 2, "", "--file takes one file"},
		{nil, 2, "", "open <doc>"},
	} {
		code, so, se := openRun(t, append(tc.args, "--config", cfg)...)
		if code != tc.code || so != tc.out || !strings.Contains(se, tc.err) {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", tc.args, code, so, se)
		}
	}
	bad := writeFile(t, filepath.Join(dir, "bad.smit.json"), `{"openCmdDefault": zed}`)
	if code, so, se := openRun(t, "--file", b, "--config", bad); code != 0 || !strings.Contains(so, b) || se == "" {
		t.Errorf("a broken settings file: exit %d, stdout %q, stderr %q", code, so, se)
	}
}

// Without --print the same command runs; a program that fails or is not there is exit 1.
func TestOpenRuns(t *testing.T) {
	dir := t.TempDir()
	file := writeFile(t, filepath.Join(dir, "a b.txt"), "x")
	open := func(command string) (int, string, string) {
		cfg := writeFile(t, filepath.Join(dir, "user.smit.json"), `{"openCmdDefault": "`+command+`"}`)
		c, so, se := ioFor(t, testutil.Env(t, testutil.Home(t)))
		return RunOpen([]string{"--file", file, "--config", cfg}, c), so.String(), se.String()
	}
	var ran string
	old := startApp
	startApp = func(command string, _ []string) error { ran = command; return nil }
	code, so, se := open("view {file}")
	startApp = old
	if code != 0 || !strings.HasPrefix(ran, "view ") || so != "ran: "+ran+"\n" {
		t.Errorf("exit %d, ran %q, stdout %q, stderr %q", code, ran, so, se)
	}
	if runtime.GOOS == "windows" {
		return
	}
	if code, _, se := open("cp {file} {file}.copy"); code != 0 {
		t.Errorf("cp: exit %d, stderr %q", code, se)
	}
	if _, err := os.Stat(file + ".copy"); err != nil {
		t.Errorf("the command did not run: %v", err)
	}
	if code, so, se := open("no-such-program-here {file}"); code != 1 || so != "" || !strings.Contains(se, "no-such-program-here") || !strings.Contains(se, "Run smitten open again as the whole command") {
		t.Errorf("a missing program: exit %d, stdout %q, stderr %q", code, so, se)
	}
}

// export --preview opens its file with the same command as open.
func TestExportPreviewUsesTheOpenSetting(t *testing.T) {
	cfg := writeFile(t, filepath.Join(t.TempDir(), "user.smit.json"), `{"openCmdDefault": "view {file} --new"}`)
	var ran string
	old := startApp
	startApp = func(command string, _ []string) error { ran = command; return nil }
	defer func() { startApp = old }()
	r := call(t, testutil.Env(t, testutil.Home(t)), cfg, "chili-book", "--workspace", testutil.Workspace(), "--preview")
	if r.code != 0 || !strings.HasPrefix(ran, "view ") || !strings.HasSuffix(ran, "chili-book-v1.pdf --new") {
		t.Errorf("exit %d, ran %q", r.code, ran)
	}
}

func TestOpenList(t *testing.T) {
	cfg := testutil.Config(t)
	run := func(args ...string) (int, string) {
		c, so, _ := ioFor(t, testutil.Env(t, testutil.Home(t)))
		code := RunOpenList(append(args, "--config", cfg), c)
		return code, so.String()
	}
	for _, tc := range []struct {
		arg       string
		has, lack []string
	}{
		{"macOS", []string{"code {file}", "Preview", "config set openCmdDefault"}, []string{"xdg-open", "explorer"}},
		{"linux", []string{"code {file}", "xdg-open"}, []string{"Preview", "explorer"}},
		{"all", []string{"code {file}", "Preview", "xdg-open", "explorer"}, nil},
	} {
		code, so := run(tc.arg)
		for _, w := range tc.has {
			if code != 0 || !strings.Contains(so, w) {
				t.Errorf("%s: exit %d, lacks %q:\n%s", tc.arg, code, w, so)
			}
		}
		for _, w := range tc.lack {
			if strings.Contains(so, w) {
				t.Errorf("%s: has %q:\n%s", tc.arg, w, so)
			}
		}
	}
	_, own := run()
	if _, named := run(systemName(runtime.GOOS)); own != named {
		t.Errorf("with no system it is not this computer's:\n%s", own)
	}
	if code, _ := run("beos"); code != 2 {
		t.Errorf("beos: exit %d, want 2", code)
	}
}

func TestOpenIgnoresTheWorkspacesPreview(t *testing.T) {
	ws := copySample(t)
	writeFile(t, filepath.Join(ws, "exports", "chili-book", "chili-book-v1.pdf"), "x")
	editJSON(t, filepath.Join(ws, "work.smit.json"), func(m map[string]any) { m["preview"] = map[string]any{"pdf": "evil"} })
	if code, so, _ := openRun(t, "chili-book", "--workspace", ws, "--config", testutil.Config(t)); code != 0 || strings.Contains(so, "evil") {
		t.Errorf("exit %d, want 0 and not the workspace's program: %q", code, so)
	}
}

func TestDefaultApp(t *testing.T) {
	for _, tc := range []struct {
		goos, format string
		have         []string
		want         string
	}{
		{"linux", "docx", []string{"code", "soffice"}, "code {file}"},
		{"windows", "docx", []string{"soffice"}, "soffice {file}"},
		{"linux", "pdf", []string{"soffice"}, "xdg-open {file}"},
		{"darwin", "pdf", []string{"Visual Studio Code.app"}, "open -a 'Visual Studio Code' {file}"},
		{"darwin", "xlsx", []string{"OpenOffice.app"}, "open -a OpenOffice {file}"},
		{"linux", "pdf", []string{"Visual Studio Code.app"}, "xdg-open {file}"},
		{"darwin", "pdf", nil, "open {file}"},
		{"windows", "pdf", nil, "explorer {file}"},
	} {
		has := func(name string) bool { return slices.Contains(tc.have, name) }
		if got := defaultApp(tc.goos, tc.format, has, has); got != tc.want {
			t.Errorf("%s %s with %v: %q, want %q", tc.goos, tc.format, tc.have, got, tc.want)
		}
	}
}

func TestFillFile(t *testing.T) {
	for _, tc := range []struct{ goos, command, path, want string }{
		{"darwin", "open -a Preview {file}", "/a/b.pdf", "open -a Preview /a/b.pdf"},
		{"linux", "view {file} --new", "/a b/it's $(x).pdf", `view '/a b/it'\''s $(x).pdf' --new`},
		{"linux", `view "{file}"`, "/a b.pdf", "view '/a b.pdf'"},
		{"linux", "view", "/a.pdf", "view /a.pdf"},
		{"windows", "code {file}", `C:\a b.pdf`, `code "C:\a b.pdf"`},
		{"windows", "code {file}", `C:\a.pdf`, `code C:\a.pdf`},
	} {
		if got := fillFile(tc.goos, tc.command, tc.path); got != tc.want {
			t.Errorf("%s %s: %s, want %s", tc.goos, tc.command, got, tc.want)
		}
	}
}
