package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

func runConfig(t *testing.T, ws string, args ...string) map[string]any {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
	if code := Run(append([]string{"--json", "--workspace", ws, "--config", testutil.Config(t)}, args...), c); code != 0 {
		t.Fatalf("exit %d: %s", code, se.String())
	}
	var out map[string]any
	if err := json.Unmarshal(so.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestConfigJSONCarriesFolders: config --json names every folder with its full path (feedback/ is fixed),
// the default for a key the workspace leaves out.
func TestConfigJSONCarriesFolders(t *testing.T) {
	ws := t.TempDir()
	if err := os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte(`{"srcDir": "manuscripts"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := runConfig(t, ws)
	for key, dir := range map[string]string{"srcDir": "manuscripts", "outDir": "exports",
		"rolesDir": "roles", "themesDir": "themes", "feedback": "feedback"} {
		if want := filepath.ToSlash(filepath.Join(ws, dir)); out[key] != want {
			t.Errorf("%s = %v, want %q", key, out[key], want)
		}
	}
}

// TestConfigJSONNamesTheDoc: with a doc the object says whose settings it holds, the current version
// when none is given; with no doc it names none.
func TestConfigJSONNamesTheDoc(t *testing.T) {
	ws := testutil.Workspace()
	for _, args := range [][]string{{"chili-book"}, {"chili-book", "v1"}} {
		out := runConfig(t, ws, args...)
		if out["doc"] != "chili-book" || out["version"] != "v1" {
			t.Errorf("config %v: doc %v, version %v", args, out["doc"], out["version"])
		}
	}
	out := runConfig(t, ws)
	if _, ok := out["doc"]; ok {
		t.Errorf("config with no doc names %v", out["doc"])
	}
}

// TestConfigSaysWhoSetWhat: every value names the level that set it and the levels it won over, the
// keys of colors, image, qr, links and assets included, and the file of each level is named.
func TestConfigSaysWhoSetWhat(t *testing.T) {
	ws := t.TempDir()
	for name, text := range map[string]string{
		"work.smit.json":                          `{"theme": "smit-card", "text": {"font": "Inter", "size": "10pt"}, "page": {"footer": "Workspace footer"}, "colors": {"accent": "#111111", "named": {"sky": "#222222"}}}`,
		"documents/guide/doc.smit.json":           `{"current": "v1", "theme": "smit-program"}`,
		"documents/guide/v1/manuscript.smit.json": `{"title": "Guide", "theme": "smit-default", "page": {"header": false}, "colors": {"accent": "#333333"}, "image": {"width": "80%"}, "text": {"size": "12pt"}, "qr": {"size": "3cm"}, "links": {"home": "https://example.com"}, "assets": [{"alias": "local", "path": "assets"}]}`,
	} {
		p := filepath.Join(ws, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := runConfig(t, ws, "guide")
	set := out["settings"].(map[string]any)
	theme := set["theme"].(map[string]any)
	if over, _ := json.Marshal(theme["over"]); theme["from"] != "manuscript" || string(over) != `["doc","workspace","built-in"]` {
		t.Errorf("theme is %v", theme)
	}
	for _, w := range []struct{ group, key, from string }{
		{"page", "footer", "workspace"}, {"page", "header", "manuscript"},
		{"colors", "accent", "manuscript"}, {"colors", "named.sky", "workspace"},
		{"image", "width", "manuscript"}, {"text", "font", "workspace"}, {"text", "size", "manuscript"}, {"qr", "size", "manuscript"},
		{"links", "home", "manuscript"}, {"assets", "local", "manuscript"},
	} {
		g, _ := set[w.group].(map[string]any)
		v, _ := g[w.key].(map[string]any)
		if v["from"] != w.from {
			t.Errorf("%s.%s is %v, want it from %s", w.group, w.key, v, w.from)
		}
	}
	levels := out["levels"].([]any)
	last := levels[len(levels)-1].(map[string]any)
	if len(levels) != 5 || last["level"] != "manuscript" || last["exists"] != true ||
		last["file"] != filepath.ToSlash(filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json")) {
		t.Errorf("levels: %v", levels)
	}

	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
	if code := Run([]string{"--workspace", ws, "--config", testutil.Config(t), "guide"}, c); code != 0 {
		t.Fatalf("exit %d: %s", code, se.String())
	}
	if want := `theme: "smit-default" (from manuscript, over doc, workspace, built-in)`; !strings.Contains(so.String(), want) {
		t.Errorf("the text lacks %s:\n%s", want, so.String())
	}
}

func TestSetOpenCmd(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "user.smit.json")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(cfg, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("{\n  \"workspaces\": {\"a\": \"/a\"}, // mine\n  \"default\": \"a\"" + "\n}\n")
	set := func(want int, args ...string) {
		t.Helper()
		var so, se bytes.Buffer
		c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
		if code := Run(append([]string{"--set-open-cmd"}, append(args, "--config", cfg)...), c); code != want {
			t.Errorf("%q: exit %d, want %d: %s", args, code, want, se.String())
		}
	}
	has := func(want string) {
		t.Helper()
		b, err := os.ReadFile(cfg)
		if err != nil || string(b) != want {
			t.Errorf("%v, the file is\n%s\nwant\n%s", err, b, want)
		}
	}
	const rest = "{\n  \"workspaces\": {\"a\": \"/a\"}, // mine\n  \"default\": \"a\""
	set(0, "open -a 'Google Chrome' {file} && true")
	has(rest + ",\n  \"open\": \"open -a 'Google Chrome' {file} && true\"\n}\n")
	set(0, "zed") // {file} is added
	has(rest + ",\n  \"open\": \"zed {file}\"\n}\n")
	set(0, "")
	has(rest + "\n}\n")
	set(2, "zed", "{file}") // the command is not in quotes
	set(2, "zed", "--json")
	set(2, "zed", "--workspace", "a")
	write(`{"broken`)
	set(1, "zed {file}")
	has(`{"broken`)
	cfg = filepath.Join(t.TempDir(), "new", "user.smit.json")
	set(0, "zed {file}")
	has("{\n  \"open\": \"zed {file}\"\n}\n")
}
