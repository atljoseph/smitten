package smitten

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/typsttemplates"
)

func TestSyntaxTemplatesList(t *testing.T) {
	e := newEnv(t)
	code, out, se := e.run("syntax", "templates", "list")
	if code != 0 || se != "" {
		t.Fatalf("%d %s", code, se)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	all := typsttemplates.List()
	if len(lines) != len(all)+3 { // the headings, the hint and the line before it
		t.Fatalf("%d lines, want %d:\n%s", len(lines), len(all)+3, out)
	}
	for i, in := range all {
		for _, want := range []string{in.Name, in.Kind, in.Source} {
			if !strings.Contains(lines[i+1], want) {
				t.Errorf("line %q lacks %q", lines[i+1], want)
			}
		}
	}
	if last := lines[len(lines)-1]; last != "Run smitten syntax templates show <name> for one in full." {
		t.Errorf("last line %q", last)
	}
	code, out, _ = e.run("syntax", "templates", "list", "--json")
	var rows []typsttemplates.Info
	if code != 0 || json.Unmarshal([]byte(out), &rows) != nil || len(rows) != len(all) || rows[0].Lines == 0 {
		t.Errorf("--json: %d %s", code, out)
	}
}

func TestSyntaxTemplatesShowPrintsTheWholeFile(t *testing.T) {
	e := newEnv(t)
	for _, n := range typsttemplates.Names() {
		want, _ := typsttemplates.Get(n)
		if code, out, se := e.run("syntax", "templates", "show", n); code != 0 || out != want {
			t.Errorf("%s: %d, %d bytes of %d: %s", n, code, len(out), len(want), se)
		}
	}
}

func TestSyntaxTemplatesShowOut(t *testing.T) {
	e := newEnv(t)
	want, _ := typsttemplates.Get("appreciated-letter")
	dest := filepath.Join(t.TempDir(), "mine.typ")
	if code, out, se := e.run("syntax", "templates", "show", "appreciated-letter", "--out", dest); code != 0 || strings.TrimSpace(out) != dest {
		t.Fatalf("%d %q %s", code, out, se)
	}
	if b, _ := os.ReadFile(dest); string(b) != want {
		t.Errorf("the file differs from the template")
	}
	// an existing file is exit 1 and stays as it was
	os.WriteFile(dest, []byte("mine"), 0o644)
	if code, out, se := e.run("syntax", "templates", "show", "appreciated-letter", "--out", dest); code != 1 || out != "" || !strings.Contains(se, "already exists") {
		t.Errorf("existing file: %d %q %q", code, out, se)
	}
	if b, _ := os.ReadFile(dest); string(b) != "mine" {
		t.Errorf("the existing file was changed: %q", b)
	}
}

func TestSyntaxTemplatesShowUnknownNamesTheKnown(t *testing.T) {
	e := newEnv(t)
	code, out, se := e.run("syntax", "templates", "show", "nope")
	if code != 2 || out != "" {
		t.Fatalf("%d %q", code, out)
	}
	for _, n := range typsttemplates.Names() {
		if !strings.Contains(se, n) {
			t.Errorf("stderr lacks %q: %s", n, se)
		}
	}
}

func TestSyntaxExamplesIsNotACommand(t *testing.T) {
	e := newEnv(t)
	if code, out, se := e.run("syntax", "examples"); code != 2 || out != "" || !strings.Contains(se, "examples") {
		t.Errorf("%d %q %q", code, out, se)
	}
}

func TestDocsManpageNamesTheTemplates(t *testing.T) {
	e := newEnv(t)
	code, out, _ := e.run("docs", "man")
	for _, want := range []string{"--template <name>", "syntax templates list"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("docs man lacks %q", want)
		}
	}
}
