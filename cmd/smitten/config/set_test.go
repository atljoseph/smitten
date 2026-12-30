package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

// TestSet: config set saves one setting in the file the flags name, and nothing else changes.
func TestSet(t *testing.T) {
	ws := t.TempDir()
	put := func(name, body string) string {
		t.Helper()
		p := filepath.Join(ws, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	work := put("work.smit.json", "{\n  \"srcDir\": \"documents\" // mine\n}\n")
	doc := put("documents/guide/doc.smit.json", "{\n  \"current\": \"v1\"\n}\n")
	put("documents/guide/v2/manuscript.smit.json", "{\n  \"title\": \"Guide\"\n}\n")
	version := put("documents/guide/v1/manuscript.smit.json", "{\n  \"title\": \"Guide\"\n}\n")
	const mine = "{\n  \"workspaces\": {\"a\": \"/a\"}, // mine\n  \"default\": \"a\"\n}\n"
	user := filepath.Join(t.TempDir(), "user.smit.json")
	reset := func(body string) {
		t.Helper()
		if err := os.WriteFile(user, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reset(mine)
	var said string
	set := func(want int, args ...string) {
		t.Helper()
		var so, se bytes.Buffer
		c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)), WorkDir: ws}
		if code := RunSet(append([]string{"--config", user}, args...), c); code != want {
			t.Errorf("%q: exit %d, want %d: %s", args, code, want, se.String())
		}
		said = so.String() + se.String()
	}
	is := func(file, want string) {
		t.Helper()
		if b, err := os.ReadFile(file); err != nil || string(b) != want {
			t.Errorf("%v, %s is\n%s\nwant\n%s", err, filepath.Base(file), b, want)
		}
	}
	says := func(want string) {
		t.Helper()
		if !strings.Contains(said, want) {
			t.Errorf("it does not say %q:\n%s", want, said)
		}
	}
	const head = "{\n  \"workspaces\": {\"a\": \"/a\"}, // mine\n  \"default\": \"a\""

	// The person's own, though the current folder is a workspace.
	set(0, "reviewerDispositionDefault", "hard")
	says(user)
	is(user, head+",\n  \"reviewerDispositionDefault\": \"hard\"\n}\n")
	set(0, "reviewerDispositionDefault", "")
	is(user, mine)
	is(work, "{\n  \"srcDir\": \"documents\" // mine\n}\n")

	// The command that opens files.
	set(0, "openCmdDefault", "open -a 'Google Chrome' {file} && true")
	is(user, head+",\n  \"openCmdDefault\": \"open -a 'Google Chrome' {file} && true\"\n}\n")
	set(0, "openCmdDefault", "zed") // {file} is added
	is(user, head+",\n  \"openCmdDefault\": \"zed {file}\"\n}\n")
	set(0, "openCmdDefault", "")
	is(user, mine)

	// Its old name goes when the new one is set or taken out.
	for _, value := range []string{"zed {file}", ""} {
		reset("{\n  \"open\": \"old {file}\"\n}\n")
		set(0, "openCmdDefault", value)
		if b, _ := os.ReadFile(user); strings.Contains(string(b), `"open"`) {
			t.Errorf("openCmdDefault %q left the old name in:\n%s", value, b)
		}
	}
	reset(mine)

	// A workspace, a doc and a version.
	set(0, "reviewerDispositionDefault", "easy", "--workspace", ws)
	is(work, "{\n  \"srcDir\": \"documents\", // mine\n  \"reviewerDispositionDefault\": \"easy\"\n}\n")
	set(0, "reviewerDispositionDefault", "hard", "--doc", "guide")
	is(doc, "{\n  \"current\": \"v1\",\n  \"reviewerDispositionDefault\": \"hard\"\n}\n")
	set(0, "current", "v2", "--doc", "guide")
	is(doc, "{\n  \"current\": \"v2\",\n  \"reviewerDispositionDefault\": \"hard\"\n}\n")
	set(0, "reviewerDispositionDefault", "roast", "--doc", "guide/v1", "--workspace", ws)
	is(version, "{\n  \"title\": \"Guide\",\n  \"reviewerDispositionDefault\": \"roast\"\n}\n")
	is(user, mine)

	// What it will not do, and nothing changes.
	files := []string{user, work, doc, version}
	var before []string
	for _, f := range files {
		b, _ := os.ReadFile(f)
		before = append(before, string(b))
	}
	for _, tc := range []struct {
		says string
		args []string
	}{
		{"easy, fair, hard or roast", []string{"reviewerDispositionDefault", "harsh"}},
		{"light, standard or heavy", []string{"reviewerWeightDefault", "opus"}},
		{`no setting "nope"`, []string{"nope", "x"}},
		{"openCmdDefault is not a setting of work.smit.json; it goes in your own user.smit.json", []string{"openCmdDefault", "zed", "--workspace", ws}},
		{"openCmdDefault is not a setting of doc.smit.json", []string{"openCmdDefault", "zed", "--doc", "guide"}},
		{"holds more than one value", []string{"page", "x"}},
		{"holds more than one value", []string{"reviewers", "x", "--doc", "guide/v1"}},
		{"--doc is empty", []string{"reviewerDispositionDefault", "hard", "--doc", ""}},
		{"--workspace is empty", []string{"reviewerDispositionDefault", "hard", "--workspace="}},
		{`the doc "nope" does not exist`, []string{"theme", "x", "--doc", "nope"}},
		{`the version "v9" does not exist`, []string{"theme", "x", "--doc", "guide/v9"}},
		{`no version "v9"`, []string{"current", "v9", "--doc", "guide"}},
		{"needs a current version", []string{"current", "", "--doc", "guide"}},
		{`no workspace is called "b"`, []string{"default", "b"}},
		{"there is no smitten program in", []string{"install", filepath.Join(t.TempDir(), "gone")}},
		{"there is no smitten program in", []string{"install", t.TempDir()}},
		{"one setting and its value", []string{"openCmdDefault", "zed", "{file}"}}, // not in quotes
		{"one setting and its value", []string{"openCmdDefault"}},
	} {
		set(2, tc.args...)
		says(tc.says)
		for i, f := range files {
			is(f, before[i])
		}
	}

	// The folder of the program is taken when the program is in it.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "smitten"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	set(0, "install", bin)
	set(0, "install", "")

	// The weight goes where the disposition goes.
	set(0, "reviewerWeightDefault", "light", "--workspace", ws)
	if b, err := os.ReadFile(work); err != nil || !strings.Contains(string(b), `"reviewerWeightDefault": "light"`) {
		t.Errorf("work.smit.json is %s, %v", b, err)
	}
	set(0, "reviewerWeightDefault", "", "--workspace", ws)

	// A file with a mistake in it is left alone.
	for _, bad := range []string{`{"broken`, `{"reviewerDispositionDefault": "hard", "nope": 1}`} {
		reset(bad)
		set(1, "openCmdDefault", "zed {file}")
		is(user, bad)
	}

	// The first setting makes the person's own file.
	user = filepath.Join(t.TempDir(), "new", "user.smit.json")
	set(0, "openCmdDefault", "")
	if _, err := os.Stat(user); err == nil {
		t.Error("taking out a setting made a file")
	}
	set(0, "openCmdDefault", "zed {file}")
	is(user, "{\n  \"openCmdDefault\": \"zed {file}\"\n}\n")
}
