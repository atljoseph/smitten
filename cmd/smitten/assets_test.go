package smitten

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/imageedit"
	"smitten/internal/testutil"
)

// assetWorkspace is a workspace with the doc guide in two versions. v1 has its own assets folder
// (a cat with an entry, a dog with none), a QR code by link name and one by URL; the workspace
// declares shared (one logo with an entry) and the doc declares docpics (empty).
func assetWorkspace(t *testing.T, e *env) string {
	t.Helper()
	ws := themeWorkspace(t, e, "pic", "smit-default")
	g := filepath.Join(ws, "documents", "guide")
	put(t, filepath.Join(ws, "work.smit.json"), `{"assets":[{"alias":"shared","path":"shared"}]}`)
	put(t, filepath.Join(ws, "shared", "logo.png"), "x")
	put(t, filepath.Join(ws, "shared", "assets.smit.json"), `{"logo.png":{"alt":"The club logo","license":"CC-BY"}}`)
	put(t, filepath.Join(g, "doc.smit.json"), `{"current":"v1","assets":[{"alias":"docpics","path":"pics"}]}`)
	if err := os.MkdirAll(filepath.Join(g, "pics"), 0o755); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(g, "v1", "manuscript.smit.json"), `{"title":"G","assets":[{"alias":"local","path":"assets"}],"links":{"site":"https://example.org/a"}}`)
	put(t, filepath.Join(g, "v1", "manuscript.typ"), "= G\n\n#qr(\"site\")\n\n#include \"sections/one.typ\"\n")
	put(t, filepath.Join(g, "v1", "sections", "one.typ"), "== One\n\ntext\n\n#pic(\"qr:https://x.org/lit\")\n#qr(\"nolink\")\n")
	put(t, filepath.Join(g, "v1", "assets", "cat.png"), "x")
	put(t, filepath.Join(g, "v1", "assets", "dog.png"), "x")
	put(t, filepath.Join(g, "v1", "assets", "assets.smit.json"), `{"cat.png":{"alt":"A cat on a mat","caption":"Sleepy","source":"Own photo"}}`)
	put(t, filepath.Join(g, "v2", "manuscript.smit.json"), `{"title":"G2"}`)
	put(t, filepath.Join(g, "v2", "manuscript.typ"), "= G2\n\n#qr(\"https://y.org\")\n")
	return ws
}

