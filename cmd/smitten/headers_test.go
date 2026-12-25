package smitten

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/pagetext"
	"smitten/internal/testutil"
)

const navHeader = `["{title}","{section}"]`
const navFooter = `["{prev} · {top} · {next} · {toc}","{version} · {date} · Page {page} of {pages}"]`

func headerWorkspace(t *testing.T, e *env, manuscript string) string {
	t.Helper()
	ws := themeWorkspace(t, e, "lay", "default")
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json"), manuscript)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.typ"), "= G\n\n== One\n\nHello.\n\n== Two\n\nMore.\n")
	return ws
}

// themes headers list and footers list print each template in full with its source: the built-ins
// and with --workspace the ones in work.smit.json; the layouts commands are gone.
func TestThemesHeadersAndFootersList(t *testing.T) {
	e := newEnv(t)
	ws := headerWorkspace(t, e, `{"title":"G","page":{"header":"mine"}}`)
	put(t, filepath.Join(ws, "work.smit.json"), `{"headers":{"mine":"H","smit-header-nav":["a","b"]},"footers":{"keep":["x","y"]}}`)
	for kind, c := range map[string]struct{ builtIn, alt, own string }{
		"headers": {navHeader, `["{section}","{prev} · {top} · {next} · {toc}"]`, "NAME  FROM  USED BY  TEXT\nmine  work.smit.json  guide/v1  \"H\"\nsmit-header-nav  work.smit.json (replaces the built-in)  no doc  [\"a\",\"b\"]\n"},
		"footers": {navFooter, `["{title}","{version} · {date} · Page {page} of {pages}"]`, "NAME  FROM  USED BY  TEXT\nkeep  work.smit.json  no doc  [\"x\",\"y\"]\n"},
	} {
		code, out, errOut := e.run("themes", kind, "list")
		if want := "NAME  FROM  TEXT\n" + pagetext.Default(kind) + "  built-in  " + c.builtIn + "\n" + pagetext.Default(kind) + "-alt  built-in  " + c.alt + "\n"; code != 0 || testutil.Cells(out) != want {
			t.Fatalf("%s built-ins: %d %q %s", kind, code, out, errOut)
		}
		code, out, errOut = e.run("themes", kind, "list", "--workspace", ws, "--config", e.config)
		_, block, _ := strings.Cut(testutil.Cells(out), "== workspace lay\n")
		if code != 0 || block != c.own {
			t.Errorf("%s workspace block: %d %q %s", kind, code, block, errOut)
		}
		if code, out, _ := e.run("themes", kind, "list", "--json"); code != 0 || !strings.Contains(out, `"name":"`+pagetext.Default(kind)+`"`) || !strings.Contains(out, `"source":"built-in"`) {
			t.Errorf("%s json: %d %s", kind, code, out)
		}
	}
	for _, args := range [][]string{{"themes", "layouts", "list"}, {"layouts", "list"}, {"themes", "layouts", "new", "x"}} {
		if code, out, errOut := e.run(args...); code != 2 || out != "" || !strings.Contains(errOut, "unknown") {
			t.Errorf("%v is gone: %d %q %q", args, code, out, errOut)
		}
	}
}

