package smitten

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// searchWorkspace is the test workspace, copied and registered, with an older version of the chili book
// and a registered workspace that is gone.
func searchWorkspace(t *testing.T, e *env) string {
	t.Helper()
	ws := filepath.Join(e.work, "book")
	if err := os.CopyFS(ws, os.DirFS(filepath.Join(testutil.Root(), "testdata", "workspace"))); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(ws, "documents", "chili-book", "v0")
	put(t, filepath.Join(old, "manuscript.smit.json"), `{"title": "Chili Recipe Book"}`)
	put(t, filepath.Join(old, "manuscript.typ"), "= Chili Recipe Book\n\n#include \"sections/gone.typ\"\n\n== Add-ons\n\nFrench *tips*\nand #link(\"https://github.com/atljoseph/smitten\")[nail art].\n")
	b, _ := json.Marshal(map[string]any{"workspaces": map[string]string{"book": ws, "demo": filepath.Join(e.work, "nowhere")}})
	put(t, e.config, string(b))
	return ws
}

func TestSearch(t *testing.T) {
	e := newEnv(t)
	ws := searchWorkspace(t, e)
	run := func(want int, args ...string) (string, string) {
		t.Helper()
		code, out, se := e.run(append(args, "--config", e.config)...)
		if code != want {
			t.Fatalf("%v: exit %d, want %d\n%s%s", args, code, want, out, se)
		}
		return out, se
	}
	in := []string{"--workspace", ws}
	// a recipe two includes deep is under the heading of the section that includes it, at its own line
	out, _ := run(0, append([]string{"search", "Kidney  BEANS,", "drained"}, in...)...)
	file := filepath.Join(ws, "documents", "chili-book", "v1", "sections", "recipes", "chili.typ")
	b, _ := os.ReadFile(file)
	before, _, ok := strings.Cut(string(b), "kidney beans, drained")
	if !ok {
		t.Fatal("the test workspace changed")
	}
	if want := "recipes/chili.typ:" + strconv.Itoa(1+strings.Count(before, "\n")) + "  Recipes › Weeknight chili"; !strings.Contains(out, want) || !strings.Contains(out, "chili-book/v1\n") {
		t.Errorf("no %q in\n%s", want, out)
	}
	// only the version named, and the words across a line break, bold and a link; the include that is gone gets a note
	run(1, append([]string{"search", "french tips and nail art."}, in...)...)
	if out, se := run(0, append([]string{"search", "french tips and nail art.", "--doc", "chili-book/v0"}, in...)...); !strings.Contains(out, "manuscript.typ:7  Add-ons") || !strings.Contains(se, "gone.typ") {
		t.Errorf("v0: %s%s", out, se)
	}
	// the limit prints fewer and still counts all
	var all, two struct {
		Total int
		Hits  []map[string]any
	}
	js, _ := run(0, append([]string{"search", "chili", "--limit", "0", "--json"}, in...)...)
	if err := json.Unmarshal([]byte(js), &all); err != nil || all.Total < 21 || len(all.Hits) != all.Total {
		t.Fatalf("--limit 0: %v, %d of %d", err, len(all.Hits), all.Total)
	}
	js, _ = run(0, append([]string{"search", "chili", "--limit", "2", "--json"}, in...)...)
	if err := json.Unmarshal([]byte(js), &two); err != nil || two.Total != all.Total || len(two.Hits) != 2 {
		t.Errorf("--limit 2: %v %s", err, js)
	}
	if out, _ := run(0, append([]string{"search", "chili"}, in...)...); !strings.Contains(out, "\n20 of "+strconv.Itoa(all.Total)+". The rest: chili-book/v1 (") {
		t.Errorf("the default limit:\n%s", out)
	}
	// a workspace that is gone gets a note, and does not hide what the others hold
	if out, se := run(0, "search", "kidney beans", "--all-workspaces"); !strings.Contains(out, "book: chili-book/v1\n") || !strings.Contains(se, `"demo"`) {
		t.Errorf("--all-workspaces: %s%s", out, se)
	}
	// the other places
	for place, c := range map[string][2]string{
		"reviews":  {"tools > safe handling", "2026-12-17-021731 › fact-check\n    where: Pantry and tools > Safe handling"},
		"settings": {"navigation-copyright", "work.smit.json:15\n"},
		"notes":    {"the second built-in theme", "ABOUT.md:11  "},
	} {
		if out, _ := run(0, append([]string{"search", c[0], "--in", place}, in...)...); !strings.Contains(out, c[1]) {
			t.Errorf("--in %s: no %q in\n%s", place, c[1], out)
		}
		if _, se := run(1, append([]string{"search", c[0]}, in...)...); !strings.Contains(se, "--in looks in reviews, settings or notes") {
			t.Errorf("%s is in the sections too, or the way to it is not named: %s", c[0], se)
		}
	}
	// words that are verbs elsewhere are words here
	for _, w := range []string{"man", "list", "show"} {
		if out, se := run(0, append([]string{"search", "x?" + w, "--regex", "--limit", "1", "--json"}, in...)...); !strings.HasPrefix(out, `{"total":`) {
			t.Errorf("search %s: %s%s", w, out, se)
		}
		if _, out, _ := e.run(append([]string{"search", w, "--json", "--config", e.config}, in...)...); !strings.HasPrefix(out, `{"total":`) {
			t.Errorf("search %s: %s", w, out)
		}
	}
	if out, _ := run(0, append([]string{"search", "zebra", "--json"}, in...)...); out != "{\"total\":0,\"hits\":[]}\n" {
		t.Errorf("no hit --json: %q", out)
	}
	run(1, append([]string{"search", "z*", "--regex", "--doc", "chili-book/v0"}, in...)...) // matches only nothing
	for _, bad := range [][]string{{}, {"(", "--regex"}, {"x", "--in", "exports"}, {"x", "--limit", "-1"}, {"x", "--limit", "few"}, {"x", "--doc", "nope"}, {"x", "--doc", "chili-book/v9"}, {"x", "--all-workspaces"}} {
		if out, _ := run(2, append(append([]string{"search"}, bad...), in...)...); out != "" {
			t.Errorf("%v printed %q", bad, out)
		}
	}
}
