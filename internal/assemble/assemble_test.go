package assemble

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/rules"
	"smitten/internal/testutil"
	"smitten/internal/tools"
)

func put(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func run(t *testing.T, dir string) (string, []rules.Finding) {
	return Assemble(filepath.Join(dir, "manuscript.typ"), func(abs string) string {
		r, _ := filepath.Rel(dir, abs)
		return filepath.ToSlash(r)
	})
}

func has(fs []rules.Finding, rule, sub string) bool {
	for _, f := range fs {
		if f.Rule == rule && strings.Contains(f.Message, sub) {
			return true
		}
	}
	return false
}

func TestNestedIncludeAndJoinRule(t *testing.T) {
	d := t.TempDir()
	put(t, d, "manuscript.typ", "= T\n\n#include \"sections/a.typ\"\nafter\n")
	put(t, d, "sections/a.typ", "== A\nline\n\n\n#include \"sub/b.typ\"\n")
	put(t, d, "sections/sub/b.typ", "#== B\ntext\n\n\n")
	got, fs := run(t, d)
	if len(fs) != 0 {
		t.Fatal(fs)
	}
	want := "= T\n\n== A\nline\n\n\n#== B\ntext\n\nafter\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestIncludeInsideFenceIsLeftAlone(t *testing.T) {
	d := t.TempDir()
	body := "```\n#include \"nope.typ\"\n```\n\n````\n#include nothing\n````\n"
	put(t, d, "manuscript.typ", body)
	got, fs := run(t, d)
	if len(fs) != 0 || got != body {
		t.Fatalf("%q %v", got, fs)
	}
}

func TestMissingLoopAndOptions(t *testing.T) {
	d := t.TempDir()
	put(t, d, "manuscript.typ", "#include \"gone.typ\"\n")
	if _, fs := run(t, d); !has(fs, rules.MissingInclude, "gone.typ") || !has(fs, rules.MissingInclude, "line 1") {
		t.Fatal(fs)
	}
	put(t, d, "manuscript.typ", "#include \"a.typ\"\n")
	put(t, d, "a.typ", "x\n\n#include \"b.typ\"\n")
	put(t, d, "b.typ", "#include \"a.typ\"\n")
	_, fs := run(t, d)
	if !has(fs, rules.MissingInclude, "loops back") || !has(fs, rules.MissingInclude, "a.typ -> b.typ -> a.typ") {
		t.Fatal(fs)
	}
	bad := map[string]string{
		"#include \"a.typ\" x\n":        "alone on its line",
		"#include a.typ\n":              "alone on its line",
		"text #include \"a.typ\"\n":     "alone on its line",
		"#include (\"a\" + \".typ\")\n": "alone on its line",
	}
	put(t, d, "a.typ", "plain\n")
	for src, sub := range bad {
		put(t, d, "manuscript.typ", src)
		if _, fs := run(t, d); !has(fs, rules.BadOption, sub) {
			t.Errorf("%q: want bad-option %q, got %v", src, sub, fs)
		}
	}
}

func TestCaseMustMatch(t *testing.T) {
	d := t.TempDir()
	put(t, d, "manuscript.typ", "#include \"Sections/A.typ\"\n")
	put(t, d, "sections/a.typ", "x\n")
	if _, fs := run(t, d); !has(fs, rules.MissingInclude, "Sections/A.typ") {
		t.Fatalf("letter case must match on every system: %v", fs)
	}
}

func TestBOMAndCRLFGiveSameTextAndHash(t *testing.T) {
	d1, d2 := t.TempDir(), t.TempDir()
	put(t, d1, "manuscript.typ", "= T\n\n#include \"s.typ\"\n")
	put(t, d1, "s.typ", "== S\ntext\n")
	put(t, d2, "manuscript.typ", "\xef\xbb\xbf= T\r\n\r\n#include \"s.typ\"\r\n")
	put(t, d2, "s.typ", "\xef\xbb\xbf== S\r\ntext\r\n")
	a, fa := run(t, d1)
	b, fb := run(t, d2)
	if len(fa)+len(fb) != 0 || a != b || Hash(a) != Hash(b) {
		t.Fatalf("%q vs %q %v %v", a, b, fa, fb)
	}
}

func TestIncludeMustStayInVersionFolder(t *testing.T) {
	d := t.TempDir()
	v := filepath.Join(d, "v")
	put(t, d, "secret.typ", "secret\n")
	put(t, v, "ok.typ", "fine\n")
	for _, f := range []string{"../secret.typ", "sections/../../secret.typ", "/etc/passwd", "a\\\\b.typ", "C:/x.typ"} {
		put(t, v, "manuscript.typ", "#include \""+f+"\"\n")
		got, fs := run(t, v)
		if !has(fs, rules.BadOption, "line 1") || strings.Contains(got, "secret") {
			t.Errorf("%q: want bad-option, got %q %v", f, got, fs)
		}
	}
	put(t, v, "sections/a.typ", "#include \"../ok.typ\"\n")
	put(t, v, "manuscript.typ", "#include \"sections/a.typ\"\n")
	if _, fs := run(t, v); len(fs) != 0 {
		t.Fatal(fs)
	}
}

func TestUnsafeCodeInAnyFileStopsNothingButIsReported(t *testing.T) {
	d := t.TempDir()
	put(t, d, "manuscript.typ", "= T\n#include \"sections/a.typ\"\n#read(\"x.txt\")\n")
	put(t, d, "sections/a.typ", "text\n#import \"@preview/x:1\": y\n")
	_, fs := run(t, d)
	if !has(fs, rules.UnsafeCode, "line 3") || !has(fs, rules.UnsafeCode, "line 2") {
		t.Fatal(fs)
	}
}

func TestPicSources(t *testing.T) {
	got := PicSources("a #pic(\"logos/pot.png\", width: 40%)\n#pic( \"x.png\" )\n#mypic(\"no\")\n#pic(\"q\\\"r.png\")\n")
	want := []string{"logos/pot.png", "x.png", "q\"r.png"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q want %q", got, want)
	}
}

func pandocPath(t *testing.T) string {
	t.Helper()
	testutil.RequireTools(t)
	pi := tools.Inspect(tools.Home{Env: os.Environ()}, "pandoc")
	if msg := pi.Problem(); msg != "" {
		t.Fatal(msg)
	}
	return pi.Path
}

// A read() in the text must not put a file from outside the work folder into the JSON.
func TestPandocReadIsSandboxed(t *testing.T) {
	pandoc := pandocPath(t)
	d := t.TempDir()
	put(t, d, "secret.txt", "TOP-SECRET-WORDS")
	work := filepath.Join(d, "work")
	put(t, work, ".keep", "")
	doc, f := PandocRead(pandoc, os.Environ(), work, "= T\n\n#read(\"../secret.txt\")\n")
	var got string
	if doc != nil {
		b, _ := Marshal(doc)
		got = string(b)
	}
	if strings.Contains(got, "TOP-SECRET-WORDS") {
		t.Fatalf("the file outside the work folder reached the JSON: %s", got)
	}
	if f == nil {
		t.Fatalf("want a pandoc-read finding, got none and JSON %s", got)
	}
}
