package docsmith

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// --doc lists only what a version uses, by tier, each with the file it comes from.
func TestListDocShowsWhatTheVersionUses(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	to := []string{"--workspace", "one", "--config", e.config}
	run := func(a ...string) string {
		code, out, errOut := e.run(append(a, to...)...)
		if code != 0 {
			t.Fatalf("%v: %d %s", a, code, errOut)
		}
		return out
	}
	rev := run("roles", "list", "--doc", "guide")
	for _, w := range []string{
		"manuscript (manuscript.smith.json)\n",
		"  parent  roles/parent.json\n",
		"  guide-update  roles/guide-update.json  (iterate: update)\n",
		"built-in\n  smith-role-proofreader-intake  built-in  (iterate: intake)\n  smith-role-proofreader-edit  built-in  (iterate: edit)\n",
		"\nRun docsmith roles show <name> for one in full.\n",
	} {
		if !strings.Contains(rev, w) {
			t.Errorf("roles --doc lacks %q:\n%s", w, rev)
		}
	}
	if strings.Contains(rev, "global") || strings.Contains(rev, "workspace (") || strings.Contains(rev, "smith-fact-checker") || strings.Contains(rev, "smith-role-reviewer-fact-checker") {
		t.Errorf("an empty tier or an unused reviewer is listed:\n%s", rev)
	}
	// the theme: every level that sets it, a later one saying what it replaced
	put(t, filepath.Join(ws, "work.smith.json"), `{"theme":"smith-program"}`)
	put(t, filepath.Join(ws, "documents", "guide", "doc.smith.json"), `{"current":"v1","theme":"smith-card"}`)
	th := run("themes", "list", "--doc", "guide")
	want := "built-in\n  smith-default  built-in\n\nworkspace (work.smith.json)\n  smith-program  built-in (replaces smith-default from built-in.smith.json)\n\ndoc (doc.smith.json)\n  smith-card  built-in (replaces smith-program from work.smith.json)\n"
	if !strings.HasPrefix(th, want) || !strings.HasSuffix(th, "\nRun docsmith themes show <name> for one in full.\n") {
		t.Errorf("themes --doc:\n%s", th)
	}
	// JSON gives the same items with a from field and no hint
	var rep struct {
		Doc, Version string
		Items        []struct{ Name, Tier, From, Replaces string }
	}
	if err := json.Unmarshal([]byte(run("themes", "list", "--doc", "guide", "--json")), &rep); err != nil || rep.Doc != "guide" || rep.Version != "v1" || len(rep.Items) != 3 || rep.Items[2].Tier != "doc" || rep.Items[2].From != "built-in" || !strings.Contains(rep.Items[2].Replaces, "program") {
		t.Errorf("json: %v %+v", err, rep)
	}
	// the header the version names and the level that named it
	put(t, filepath.Join(ws, "work.smith.json"), `{"page":{"header":"smith-navigation"},"headers":{"mine":"H"}}`)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"), `{"title":"G","page":{"header":"mine"}}`)
	ly := run("themes", "headers", "list", "--doc", "guide")
	if !strings.Contains(ly, "workspace (work.smith.json)\n  smith-navigation  [\"{title}\",\"{section}\"]  built-in") || !strings.Contains(ly, "manuscript (manuscript.smith.json)\n  mine  \"H\"  work.smith.json (replaces smith-navigation from work.smith.json)") {
		t.Errorf("headers --doc:\n%s", ly)
	}
	if out := run("themes", "fonts", "list", "--doc", "guide"); !strings.Contains(out, "built-in\n  ") || !strings.Contains(out, "theme smith-card") {
		t.Errorf("fonts --doc:\n%s", out)
	}
}

// With --doc the colors are the theme's defaults, then each level over the one before, and a later
// value says what it replaced.
func TestColorsListDocMarksWhatItReplaces(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	put(t, filepath.Join(ws, "work.smith.json"), `{"theme":"default","colors":{"accent":"#111111","named":{"shade":"#dcdcdc","only-ws":"#000001"}}}`)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smith.json"), `{"title":"G","colors":{"accent":"#222222","note":"#123456","named":{"shade":"#eeeeee"}}}`)
	code, out, errOut := e.run("themes", "colors", "list", "--doc", "guide/v1", "--workspace", "one", "--config", e.config)
	if code != 0 {
		t.Fatal(errOut)
	}
	for _, w := range []string{
		"workspace (work.smith.json)\n  accent  #111111  work.smith.json\n",
		"  only-ws  #000001  work.smith.json\n  shade  #dcdcdc  work.smith.json\n",
		"\nmanuscript (manuscript.smith.json)\n",
		"  accent  #222222  manuscript.smith.json (replaces work.smith.json #111111)\n",
		"  shade  #eeeeee  manuscript.smith.json (replaces work.smith.json #dcdcdc)\n",
		"  note  #123456  manuscript.smith.json (replaces the theme's default #cccccc)\n",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("lacks %q:\n%s", w, out)
		}
	}
	if strings.Contains(out, "only-ws  #000001  work.smith.json (replaces") || strings.Contains(out, "none") {
		t.Errorf("a name only the workspace sets is not replaced, and a color with no default is not listed:\n%s", out)
	}
}