func TestAssetsList(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	run := func(a ...string) string {
		t.Helper()
		code, out, errOut := e.run(append(a, "--workspace", ws, "--config", e.config)...)
		if code != 0 {
			t.Fatalf("%v: %d %s", a, code, errOut)
		}
		return out
	}
	want := "ALIAS  SET BY  SET IN  IMAGES  ENTRIES  FOLDER\n" +
		"shared  work.smit.json  1  1  shared\n" +
		"docpics  guide  doc.smit.json  0  0  documents/guide/pics\n" +
		"local  guide/v1  manuscript.smit.json  2  1  documents/guide/v1/assets\n\n" +
		"Run smitten image list for the pictures in them.\n"
	if got := testutil.Cells(run("assets", "list")); got != want {
		t.Errorf("assets list:\n%s\nwant\n%s", got, want)
	}
	if got := run("assets", "list", "--doc", "guide/v2"); strings.Contains(got, "local") || strings.Contains(got, "manuscript.smit.json") || !strings.Contains(got, "shared") {
		t.Errorf("--doc guide/v2 reads only that version, which has no folder of its own:\n%s", got)
	}
	if got := run("assets", "list", "--doc", "guide"); !strings.Contains(got, "guide/v1") {
		t.Errorf("--doc guide is the current version:\n%s", got)
	}
	var rows []struct {
		Alias, Folder, Tier, Doc, Version string
		Images, Entries                   int
	}
	if err := json.Unmarshal([]byte(run("assets", "list", "--json")), &rows); err != nil || len(rows) != 3 || rows[2].Alias != "local" || rows[2].Tier != "manuscript" || rows[2].Images != 2 || rows[2].Entries != 1 || rows[2].Version != "v1" {
		t.Errorf("json: %v %+v", err, rows)
	}
	if code, out, _ := e.run("assets", "list", "--all-workspaces", "--config", e.config); code != 0 || !strings.HasPrefix(out, "== workspace pic\nALIAS ") {
		t.Errorf("--all-workspaces: %d %q", code, out)
	}
	if code, out, _ := e.run("assets", "list", "--all-workspaces", "--json", "--config", e.config); code != 0 || !strings.Contains(out, `"workspace":"pic"`) {
		t.Errorf("--all-workspaces --json: %d %q", code, out)
	}
	for _, args := range [][]string{{"assets", "list", "--all-workspaces", "--doc", "guide"}, {"assets", "list", "extra"}, {"assets", "list", "--doc", "nodoc"}, {"assets", "search"}} {
		if code, _, _ := e.run(append(args, "--workspace", ws, "--config", e.config)...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
}

func TestAssetsNew(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	run := func(a ...string) (int, string, string) {
		return e.run(append(a, "--workspace", ws, "--config", e.config)...)
	}
	g := filepath.Join(ws, "documents", "guide")
	folder := filepath.Join(ws, "brand")
	if code, out, errOut := run("assets", "new", "brand", folder); code != 0 || !strings.Contains(out, "work.smit.json") {
		t.Fatalf("%d %q %s", code, out, errOut)
	}
	if got := readFile(t, folder, "assets.smit.json"); got != "{}\n" {
		t.Errorf("the new folder holds %q", got)
	}
	var w struct {
		Assets []struct{ Alias, Path string }
	}
	if err := json.Unmarshal([]byte(readFile(t, ws, "work.smit.json")), &w); err != nil || len(w.Assets) != 2 || w.Assets[0].Alias != "shared" || w.Assets[1].Alias != "brand" || w.Assets[1].Path != "brand" {
		t.Errorf("work.smit.json: %v %+v", err, w)
	}
	// an existing folder keeps its assets.smit.json; --doc <doc> and --doc <doc>/<version> pick the file
	if code, _, errOut := run("assets", "new", "extra", filepath.Join(g, "v1", "assets"), "--doc", "guide/v1"); code != 0 {
		t.Fatal(errOut)
	}
	if got := readFile(t, g, "v1", "assets", "assets.smit.json"); !strings.Contains(got, "A cat on a mat") {
		t.Errorf("an existing assets.smit.json was replaced: %s", got)
	}
	if got := readFile(t, g, "v1", "manuscript.smit.json"); !strings.Contains(got, `"alias": "extra"`) || !strings.Contains(got, `"path": "assets"`) || !strings.Contains(got, `"alias": "local"`) {
		t.Errorf("manuscript.smit.json, the path is relative to it: %s", got)
	}
	if code, _, errOut := run("assets", "new", "more", filepath.Join(g, "more"), "--doc", "guide"); code != 0 {
		t.Fatal(errOut)
	}
	if got := readFile(t, g, "doc.smit.json"); !strings.Contains(got, `"current": "v1"`) || !strings.Contains(got, `"alias": "more"`) || !strings.Contains(got, `"path": "more"`) {
		t.Errorf("doc.smit.json: %s", got)
	}
	// the new alias is listed, and a refusal changes nothing
	if code, out, _ := run("assets", "list"); code != 0 || !strings.Contains(testutil.Cells(out), "brand  work.smit.json  0  0  brand\n") {
		t.Errorf("list after new: %d %s", code, out)
	}
	before := readFile(t, ws, "work.smit.json")
	for _, alias := range []string{"smitten", "sections", "_stage", "brand", "shared"} {
		if code, _, errOut := run("assets", "new", alias, filepath.Join(ws, "again")); code != 1 || errOut == "" {
			t.Errorf("%s: exit %d %q", alias, code, errOut)
		}
	}
	if readFile(t, ws, "work.smit.json") != before {
		t.Error("a refused alias changed work.smit.json")
	}
	if _, err := os.Stat(filepath.Join(ws, "again")); err == nil {
		t.Error("a refused alias made the folder")
	}
	for _, args := range [][]string{{"assets", "new", "x"}, {"assets", "new", "x", "y", "--doc", "nodoc"}, {"assets", "new", "x", "y", "--doc", "guide/v9"}, {"assets", "new", "a/b", "y"}} {
		if code, _, _ := run(args...); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
}

func TestImageList(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	run := func(a ...string) string {
		t.Helper()
		code, out, errOut := e.run(append(a, "--workspace", ws, "--config", e.config)...)
		if code != 0 {
			t.Fatalf("%v: %d %s", a, code, errOut)
		}
		return out
	}
	all := testutil.Cells(run("image", "list", "--doc", "guide/v1"))
	want := "DOC  PICTURE  ALT TEXT\nguide/v1  local/cat.png  A cat on a mat\nguide/v1  local/dog.png  (no entry in assets.smit.json)\nguide/v1  shared/logo.png  The club logo\n"
	if all != want {
		t.Errorf("image list:\n%s\nwant\n%s", all, want)
	}
	for words, wantLine := range map[string]string{"MAT": "local/cat.png", "own photo": "local/cat.png", "cc-by": "shared/logo.png", "sleepy": "local/cat.png", "dog.png": "local/dog.png"} {
		args := append([]string{"image", "list", "--doc", "guide/v1"}, strings.Fields(words)...)
		if got := run(args...); strings.Count(got, "\n") != 2 || !strings.Contains(got, wantLine) {
			t.Errorf("words %q:\n%s", words, got)
		}
	}
	if code, out, se := e.run("image", "list", "cat", "dog", "--workspace", ws, "--config", e.config); code != 0 || out != "" || se != "image list: no pictures with \"cat dog\"\n" {
		t.Errorf("every word must match one picture: %d %q %q", code, out, se)
	}
	if code, out, se := e.run("image", "list", "cat", "dog", "--json", "--workspace", ws, "--config", e.config); code != 0 || out != "[]\n" || se != "" {
		t.Errorf("no match with --json: %d %q %q", code, out, se)
	}
	if got := run("image", "list", "--json", "club"); !strings.Contains(got, `"alias":"shared","file":"logo.png","docs":["guide/v1","guide/v2"],"alt":"The club logo"`) || !strings.Contains(got, `"license":"CC-BY"`) || !strings.HasPrefix(got, "[") {
		t.Errorf("json: %s", got)
	}
	// a folder both versions use is listed once, with each version named
	want = "DOC  PICTURE  ALT TEXT\nguide/v1 and 1 more  shared/logo.png  The club logo\n\nshared of guide/v1 is also in guide/v2\n"
	if got := testutil.Cells(run("image", "list", "logo")); got != want {
		t.Errorf("a shared picture:\n%s\nwant\n%s", got, want)
	}
	if got := run("image", "list", "--json", "logo"); strings.Count(got, `"file"`) != 1 || !strings.Contains(got, `"docs":["guide/v1","guide/v2"]`) {
		t.Errorf("a shared picture, json: %s", got)
	}
	// long alt text is cut in the table, found by its last word, and whole in --json
	long := strings.Repeat("a long tale of a cat ", 8) + "zebra"
	put(t, filepath.Join(ws, "shared", "assets.smit.json"), `{"logo.png":{"alt":"`+long+`"}}`)
	if got := run("image", "list", "zebra", "--doc", "guide/v1"); !strings.Contains(got, "…\n") || strings.Contains(got, "zebra") {
		t.Errorf("long alt text is not cut: %s", got)
	}
	if got := run("image", "list", "zebra", "--json"); !strings.Contains(got, long) {
		t.Errorf("--json has all of the alt text: %s", got)
	}
}

// writePNG writes a real w x h PNG, so show can read its size.
func writePNG(t *testing.T, path string, w, h int) int64 {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	st, _ := f.Stat()
	return st.Size()
}

func TestImageShow(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	cat := filepath.Join(ws, "documents", "guide", "v1", "assets", "cat.png")
	size := writePNG(t, cat, 3, 2)
	run := func(a ...string) (int, string, string) {
		return e.run(append(a, "--workspace", ws, "--config", e.config)...)
	}
	code, out, errOut := run("image", "show", "local/cat.png", "--doc", "guide/v1")
	want := "local/cat.png\n  alt: A cat on a mat\n  caption: Sleepy\n  source: Own photo\n  path: " + cat + "\n  bytes: " + strconv.FormatInt(size, 10) + "\n  size: 3 x 2 pixels\n  format: png\n"
	if code != 0 || out != want {
		t.Errorf("show:\n%s%s\nwant\n%s", out, errOut, want)
	}
	if code, out, _ := run("image", "show", "local/dog.png", "--doc", "guide/v1"); code != 0 || !strings.Contains(out, "entry: none in assets.smit.json") || !strings.Contains(out, "bytes: 1\n") || strings.Contains(out, "size:") {
		t.Errorf("a picture with no entry, whose size is not read: %d %s", code, out)
	}
	code, out, _ = run("image", "show", "local/cat.png", "--doc", "guide/v1", "--json")
	var j struct {
		Alias, File, Format string
		Bytes               int64
		Width, Height       int
		Entry               map[string]string
	}
	if err := json.Unmarshal([]byte(out), &j); code != 0 || err != nil || j.Width != 3 || j.Height != 2 || j.Entry["alt"] != "A cat on a mat" || j.Bytes != size || j.Format != "png" {
		t.Errorf("json: %d %v %s", code, err, out)
	}
	for _, a := range [][]string{{"image", "show", "local/nofile.png", "--doc", "guide/v1"}, {"image", "show", "shared/nofile.png"}} {
		if code, _, _ := run(a...); code != 1 {
			t.Errorf("%v: exit %d", a, code)
		}
	}
	for _, a := range [][]string{{"image", "show", "local/cat.png"}, {"image", "show", "cat.png"}, {"image", "show"}} {
		if code, _, _ := run(a...); code != 2 {
			t.Errorf("%v: exit %d", a, code)
		}
	}
}

func TestImageAdd(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	run := func(a ...string) (int, string, string) {
		return e.run(append(a, "--workspace", ws, "--config", e.config)...)
	}
	photo := filepath.Join(e.work, "incoming", "photo.png")
	size := writePNG(t, photo, 4, 4)
	meta := filepath.Join(ws, "shared", "assets.smit.json")
	if code, _, errOut := run("image", "add", photo, "shared", "--alt", "A photo", "--caption", "Nice", "--license", "CC0"); code != 0 {
		t.Fatal(errOut)
	}
	if st, err := os.Stat(filepath.Join(ws, "shared", "photo.png")); err != nil || st.Size() != size {
		t.Errorf("the file was not copied: %v", err)
	}
	var m map[string]map[string]string
	if err := json.Unmarshal([]byte(readFile(t, meta)), &m); err != nil || m["photo.png"]["alt"] != "A photo" || m["photo.png"]["caption"] != "Nice" || m["photo.png"]["license"] != "CC0" || m["logo.png"]["alt"] != "The club logo" || len(m["photo.png"]) != 3 {
		t.Errorf("assets.smit.json: %v %v", err, m)
	}
	if code, out, _ := run("image", "list", "--doc", "guide/v1", "nice"); code != 0 || !strings.HasSuffix(out, "\nguide/v1  shared/photo.png  A photo\n") {
		t.Errorf("the added picture is listed: %d %q", code, out)
	}
	// the version's own folder, through --doc, and an empty alt is legal
	other := filepath.Join(e.work, "incoming", "other.png")
	writePNG(t, other, 1, 1)
	if code, _, errOut := run("image", "add", other, "local", "--alt", "", "--doc", "guide/v1"); code != 0 {
		t.Fatal(errOut)
	}
	if got := readFile(t, ws, "documents", "guide", "v1", "assets", "assets.smit.json"); !strings.Contains(got, `"other.png": {`) || !strings.Contains(got, `"alt": ""`) {
		t.Errorf("empty alt: %s", got)
	}
	// refusals write nothing
	before := readFile(t, meta)
	put(t, filepath.Join(ws, "shared", "assets.smit.json"), `{"ghost.png":{"alt":"x"},"logo.png":{"alt":"The club logo"}}`)
	before = readFile(t, meta)
	ghost := filepath.Join(e.work, "incoming", "ghost.png")
	writePNG(t, ghost, 1, 1)
	logo := filepath.Join(e.work, "incoming", "logo.png")
	writePNG(t, logo, 1, 1)
	notImage := filepath.Join(e.work, "incoming", "notes.txt")
	put(t, notImage, "x")
	dog := filepath.Join(e.work, "incoming", "dog.png")
	writePNG(t, dog, 1, 1)
	if code, _, _ := run("image", "add", dog, "local", "--alt", "x", "--doc", "guide/v1"); code != 1 {
		t.Errorf("a file name already in the folder, with no entry: exit %d", code)
	}
	if got := readFile(t, ws, "documents", "guide", "v1", "assets", "dog.png"); got != "x" {
		t.Error("the file already in the folder was overwritten")
	}
	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{"image", "add", ghost, "shared", "--alt", "x"}, 1},
		{[]string{"image", "add", logo, "shared", "--alt", "x"}, 1},
		{[]string{"image", "add", photo, "shared"}, 2},
		{[]string{"image", "add", notImage, "shared", "--alt", "x"}, 2},
		{[]string{"image", "add", filepath.Join(e.work, "nope.png"), "shared", "--alt", "x"}, 2},
		{[]string{"image", "add", photo, "nowhere", "--alt", "x"}, 2},
		{[]string{"image", "add", photo, "local", "--alt", "x"}, 2},
		{[]string{"image", "new", "shared/logo.png", "--alt", "x"}, 2},
	} {
		if code, _, _ := run(c.args...); code != c.code {
			t.Errorf("%v: exit %d, want %d", c.args[1:], code, c.code)
		}
	}
	if readFile(t, meta) != before {
		t.Error("a refused add changed assets.smit.json")
	}
	if _, err := os.Stat(filepath.Join(ws, "shared", "ghost.png")); err == nil {
		t.Error("a refused add copied the file")
	}
}

func TestImageUpdate(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	run := func(a ...string) (int, string, string) {
		return e.run(append(a, "--workspace", ws, "--config", e.config, "--doc", "guide/v1")...)
	}
	meta := filepath.Join(ws, "documents", "guide", "v1", "assets", "assets.smit.json")
	put(t, meta, `{"cat.png":{"alt":"A cat","caption":"Sleepy","source":"Own","generated":{"brief":"b"}},"dog.png":{"alt":"A dog"}}`)
	if code, _, errOut := run("image", "update", "local/cat.png", "--caption", "Awake", "--source", "", "--license", "MIT"); code != 0 {
		t.Fatal(errOut)
	}
	var m map[string]map[string]any
	if err := json.Unmarshal([]byte(readFile(t, meta)), &m); err != nil {
		t.Fatal(err)
	}
	c := m["cat.png"]
	if _, has := c["source"]; has || c["caption"] != "Awake" || c["license"] != "MIT" || c["alt"] != "A cat" || c["generated"] == nil || m["dog.png"]["alt"] != "A dog" {
		t.Errorf("only the fields given change: %v", m)
	}
	if code, _, _ := run("image", "update", "local/cat.png", "--alt", ""); code != 0 {
		t.Error("--alt \"\" is allowed")
	}
	if got := readFile(t, meta); !strings.Contains(got, `"alt": ""`) {
		t.Errorf("empty alt kept: %s", got)
	}
	before := readFile(t, meta)
	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{"image", "update", "local/cat.png"}, 2},
		{[]string{"image", "update", "local/nofile.png", "--alt", "x"}, 1},
		{[]string{"image", "update", "nowhere/cat.png", "--alt", "x"}, 2},
		{[]string{"image", "update", "cat.png", "--alt", "x"}, 2},
	} {
		if code, _, _ := run(c.args...); code != c.code {
			t.Errorf("%v: exit %d, want %d", c.args[1:], code, c.code)
		}
	}
	if readFile(t, meta) != before {
		t.Error("a refused update changed the file")
	}
}