func TestThemesHeadersAndFootersNew(t *testing.T) {
	e := newEnv(t)
	ws := headerWorkspace(t, e, `{"title":"G","page":{"header":["{title}","{section}"],"footer":["MY","{page}"]}}`)
	path := filepath.Join(ws, "work.smit.json")
	for _, kind := range []string{"headers", "footers"} {
		put(t, path, "{\n  \"theme\": \"program\",\n  \"srcDir\": \"documents\"\n}\n")
		args := func(a ...string) []string {
			return append(append([]string{"themes", kind, "new"}, a...), "--workspace", ws, "--config", e.config)
		}
		if code, out, errOut := e.run(args("mine")...); code != 0 || strings.TrimSpace(out) != kind+".mine in "+path {
			t.Fatalf("%s: %d %q %s", kind, code, out, errOut)
		}
		nav := navHeader
		if kind == "footers" {
			nav = navFooter
		}
		var lines []string
		for _, p := range strings.Split(strings.Trim(nav, "[]"), `","`) {
			lines = append(lines, "      \""+strings.Trim(p, `"`)+"\"")
		}
		want := "{\n  \"theme\": \"program\",\n  \"srcDir\": \"documents\",\n  \"" + kind + "\": {\n    \"mine\": [\n" + strings.Join(lines, ",\n") + "\n    ]\n  }\n}\n"
		if got := readFile(t, path); got != want {
			t.Errorf("%s work.smit.json:\n%s\nwant\n%s", kind, got, want)
		}
		before := readFile(t, path)
		if code, _, errOut := e.run(args("mine")...); code != 1 || !strings.Contains(errOut, "already in work.smit.json; nothing was changed") || readFile(t, path) != before {
			t.Errorf("%s reuse: %d %q", kind, code, errOut)
		}
		if code, _, errOut := e.run(args("second", "--from", "mine")...); code != 0 {
			t.Fatal(errOut)
		}
		if got := readFile(t, path); strings.Count(got, `"{title}"`)+strings.Count(got, `"{prev} · {top} · {next} · {toc}"`) != 2 {
			t.Errorf("%s copied from a template of the workspace: %s", kind, got)
		}
		for _, bad := range [][]string{{"x", "--from", "nope"}, {"Bad"}, {"x", "--from", "guide/v9"}, {"x", "--from", "nodoc/v1"}, {"x", "--from", "../mine"}} {
			if code, _, _ := e.run(args(bad...)...); code != 2 {
				t.Errorf("%s %v: exit %d", kind, bad, code)
			}
		}
	}
	// --from <doc>/<version> copies that version's own lines, and a bare doc means its current version
	for kind, lines := range map[string]string{"headers": `["{title}", "{section}"]`, "footers": `["MY", "{page}"]`} {
		put(t, path, "{}\n")
		for _, from := range []string{"guide/v1", "guide"} {
			name := "from-" + strings.ReplaceAll(from, "/", "-")
			if code, _, errOut := e.run("themes", kind, "new", name, "--from", from, "--workspace", ws, "--config", e.config); code != 0 {
				t.Fatalf("%s --from %s: %s", kind, from, errOut)
			}
		}
		got := strings.Join(strings.Fields(readFile(t, path)), " ")
		if strings.Count(got, strings.Trim(strings.Split(lines, ",")[0], "[")) != 2 {
			t.Errorf("%s: a version's lines, by doc and by doc/version: %s", kind, got)
		}
	}
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json"), `{"title":"G"}`)
	if code, _, _ := e.run("themes", "headers", "new", "empty", "--from", "guide/v1", "--workspace", ws, "--config", e.config); code != 2 {
		t.Errorf("no page.header: exit %d", code)
	}
}

// vet names the header or footer that is nowhere, and the template that is not text.
func TestVetChecksHeadersAndFooters(t *testing.T) {
	e := newEnv(t)
	ws := headerWorkspace(t, e, `{"title":"G","page":{"header":"nope","footer":"nada"}}`)
	vet := func() (int, string) {
		code, out, errOut := e.run("vet", "guide", "--workspace", ws, "--config", e.config)
		return code, out + errOut
	}
	code, out := vet()
	if code != 1 || !strings.Contains(out, "unknown-template") || !strings.Contains(out, `header "nope" is neither in headers of work.smit.json nor built in`) ||
		!strings.Contains(out, `footer "nada" is neither in footers of work.smit.json nor built in`) {
		t.Errorf("unknown: %d %s", code, out)
	}
	put(t, filepath.Join(ws, "work.smit.json"), `{"headers":{"nope":"H"},"footers":{"nada":["a","b"]}}`)
	if code, out := vet(); code != 0 {
		t.Errorf("templates in work.smit.json: %d %s", code, out)
	}
	put(t, filepath.Join(ws, "work.smit.json"), `{"headers":{"Bad":"H","off":false}}`)
	if code, out, _ := e.run("vet", "--workspace", ws, "--config", e.config); code != 1 || !strings.Contains(out, "bad-option") || !strings.Contains(out, "headers name") || !strings.Contains(out, "headers.off") {
		t.Errorf("bad templates: %d %s", code, out)
	}
	put(t, filepath.Join(ws, "work.smit.json"), `{"layouts":{"a":{}}}`)
	if code, out, _ := e.run("vet", "--workspace", ws, "--config", e.config); code != 1 || !strings.Contains(out, "unknown-field") {
		t.Errorf("layouts is no longer a key: %d %s", code, out)
	}
}

