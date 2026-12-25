package smitten

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every new verb takes --from, and each says in its own words what it copies.
func TestEveryNewVerbHasItsOwnFromText(t *testing.T) {
	kinds := map[string]string{"docs new": "version", "roles new": "role",
		"themes new": "theme", "workspaces new": "workspace"}
	seen := map[string]string{}
	for cmd, word := range kinds {
		var text string
		for _, f := range commands[cmd].Flags {
			if f.Name == "from" {
				text = f.Text
			}
		}
		if text == "" {
			t.Errorf("%s has no --from", cmd)
			continue
		}
		if !strings.Contains(text, word) {
			t.Errorf("%s: the --from text %q does not name what it copies (%s)", cmd, text, word)
		}
		if other, dup := seen[text]; dup {
			t.Errorf("%s and %s share the --from text %q", cmd, other, text)
		}
		seen[text] = cmd
	}
}

// workspaces new --from copies the donor's settings and the files of its rolesDir, themesDir
// and fonts folders, and nothing of its documents, exports, feedback or old folders.
func TestWorkspacesNewFromCopiesSettingsAndItemFolders(t *testing.T) {
	e := newEnv(t)
	donor := filepath.Join(e.work, "donor")
	settingsJSON := "{\n  \"theme\": \"smit-program\",\n  \"rolesDir\": \"readers\"\n}\n"
	put(t, filepath.Join(donor, "work.smit.json"), settingsJSON)
	put(t, filepath.Join(donor, "readers", "parent.json"), reviewerJSON)
	put(t, filepath.Join(donor, "readers", "p.json"), "p")
	put(t, filepath.Join(donor, "proofreaders", "p.json"), "p")
	put(t, filepath.Join(donor, "themes", "mine", "template.typ"), "t")
	put(t, filepath.Join(donor, "themes", "mine", "fonts", "f.txt"), "f")
	put(t, filepath.Join(donor, "fonts", "own.ttf"), "font")
	put(t, filepath.Join(donor, "documents", "guide", "doc.smit.json"), `{"current":"v1"}`)
	put(t, filepath.Join(donor, "exports", "guide", "x.pdf"), "x")
	put(t, filepath.Join(donor, "feedback", "f.json"), "{}")
	if code, _, errOut := e.run("workspaces", "new", donor, "--name", "donor", "--config", e.config); code != 0 {
		t.Fatal(errOut)
	}
	target := filepath.Join(e.work, "target")
	put(t, filepath.Join(target, "readers", "p.json"), "mine already")
	code, out, errOut := e.run("workspaces", "new", target, "--name", "target", "--from", "donor", "--config", e.config)
	if code != 0 {
		t.Fatalf("%d %s%s", code, out, errOut)
	}
	read := func(p ...string) string {
		b, _ := os.ReadFile(filepath.Join(append([]string{target}, p...)...))
		return string(b)
	}
	if read("work.smit.json") != settingsJSON {
		t.Errorf("work.smit.json: %q", read("work.smit.json"))
	}
	for p, want := range map[string]string{filepath.Join("readers", "parent.json"): reviewerJSON, filepath.Join("readers", "p.json"): "mine already",
		filepath.Join("themes", "mine", "template.typ"): "t", filepath.Join("themes", "mine", "fonts", "f.txt"): "f", filepath.Join("fonts", "own.ttf"): "font"} {
		if got := read(p); got != want {
			t.Errorf("%s: %q, want %q", p, got, want)
		}
	}
	if !strings.Contains(out, "skipped "+filepath.Join(target, "readers", "p.json")) || !strings.Contains(out, "wrote "+filepath.Join(target, "readers", "parent.json")) {
		t.Errorf("output: %s", out)
	}
	for _, p := range []string{"documents/guide", "exports", "feedback", "roles", "proofreaders"} {
		if _, err := os.Stat(filepath.Join(target, p)); err == nil {
			t.Errorf("%s was created", p)
		}
	}
	if code, _, _ := e.run("workspaces", "new", filepath.Join(e.work, "t2"), "--from", "nope", "--config", e.config); code != 2 {
		t.Errorf("an unknown donor: exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(e.work, "t2")); err == nil {
		t.Error("an unknown donor still made a folder")
	}
	// a folder works as the donor as well
	if code, _, errOut := e.run("workspaces", "new", filepath.Join(e.work, "t3"), "--from", donor, "--config", e.config); code != 0 {
		t.Errorf("--from a folder: %d %s", code, errOut)
	}
}
