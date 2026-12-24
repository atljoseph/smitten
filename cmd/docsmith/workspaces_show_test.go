package docsmith

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/layout"
)

func putFile(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// showFixture makes a workspace of two docs; guide has versions whose text order differs from
// their version order.
func showFixture(t *testing.T, e *env) string {
	ws := filepath.Join(e.work, "ws")
	putFile(t, filepath.Join(ws, "work.smith.json"), `{}`)
	d := filepath.Join(ws, "documents")
	putFile(t, filepath.Join(d, "guide", "doc.smith.json"), `{"current": "v1"}`)
	for _, v := range []string{"v1", "v10", "v2", "v1.1"} {
		putFile(t, filepath.Join(d, "guide", v, "manuscript.smith.json"), `{}`)
	}
	putFile(t, filepath.Join(d, "card", "doc.smith.json"), `{"current": "v2"}`)
	putFile(t, filepath.Join(d, "card", "v2", "manuscript.smith.json"), `{}`)
	return ws
}

func TestWorkspacesShowPrintsTheTree(t *testing.T) {
	e := newEnv(t)
	ws := showFixture(t, e)
	code, out, se := e.run("workspaces", "show", ws, "--config", e.config)
	want := "ws\n├── card\n│   └── v2  current\n└── guide\n    ├── v1  current\n    ├── v1.1\n    ├── v2\n    └── v10\n"
	if code != 0 || out != want {
		t.Fatalf("code %d\n%q\nwant\n%q\n%s", code, out, want, se)
	}
}

func TestWorkspacesShowCurrentPrintsOnlyTheCurrentVersions(t *testing.T) {
	e := newEnv(t)
	ws := showFixture(t, e)
	code, out, se := e.run("workspaces", "show", ws, "--current", "--config", e.config)
	want := "ws\n├── card\n│   └── v2  current\n└── guide\n    └── v1  current\n"
	if code != 0 || out != want {
		t.Fatalf("code %d\n%q\nwant\n%q\n%s", code, out, want, se)
	}
}

func TestWorkspacesShowNeedsAKnownWorkspace(t *testing.T) {
	e := newEnv(t)
	code, out, se := e.run("workspaces", "show", "--config", e.config)
	if code != 2 || out != "" || !strings.Contains(se, "name one workspace") {
		t.Errorf("no name: %d %q %q", code, out, se)
	}
	wantCode, _, wantErr := e.run("docs", "list", "--workspace", "nope", "--config", e.config)
	code, out, se = e.run("workspaces", "show", "nope", "--config", e.config)
	if code != wantCode || code != 2 || out != "" || se != wantErr {
		t.Errorf("unknown: %d %q %q, docs list gives %d %q", code, out, se, wantCode, wantErr)
	}
}

func TestWorkspacesFoldersIsGone(t *testing.T) {
	e := newEnv(t)
	for _, args := range [][]string{{"workspaces", "folders"}, {"workspaces", "folders", "list"}, {"workspaces", "folders", "show"}} {
		if code, _, se := e.run(args...); code != 2 || !strings.Contains(se, "unknown verb \"folders\"") {
			t.Errorf("%v: %d %q", args, code, se)
		}
	}
}

func TestFoldersManHoldsTheFolderMap(t *testing.T) {
	e := newEnv(t)
	code, out, se := e.run("man", "show", "folders")
	if code != 0 {
		t.Fatalf("%d %s", code, se)
	}
	for _, g := range layout.Groups() {
		for _, it := range g.Items {
			if !strings.Contains(out, "`"+it.Name+"`") {
				t.Errorf("the man lacks %q of %s", it.Name, g.Title)
			}
		}
	}
	if _, ws, _ := e.run("workspaces", "man"); !strings.Contains(ws, "workspaces show") || !strings.Contains(ws, "docsmith man show folders") {
		t.Errorf("the workspaces man does not name workspaces show and the folders topic:\n%s", ws)
	}
}
