package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/manual"
	"smitten/internal/testutil"
)

// A row for each reader of a doc, with a star before what its file does not set, and the docs with none named after
// the table. A setting of the workspace shows, still with its star.
func TestTheTableOfReviewers(t *testing.T) {
	ws := t.TempDir()
	put := func(rel, body string) {
		t.Helper()
		p := filepath.Join(ws, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("work.smit.json", `{"srcDir": "documents", "reviewerWeightDefault": "heavy"}`)
	put("documents/a/doc.smit.json", `{"current": "v1"}`)
	put("documents/a/v1/manuscript.smit.json", `{"title": "A", "reviewers": ["mine", "plain", "shared", "both", "smit-reviewer-what-if"]}`)
	put("documents/a/roles/mine.json", `{"type": "reviewer", "description": "d", "extends": "smit-reviewer-skimmer", "disposition": "roast"}`)
	put("roles/plain.json", `{"type": "reviewer", "description": "d", "who": "w", "caresAbout": "c", "check": ["x"]}`)
	put("roles/shared.json", `{"type": "reviewer", "description": "d", "extends": "smit-reviewer-what-if"}`)
	put("roles/both.json", `{"type": "reviewer", "description": "d", "weight": "light", "members": [{"reviewer": "shared", "weight": 1}, {"reviewer": "smit-reviewer-skimmer", "weight": 1}]}`)
	put("documents/b/doc.smit.json", `{"current": "v1"}`)
	put("documents/b/v1/manuscript.smit.json", `{"title": "B"}`)
	got, err := reviewersOf(ws)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"| `a` | `mine` | light | roast | the doc | `smit-reviewer-skimmer` |\n",
		"|  | `plain` | \\*heavy | \\*fair | the workspace | - |\n",
		"|  | `shared` | standard | hard | the workspace | `smit-reviewer-what-if` |\n",
		"|  | `both` | light | \\*fair | the workspace | made of `shared`, `smit-reviewer-skimmer` |\n",
		"|  | `smit-reviewer-what-if` | standard | hard | built in | - |\n",
		"default set: `b`.\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no row %q in\n%s", want, got)
		}
	}
	put("documents/a/v1/manuscript.smit.json", `{"title": "A", "reviewers": ["gone"]}`)
	if _, err := reviewersOf(ws); err == nil || !strings.Contains(err.Error(), "gone") {
		t.Errorf("a reader that is not there: %v", err)
	}
}

// The page lists every built-in reviewer, also one that no doc names.
func TestTheTableOfBuiltInReviewers(t *testing.T) {
	got, err := builtInTable()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range manual.BuiltInReviewers {
		if !strings.Contains(got, "| `"+r.Name+"` | ") {
			t.Errorf("no row for %s in\n%s", r.Name, got)
		}
	}
	for _, want := range []string{
		"| `smit-reviewer-gate-combined` | light | fair | made of `smit-reviewer-gate-skeptic`, `smit-reviewer-gate-layout` |\n",
		"| `smit-reviewer-skeptic` | standard | hard | `smit-reviewer-gate-skeptic` |\n",
		"| `smit-reviewer-skimmer` | light | fair | - |\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no row %q in\n%s", want, got)
		}
	}
	page, err := reviewersPage()
	if err != nil || !strings.Contains(page, "\n## Built in\n") || !strings.Contains(page, got) {
		t.Errorf("the page does not hold the table: %v\n%s", err, page)
	}
}

// guides/reference/reviewers.md is what the role files give now.
func TestTheReviewersPageIsCurrent(t *testing.T) {
	t.Chdir(testutil.Root())
	want, err := reviewersPage("examples", "guides")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile("guides/reference/reviewers.md"); err != nil || string(got) != want {
		t.Error("guides/reference/reviewers.md is not what the role files give: run go generate")
	}
}
