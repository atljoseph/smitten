package docsmith

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/testutil"
)

// colorsWorkspace is a workspace with the doc guide v1 whose section calls swatch("x"); the
// manuscript defines nothing, so only work.smith.json can.
func colorsWorkspace(t *testing.T, e *env, workJSON string) string {
	t.Helper()
	ws := themeWorkspace(t, e, "col", "smith-default")
	put(t, filepath.Join(ws, "work.smith.json"), workJSON)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.typ"), "= G\n\n#include \"sections/010-a.typ\"\n")
	put(t, filepath.Join(ws, "documents", "guide", "v1", "sections", "010-a.typ"), "Text #text(fill: swatch(\"x\"))[colored] here.\n")
	return ws
}

func TestColorsNewWritesAndKeepsTheFile(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "col", "smith-default")
	put(t, filepath.Join(ws, "work.smith.json"), "{\n  \"theme\": \"smith-program\",\n  \"colors\": {\"accent\": \"#111111\", \"named\": {\"a\": \"#000001\"}},\n  \"srcDir\": \"documents\"\n}\n")
	args := func(a ...string) []string {
		return append(append([]string{"themes", "colors", "new"}, a...), "--workspace", ws, "--config", e.config)
	}
	if code, out, errOut := e.run(args("x", "#1757ac")...); code != 0 || !strings.Contains(out, "colors.named.x #1757ac") {
		t.Fatalf("%d %s%s", code, out, errOut)
	}
	want := "{\n  \"theme\": \"smith-program\",\n  \"colors\": {\n    \"accent\": \"#111111\",\n    \"named\": {\n      \"a\": \"#000001\",\n      \"x\": \"#1757ac\"\n    }\n  },\n  \"srcDir\": \"documents\"\n}\n"
	if b, _ := os.ReadFile(filepath.Join(ws, "work.smith.json")); string(b) != want {
		t.Errorf("work.smith.json:\n%s\nwant\n%s", b, want)
	}
	before, _ := os.ReadFile(filepath.Join(ws, "work.smith.json"))
	if code, _, errOut := e.run(args("x", "#000000")...); code != 1 || !strings.Contains(errOut, "already") || !strings.Contains(errOut, "nothing was changed") {
		t.Errorf("an existing name: %d %s", code, errOut)
	}
	if after, _ := os.ReadFile(filepath.Join(ws, "work.smith.json")); string(after) != string(before) {
		t.Error("an existing name changed the file")
	}
	for _, bad := range [][]string{{"X", "#123456"}, {"x y", "#123456"}, {"1x", "#123456"}, {"y", "blue"}, {"y", "#12345"}, {"y"}, {}} {
		if code, _, _ := e.run(args(bad...)...); code != 2 {
			t.Errorf("%v: exit %d", bad, code)
		}
	}
	if after, _ := os.ReadFile(filepath.Join(ws, "work.smith.json")); string(after) != string(before) {
		t.Error("a bad call changed the file")
	}
	// a workspace with no colors yet gets the key at the end
	put(t, filepath.Join(ws, "work.smith.json"), "{\"theme\": \"smith-program\"}\n")
	if code, _, errOut := e.run(args("n", "#abcdef")...); code != 0 {
		t.Fatal(errOut)
	}
	if b, _ := os.ReadFile(filepath.Join(ws, "work.smith.json")); string(b) != "{\n  \"theme\": \"smith-program\",\n  \"colors\": {\n    \"named\": {\n      \"n\": \"#abcdef\"\n    }\n  }\n}\n" {
		t.Errorf("%s", b)
	}
}

func TestColorsNewFromACopiesTheManuscriptColors(t *testing.T) {
	e := newEnv(t)
	ws := themeWorkspace(t, e, "col", "smith-default")
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"), `{"title":"G","colors":{"named":{"red":"#aa0000","blue":"#0000aa"}}}`)
	put(t, filepath.Join(ws, "documents", "guide", "v2", "manuscript.smith.json"), `{"title":"G","colors":{"named":{"green":"#00aa00"}}}`)
	put(t, filepath.Join(ws, "documents", "guide", "doc.smith.json"), `{"current": "v1"}`)
	read := func() string { b, _ := os.ReadFile(filepath.Join(ws, "work.smith.json")); return string(b) }
	run := func(a ...string) (int, string, string) {
		return e.run(append(append([]string{"themes", "colors", "new"}, a...), "--workspace", ws, "--config", e.config)...)
	}
	if code, _, errOut := run("--from", "guide", "red"); code != 0 {
		t.Fatal(errOut)
	}
	if got := read(); !strings.Contains(got, `"red": "#aa0000"`) || strings.Contains(got, "blue") {
		t.Errorf("one name: %s", got)
	}
	if code, _, errOut := run("--from", "guide"); code != 1 || !strings.Contains(errOut, "red") {
		t.Errorf("all names, red already there: %d %s", code, errOut)
	}
	if strings.Contains(read(), "blue") {
		t.Error("a refused call wrote part of the colors")
	}
	if code, _, errOut := run("--from", "guide/v2"); code != 0 || !strings.Contains(read(), `"green": "#00aa00"`) {
		t.Errorf("a version: %d %s %s", code, errOut, read())
	}
	if code, _, errOut := run("--from", "guide", "blue", "nope"); code != 2 || !strings.Contains(errOut, "nope") {
		t.Errorf("a name the donor lacks: %d %s", code, errOut)
	}
	if code, _, _ := run("--from", "nodoc"); code != 2 {
		t.Errorf("no doc: exit %d", code)
	}
	if code, _, _ := run("--from", "guide/v9"); code != 2 {
		t.Errorf("no version: exit %d", code)
	}
	if code, _, _ := run("--from", "guide", "blue"); code != 0 || !strings.Contains(read(), `"blue": "#0000aa"`) {
		t.Errorf("blue: %s", read())
	}
}

