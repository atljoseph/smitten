package smitten

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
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
		return testutil.Cells(out)
	}
	rev := run("roles", "list", "--doc", "guide")
	for _, w := range []string{
		"NAME  FOR  SET IN  FROM\n",
		"\nparent  manuscript.smit.json  roles/parent.json\n",
		"\nguide-update  update  manuscript.smit.json  roles/guide-update.json\n",
		"\nsmit-proofreader-intake  intake  built-in\nsmit-proofreader-edit  edit  built-in\n",
		"\nRun smitten roles show <name> for one in full.\n",
	} {
		if !strings.Contains(rev, w) {
			t.Errorf("roles --doc lacks %q:\n%s", w, rev)
		}
	}
	if strings.Contains(rev, "user.smit.json") || strings.Contains(rev, "work.smit.json") || strings.Contains(rev, "smith-fact-checker") || strings.Contains(rev, "smit-reviewer-fact-checker") {
		t.Errorf("an empty tier or an unused reviewer is listed:\n%s", rev)
	}
	// the theme: every level that sets it, a later one saying what it replaced
	put(t, filepath.Join(ws, "work.smit.json"), `{"theme":"smit-program"}`)
	put(t, filepath.Join(ws, "documents", "guide", "doc.smit.json"), `{"current":"v1","theme":"smit-card"}`)
	th := run("themes", "list", "--doc", "guide")
	want := "NAME  SET IN  FROM  REPLACES\nsmit-default  built-in\nsmit-program  work.smit.json  built-in  smit-default from built-in.smit.json\nsmit-card  doc.smit.json  built-in  smit-program from work.smit.json\n"
	if !strings.HasPrefix(th, want) || !strings.HasSuffix(th, "\nRun smitten themes show <name> for one in full.\n") {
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
	put(t, filepath.Join(ws, "work.smit.json"), `{"page":{"header":"smit-header-nav"},"headers":{"mine":"H"}}`)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json"), `{"title":"G","page":{"header":"mine"}}`)
	ly := run("themes", "headers", "list", "--doc", "guide")
	if !strings.Contains(ly, "\nsmit-header-nav  work.smit.json  built-in  [\"{title}\",\"{section}\"]\n") || !strings.Contains(ly, "\nmine  manuscript.smit.json  work.smit.json  smit-header-nav from work.smit.json  \"H\"\n") {
		t.Errorf("headers --doc:\n%s", ly)
	}
	if out := run("themes", "fonts", "list", "--doc", "guide"); !strings.Contains(out, "  built-in  theme smit-card  ") {
		t.Errorf("fonts --doc:\n%s", out)
	}
}

// With --doc the colors are the theme's defaults, then each level over the one before, and a later
// value says what it replaced.
func TestColorsListDocMarksWhatItReplaces(t *testing.T) {
	e := newEnv(t)
	ws := listWorkspace(t, e, "one")
	put(t, filepath.Join(ws, "work.smit.json"), `{"theme":"default","colors":{"accent":"#111111","named":{"shade":"#dcdcdc","only-ws":"#000001"}}}`)
	put(t, filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json"), `{"title":"G","colors":{"accent":"#222222","note":"#123456","named":{"shade":"#eeeeee"}}}`)
	code, out, errOut := e.run("themes", "colors", "list", "--doc", "guide/v1", "--workspace", "one", "--config", e.config)
	if code != 0 {
		t.Fatal(errOut)
	}
	out = testutil.Cells(out)
	for _, w := range []string{
		"\naccent  work.smit.json  #111111\n",
		"\nonly-ws  work.smit.json  #000001\nshade  work.smit.json  #dcdcdc\n",
		"\naccent  manuscript.smit.json  work.smit.json #111111  #222222\n",
		"\nshade  manuscript.smit.json  work.smit.json #dcdcdc  #eeeeee\n",
		"\nnote  manuscript.smit.json  the theme's default #cccccc  #123456\n",
	} {
		if !strings.Contains(out, w) {
			t.Errorf("lacks %q:\n%s", w, out)
		}
	}
	if strings.Contains(out, "none") {
		t.Errorf("a color with no default is not listed:\n%s", out)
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
	_, out, _ := e.run("roles", "show", "smit-reviewer-fact-checker", "--config", none)
	if !strings.HasPrefix(out, "smit-reviewer-fact-checker\nbuilt-in\n  {\n") || strings.Contains(out, "\nworkspace (") || strings.Contains(out, "used by") {
		t.Errorf("built-in only:\n%s", out)
	}
	// a workspace file with the built-in's name shows after it, marked as replacing it
	put(t, filepath.Join(ws, "roles", "smit-reviewer-fact-checker.json"), strings.Replace(reviewerJSON, "DESC", "My own fact check", 1))
	_, out, _ = e.run("roles", "show", "smit-reviewer-fact-checker", "--workspace", "one", "--config", e.config)
	i, j := strings.Index(out, "\nbuilt-in\n"), strings.Index(out, "\nworkspace (roles/smit-reviewer-fact-checker.json) (replaces the built-in)\n")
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
	_, js, _ := e.run("roles", "show", "smit-reviewer-fact-checker", "--workspace", "one", "--json", "--config", e.config)
	var got struct {
		Name  string
		Tiers []struct {
			Tier, From      string
			ReplacesBuiltIn bool
		}
	}
	if err := json.Unmarshal([]byte(js), &got); err != nil || len(got.Tiers) != 2 || got.Tiers[0].Tier != "built-in" || !got.Tiers[1].ReplacesBuiltIn || got.Tiers[1].From != "roles/smit-reviewer-fact-checker.json" {
		t.Errorf("json: %v %s", err, js)
	}
	for _, c := range [][]string{{"roles", "show", "update"}} {
		code, out, errOut := e.run(append(c, "--workspace", "one", "--config", e.config)...)
		if code != 0 || !strings.HasPrefix(out, c[2]+"\n") {
			t.Errorf("%v: %d %s%s", c, code, out, errOut)
		}
	}
	_, th, _ := e.run("themes", "show", "default", "--config", none)
	for _, w := range []string{"default\nbuilt-in\n  files: template.typ, style.css, reference.docx, reference.pptx\n  makes: pdf, png, svg, html, docx, pptx, epub, md, adoc, txt\n", "  fonts: ", "  colors: "} {
		if !strings.Contains(th, w) {
			t.Errorf("themes show lacks %q:\n%s", w, th)
		}
	}
}