// "header":"smit-header-nav" prints what the written-out lines print, and so does a template made with
// new --from it. The default theme prints smit-header-nav and smit-footer-nav without any page block, so the names
// are checked against a custom control that differs from it.
func TestHeaderNameExportsLikeItsLines(t *testing.T) {
	testutil.RequireTools(t)
	e := newEnv(t)
	ws := headerWorkspace(t, e, `{"title":"G"}`)
	custom := `"page":{"header":["ZZZ","{title}"],"footer":["YYY","{page}"],"skip":["first"]}`
	docs := map[string]string{
		"navlines": `"page":{"header":` + navHeader + `,"footer":` + navFooter + `,"skip":["first"]},`,
		"navnames": `"page":{"header":"smit-header-nav","footer":"smit-footer-nav","skip":["first"]},`,
		"custlist": custom + `,`,
		"custname": `"page":{"header":"mine","footer":"mine","skip":["first"]},`,
		"viaclub":  `"page":{"header":"club","footer":"club","skip":["first"]},`,
	}
	put(t, filepath.Join(ws, "work.smit.json"), `{"headers":{"mine":["ZZZ","{title}"]},"footers":{"mine":["YYY","{page}"]}}`)
	for _, kind := range []string{"headers", "footers"} {
		if code, _, errOut := e.run("themes", kind, "new", "club", "--from", pagetext.Default(kind), "--workspace", ws, "--config", e.config); code != 0 {
			t.Fatal(errOut)
		}
	}
	pdf := map[string][]byte{}
	for name, ms := range docs {
		put(t, filepath.Join(ws, "documents", name, "doc.smit.json"), `{"current": "v1"}`)
		put(t, filepath.Join(ws, "documents", name, "v1", "manuscript.smit.json"), `{`+ms+`"title":"G","date":"2026-01-01"}`)
		put(t, filepath.Join(ws, "documents", name, "v1", "manuscript.typ"), "= G\n\n== One\n\nHello.\n\n#pagebreak()\n\n== Two\n\nMore.\n")
		out := filepath.Join(e.work, "out-"+name)
		if code, so, se := e.run("export", name, "--format", "pdf", "--out", out, "--workspace", ws, "--config", e.config); code != 0 {
			t.Fatalf("%s: %d %s%s", name, code, so, se)
		}
		pdf[name], _ = os.ReadFile(filepath.Join(out, name, "v1", name+".pdf"))
	}
	if len(pdf["navlines"]) == 0 || string(pdf["custlist"]) == string(pdf["navlines"]) {
		t.Fatal("the control makes the same pdf as the built-in, so the comparison proves nothing")
	}
	for _, c := range [][2]string{{"navnames", "navlines"}, {"viaclub", "navlines"}, {"custname", "custlist"}} {
		if string(pdf[c[0]]) != string(pdf[c[1]]) {
			t.Errorf("%s and %s differ (%d, %d bytes)", c[0], c[1], len(pdf[c[0]]), len(pdf[c[1]]))
		}
	}
}