func TestColorsListShowsWorkspaceColorsAndTheDocsThatUseThem(t *testing.T) {
	e := newEnv(t)
	ws := colorsWorkspace(t, e, `{"colors":{"accent":"#111111","named":{"x":"#1757ac","unused":"#222222","mine":"#333333"}}}`)
	// a second version defines x itself, so it does not use the workspace's x
	put(t, filepath.Join(ws, "documents", "guide", "v2", "manuscript.smith.json"), `{"title":"G","colors":{"named":{"x":"#999999"}}}`)
	put(t, filepath.Join(ws, "documents", "guide", "v2", "manuscript.typ"), "= G\n\n#include \"sections/010-a.typ\"\n")
	put(t, filepath.Join(ws, "documents", "guide", "v2", "sections", "010-a.typ"), "#swatch(\"x\")\n")
	// a file nothing includes is not read
	put(t, filepath.Join(ws, "documents", "guide", "v1", "sections", "090-dead.typ"), "#swatch(\"mine\")\n")
	code, out, errOut := e.run("themes", "colors", "list", "--workspace", ws, "--config", e.config)
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	_, block, _ := strings.Cut(out, "== workspace col\n")
	for _, want := range []string{
		"accent  #111111  work.smith.json  applies to every doc whose manuscript does not set it\n",
		"x  #1757ac  work.smith.json  used by: guide/v1\n",
		"unused  #222222  work.smith.json  used by: no doc\n",
		"mine  #333333  work.smith.json  used by: no doc\n",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("the workspace block lacks %q:\n%s", want, block)
		}
	}
	if code, out, _ := e.run("themes", "colors", "list", "--workspace", ws, "--json", "--config", e.config); code != 0 || !strings.Contains(out, `"value":"#1757ac","source":"work.smith.json","usedBy":["guide/v1"]`) {
		t.Errorf("--json: %d %s", code, out)
	}
}

// A color only work.smith.json defines is a swatch for every doc of the workspace: vet is clean and
// the pdf exports; take it out and vet reports unknown-swatch.
func TestWorkspaceColorServesSwatchInVetAndExport(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := colorsWorkspace(t, e, `{"colors":{"named":{"x":"#1757ac"}}}`)
	vet := func() (int, string) {
		code, out, errOut := e.run("vet", "guide", "--workspace", ws, "--config", e.config)
		return code, out + errOut
	}
	if code, out := vet(); code != 0 {
		t.Fatalf("vet: %d %s", code, out)
	}
	o := filepath.Join(e.work, "out")
	if code, so, se := e.run("export", "guide", "--format", "pdf", "--out", o, "--workspace", ws, "--config", e.config); code != 0 {
		t.Fatalf("export: %d %s%s", code, so, se)
	}
	if st, err := os.Stat(filepath.Join(o, "guide", "v1", "guide.pdf")); err != nil || st.Size() == 0 {
		t.Errorf("no pdf: %v", err)
	}
	put(t, filepath.Join(ws, "work.smith.json"), `{}`)
	if code, out := vet(); code != 1 || !strings.Contains(out, "unknown-swatch") || !strings.Contains(out, `swatch("x")`) {
		t.Errorf("without x: %d %s", code, out)
	}
	// work.smith.json is checked like a manuscript, and the finding names it
	put(t, filepath.Join(ws, "work.smith.json"), `{"colors":{"accent":"red","named":{"Bad":"#123456","x":"#12345"}}}`)
	code, out := vet()
	if code != 1 || strings.Count(out, "work.smith.json") < 3 || !strings.Contains(out, "bad-option") {
		t.Errorf("bad workspace colors: %d %s", code, out)
	}
}