func TestImageRemove(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	run := func(a ...string) (int, string, string) {
		return e.run(append(a, "--workspace", ws, "--config", e.config, "--doc", "guide/v1")...)
	}
	v1 := filepath.Join(ws, "documents", "guide", "v1")
	put(t, filepath.Join(v1, "sections", "one.typ"), "== One\n\ntext\n\n#pic(\"local/cat.png\")\n\n#pic(\"dog.png\")\n")
	put(t, filepath.Join(ws, "documents", "guide", "v2", "manuscript.typ"), "= G2\n\n#pic(\"local/cat.png\")\n")
	meta := filepath.Join(v1, "assets", "assets.smit.json")
	before := readFile(t, meta)
	code, _, errOut := run("image", "remove", "local/cat.png")
	if code != 1 || !strings.Contains(errOut, "guide/v1  sections/one.typ:5") || strings.Contains(errOut, "guide/v2") || readFile(t, meta) != before {
		t.Errorf("a drawn picture is refused: %d %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(v1, "assets", "cat.png")); err != nil {
		t.Error("a refused remove deleted the file")
	}
	if code, _, errOut := run("image", "remove", "local/dog.png"); code != 1 || !strings.Contains(errOut, "guide/v1  sections/one.typ:7") {
		t.Errorf("a bare name counts as a use: %d %s", code, errOut)
	}
	put(t, filepath.Join(v1, "sections", "one.typ"), "== One\n\ntext\n")
	if code, out, errOut := run("image", "remove", "local/dog.png"); code != 0 || !strings.Contains(out, "removed local/dog.png") {
		t.Fatalf("%d %q %s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(v1, "assets", "dog.png")); err == nil {
		t.Error("the file was not deleted")
	}
	if got := readFile(t, meta); strings.Contains(got, "dog.png") || !strings.Contains(got, "A cat on a mat") {
		t.Errorf("only dog's entry goes: %s", got)
	}
	if code, _, _ := run("image", "remove", "local/dog.png"); code != 1 {
		t.Errorf("a second remove: exit %d", code)
	}
}

// A path that leaves the folder of the alias is refused, and remove deletes a picture and nothing else.
func TestImageStaysInItsFolder(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	v1 := filepath.Join(ws, "documents", "guide", "v1")
	put(t, filepath.Join(v1, "beside.png"), "x")
	put(t, filepath.Join(v1, "assets", "sub", "in.png"), "x")
	put(t, filepath.Join(v1, "assets", "notes.txt"), "x")
	run := func(a ...string) (int, string, string) {
		return e.run(append(a, "--workspace", ws, "--config", e.config, "--doc", "guide/v1")...)
	}
	for _, file := range []string{"../beside.png", "sub/../../beside.png", "../manuscript.typ", "./cat.png", "sub//in.png", "sub/../cat.png", "..", `..\beside.png`} {
		for _, verb := range [][]string{{"show"}, {"update", "--alt", "x"}, {"remove"}} {
			if code, _, errOut := run(append([]string{"image", verb[0], "local/" + file}, verb[1:]...)...); code != 2 || !strings.Contains(errOut, "folder") {
				t.Errorf("image %s local/%s: exit %d %s", verb[0], file, code, errOut)
			}
		}
	}
	for _, file := range []string{"assets.smit.json", "notes.txt"} {
		if code, _, errOut := run("image", "remove", "local/"+file); code != 2 || !strings.Contains(errOut, "not an image file") {
			t.Errorf("image remove local/%s: exit %d %s", file, code, errOut)
		}
	}
	for _, p := range []string{"beside.png", "manuscript.typ", "assets/cat.png", "assets/sub/in.png", "assets/assets.smit.json", "assets/notes.txt"} {
		if _, err := os.Stat(filepath.Join(v1, filepath.FromSlash(p))); err != nil {
			t.Errorf("%s was deleted", p)
		}
	}
	if code, _, errOut := run("image", "remove", "local/sub/in.png"); code != 0 {
		t.Errorf("a picture in a folder inside: exit %d %s", code, errOut)
	}
}

// A picture in a folder inside the alias's has its entry in the assets.smit.json beside it, the one export
// and vet read. The file of the folder above is left alone.
func TestImageInAFolderInside(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	assets := filepath.Join(ws, "documents", "guide", "v1", "assets")
	put(t, filepath.Join(assets, "sub", "cat.png"), "x")
	put(t, filepath.Join(assets, "sub", "assets.smit.json"), `{"cat.png":{"alt":"A cat in a box"},"dog.png":{"alt":"Stays"}}`)
	above := readFile(t, assets, "assets.smit.json")
	run := func(a ...string) (int, string, string) {
		return e.run(append(a, "--workspace", ws, "--config", e.config, "--doc", "guide/v1")...)
	}
	for _, more := range [][]string{nil, {"--json"}} {
		if code, out, errOut := run(append([]string{"image", "show", "local/sub/cat.png"}, more...)...); code != 0 || !strings.Contains(out, "A cat in a box") {
			t.Errorf("show %v: exit %d %q %s", more, code, out, errOut)
		}
	}
	if code, _, errOut := run("image", "update", "local/sub/cat.png", "--alt", "A cat in a bag"); code != 0 || !strings.Contains(readFile(t, assets, "sub", "assets.smit.json"), "A cat in a bag") {
		t.Errorf("update: exit %d %s", code, errOut)
	}
	if code, _, errOut := run("image", "remove", "local/Sub/cat.png"); code != 1 || !strings.Contains(readFile(t, assets, "sub", "assets.smit.json"), "A cat in a bag") {
		t.Errorf("a folder in the wrong case: exit %d %s", code, errOut)
	}
	if code, _, errOut := run("image", "remove", "local/sub/cat.png"); code != 0 {
		t.Errorf("remove: exit %d %s", code, errOut)
	}
	if got := readFile(t, assets, "sub", "assets.smit.json"); strings.Contains(got, "cat.png") || !strings.Contains(got, "Stays") {
		t.Errorf("only the cat's entry goes: %s", got)
	}
	if got := readFile(t, assets, "assets.smit.json"); got != above {
		t.Errorf("the file of the folder above changed: %s", got)
	}
}

// Only a #pic that draws the picture keeps it: one in a comment or a code sample does not, one written
// over two lines does.
func TestImageRemoveCountsOnlyWhatIsDrawn(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	one := filepath.Join(ws, "documents", "guide", "v1", "sections", "one.typ")
	remove := func() (int, string) {
		code, _, errOut := e.run("image", "remove", "local/cat.png", "--workspace", ws, "--config", e.config, "--doc", "guide/v1")
		return code, errOut
	}
	put(t, one, "== One\n\n#pic(\n  \"cat.png\",\n)\n")
	if code, errOut := remove(); code != 1 || !strings.Contains(errOut, "sections/one.typ:3") {
		t.Errorf("a call over two lines: exit %d %s", code, errOut)
	}
	put(t, one, "== One\n\n// #pic(\"cat.png\")\n/* #pic(\"cat.png\") */\n\n`#pic(\"cat.png\")`\n\n```typ\n#pic(\"cat.png\")\n```\n")
	if code, errOut := remove(); code != 0 {
		t.Errorf("nothing draws it: exit %d %s", code, errOut)
	}
}

// Only a missing assets.smit.json is an empty one. One that cannot be read stops the change, or the
// alt text of every picture in the folder would be lost.
func TestImageAddKeepsEntriesItCannotRead(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("a file nobody may read cannot be made here")
	}
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	photo := filepath.Join(e.work, "incoming", "photo.png")
	writePNG(t, photo, 1, 1)
	meta := filepath.Join(ws, "shared", "assets.smit.json")
	before := readFile(t, meta)
	if err := os.Chmod(meta, 0); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := e.run("image", "add", photo, "shared", "--alt", "A photo", "--workspace", ws, "--config", e.config)
	os.Chmod(meta, 0o644)
	if got := readFile(t, meta); code != 2 || !strings.Contains(errOut, "cannot read") || got != before {
		t.Errorf("exit %d %s\n%s", code, errOut, got)
	}
	if _, err := os.Stat(filepath.Join(ws, "shared", "photo.png")); err == nil {
		t.Error("the picture was copied with no entry")
	}
}

// Pictures added at the same time each keep their entry, and no lock is left behind.
func TestImageAddAtTheSameTime(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	const n = 20
	var wg sync.WaitGroup
	for i := range n {
		photo := filepath.Join(e.work, "incoming", fmt.Sprintf("photo-%d.png", i))
		writePNG(t, photo, 1, 1)
		wg.Add(1)
		go func() {
			defer wg.Done()
			var errOut bytes.Buffer
			c := cli.IO{Stdout: io.Discard, Stderr: &errOut, WorkDir: e.work, HomeDir: e.work, ConfigDir: e.work}
			if code := imageedit.RunAdd([]string{photo, "docpics", "--alt", fmt.Sprint("Photo ", i), "--workspace", ws, "--config", e.config, "--doc", "guide"}, c); code != 0 {
				t.Errorf("photo %d: exit %d %s", i, code, errOut.String())
			}
		}()
	}
	wg.Wait()
	dir := filepath.Join(ws, "documents", "guide", "pics")
	var m map[string]map[string]string
	if err := json.Unmarshal([]byte(readFile(t, dir, "assets.smit.json")), &m); err != nil || len(m) != n {
		t.Errorf("%d entries, want %d: %v", len(m), n, err)
	}
	if ents, _ := os.ReadDir(dir); len(ents) != n+1 {
		t.Errorf("%d files, want the pictures and assets.smit.json", len(ents))
	}
}

func TestQRList(t *testing.T) {
	e := newEnv(t)
	ws := assetWorkspace(t, e)
	run := func(a ...string) string {
		t.Helper()
		code, out, errOut := e.run(append(a, "--workspace", ws, "--config", e.config)...)
		if code != 0 {
			t.Fatalf("%v: %d %s", a, code, errOut)
		}
		return out
	}
	want := "DOC  WHERE  NAME  LINK\n" +
		"guide/v1  manuscript.typ:3  site  https://example.org/a\n" +
		"guide/v1  sections/one.typ:5  https://x.org/lit\n" +
		"guide/v1  sections/one.typ:6  nolink  (not in links)\n" +
		"guide/v2  manuscript.typ:3  https://y.org\n"
	if got := testutil.Cells(run("qr", "list")); got != want {
		t.Errorf("qr list:\n%s\nwant\n%s", got, want)
	}
	for _, word := range []string{"EXAMPLE.org", "site"} { // in the URL, in the name
		if got := testutil.Cells(run("qr", "list", word)); got != "DOC  WHERE  NAME  LINK\nguide/v1  manuscript.typ:3  site  https://example.org/a\n" {
			t.Errorf("%s: %q", word, got)
		}
	}
	if got := testutil.Cells(run("qr", "list", "--doc", "guide/v2")); got != "DOC  WHERE  LINK\nguide/v2  manuscript.typ:3  https://y.org\n" {
		t.Errorf("--doc: %q", got)
	}
	var rows []struct {
		Doc, Version, Name, URL, File string
		Line                          int
	}
	if err := json.Unmarshal([]byte(run("qr", "list", "--json")), &rows); err != nil || len(rows) != 4 || rows[0].Name != "site" || rows[0].URL != "https://example.org/a" || rows[1].Name != "" || rows[1].File != "sections/one.typ" || rows[1].Line != 5 {
		t.Errorf("json: %v %+v", err, rows)
	}
	if code, _, _ := e.run("qr", "list", "--all-workspaces", "--doc", "guide", "--config", e.config); code != 2 {
		t.Errorf("--all-workspaces with --doc: %d", code)
	}
}

func TestAssetsManpageNamesImageAndQR(t *testing.T) {
	e := newEnv(t)
	code, out, errOut := e.run("assets", "man")
	if code != 0 {
		t.Fatalf("%d %s", code, errOut)
	}
	for _, want := range []string{"smitten image man", "smitten qr man", "assets new", "alias-clash", "captionLong", "reserved"} {
		if !strings.Contains(out, want) {
			t.Errorf("the assets man does not mention %q", want)
		}
	}
}

func TestImageIsAGroupOfVerbs(t *testing.T) {
	e := newEnv(t)
	if tree := commandsTree(t); !strings.Contains(tree, "├── image          list{jwad} · show{jwd} · add{alt! dw} · update{dw} · remove{dw} · convert{out!}\n│   ├── qr             list{jwad} · encode{out!} · decode{j}\n") {
		t.Errorf("the tree lacks the image line above qr:\n%s", tree)
	}
	if code, _, se := e.run("image"); code != 2 || !strings.Contains(se, "usage: smitten image <list|show|add|update|remove|convert|man>") {
		t.Errorf("bare image: %d %q", code, se)
	}
}

// install, image and qr have a man built from their commands' own usage and summary lines.
func TestInstallImageQRManpages(t *testing.T) {
	e := newEnv(t)
	for noun, wants := range map[string][]string{
		"install": {"# Install", "smitten install agent <system> <folder>", "## Systems", "claude"},
		"image":   {"# Image", "smitten image list", "smitten image show <alias>/<file>", "smitten image add <file> <alias> --alt", "smitten image update", "smitten image remove", "smitten image convert <file> --out <file.png or .jpg>", "names each file:line"},
		"qr":      {"# Qr", "smitten qr list", "smitten qr encode <text> --out <file.png>", "smitten qr decode <image>", "#qr("},
	} {
		code, out, errOut := e.run(noun, "man", "--config", e.config)
		if code != 0 {
			t.Fatalf("%s man: %d %s", noun, code, errOut)
		}
		for _, w := range wants {
			if !strings.Contains(out, w) {
				t.Errorf("%s man lacks %q:\n%s", noun, w, out)
			}
		}
		if _, via, _ := e.run("man", "show", noun, "--config", e.config); via != out {
			t.Errorf("man %s differs from %s man", noun, noun)
		}
	}
	if code, out, _ := e.run("assets", "man"); code != 0 || strings.Contains(out, "image add") {
		t.Errorf("the assets man points to image man and does not copy it: %d", code)
	}
}