func TestListDocRefusals(t *testing.T) {
	e := newEnv(t)
	listWorkspace(t, e, "one")
	to := []string{"--config", e.config}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"roles", "list", "--doc", "nodoc", "--workspace", "one"}, "nodoc"},
		{[]string{"roles", "list", "--doc", "guide/v9", "--workspace", "one"}, "v9"},
		{[]string{"roles", "list", "--doc", "guide", "--all-workspaces"}, "cannot be used together"},
	} {
		if code, out, errOut := e.run(append(c.args, to...)...); code != 2 || out != "" || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: %d %q %q", c.args, code, out, errOut)
		}
	}
	e.work = t.TempDir() // no workspace here, and none registered
	empty := filepath.Join(e.work, "u.json")
	put(t, empty, `{}`)
	if code, _, errOut := e.run("roles", "list", "--doc", "guide", "--config", empty); code != 2 || !strings.Contains(errOut, "no workspace") {
		t.Errorf("no workspace: %d %q", code, errOut)
	}
}

// show prints one item in full by tier: the built-in, then the workspace's own file marked as
// replacing it, then the versions that use it; a tier with nothing is left out.
func TestShowByTier(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	none := filepath.Join(t.TempDir(), "u.json") // no workspace registered: only the built-in
	put(t, none, `{}`)
	_, out, _ := e.run("roles", "show", "smith-role-reviewer-fact-checker", "--config", none)
	if !strings.HasPrefix(out, "smith-role-reviewer-fact-checker\nbuilt-in\n  {\n") || strings.Contains(out, "\nworkspace (") || strings.Contains(out, "used by") {
		t.Errorf("built-in only:\n%s", out)
	}
	// a workspace file with the built-in's name shows after it, marked as replacing it
	put(t, filepath.Join(ws, "roles", "smith-role-reviewer-fact-checker.json"), strings.Replace(reviewerJSON, "DESC", "My own fact check", 1))
	_, out, _ = e.run("roles", "show", "smith-role-reviewer-fact-checker", "--workspace", "one", "--config", e.config)
	i, j := strings.Index(out, "\nbuilt-in\n"), strings.Index(out, "\nworkspace (roles/smith-role-reviewer-fact-checker.json) (replaces the built-in)\n")
	if i < 0 || j < i || !strings.Contains(out[j:], `"description": "My own fact check"`) || strings.Contains(out, "used by") {
		t.Errorf("built-in then the workspace file that replaces it:\n%s", out)
	}
	_, out, _ = e.run("roles", "show", "parent", "--workspace", "one", "--config", e.config)
	if strings.Contains(out, "built-in") || !strings.HasPrefix(out, "parent\nworkspace (roles/parent.json)\n") || !strings.HasSuffix(out, "\nused by: guide/v1\n") {
		t.Errorf("workspace only, with its users:\n%s", out)
	}
	_, out, _ = e.run("roles", "show", "parent", "smith-fact-checker", "--workspace", "one", "--config", e.config)
	if !strings.Contains(out, "\n\n---\n\nsmith-fact-checker\n") {
		t.Errorf("two names:\n%s", out)
	}
	code, out, errOut := e.run("roles", "show", "parent", "nope", "--workspace", "one", "--config", e.config)
	if code != 2 || out != "" || !strings.Contains(errOut, `"nope"`) || !strings.Contains(errOut, "(see roles list)") || strings.Contains(errOut, "roles list list") {
		t.Errorf("unknown: %d %q %q", code, out, errOut)
	}
	_, js, _ := e.run("roles", "show", "smith-role-reviewer-fact-checker", "--workspace", "one", "--json", "--config", e.config)
	var got struct {
		Name  string
		Tiers []struct {
			Tier, From      string
			ReplacesBuiltIn bool
		}
	}
	if err := json.Unmarshal([]byte(js), &got); err != nil || len(got.Tiers) != 2 || got.Tiers[0].Tier != "built-in" || !got.Tiers[1].ReplacesBuiltIn || got.Tiers[1].From != "roles/smith-role-reviewer-fact-checker.json" {
		t.Errorf("json: %v %s", err, js)
	}
	for _, c := range [][]string{{"roles", "show", "update"}} {
		code, out, errOut := e.run(append(c, "--workspace", "one", "--config", e.config)...)
		if code != 0 || !strings.HasPrefix(out, c[2]+"\n") {
			t.Errorf("%v: %d %s%s", c, code, out, errOut)
		}
	}
	_, th, _ := e.run("themes", "show", "default", "--config", none)
	for _, w := range []string{"default\nbuilt-in\n  files: template.typ, style.css, reference.docx, reference.pptx\n  makes: pdf, png, svg, html, docx, pptx\n", "  fonts: ", "  colors: "} {
		if !strings.Contains(th, w) {
			t.Errorf("themes show lacks %q:\n%s", w, th)
		}
	}
}
