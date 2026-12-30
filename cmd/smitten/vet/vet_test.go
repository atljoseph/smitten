package vet

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/qr"
	"smitten/internal/rules"
	"smitten/internal/testutil"
	"smitten/internal/tools"
)

func call(t *testing.T, home string, args ...string) (code int, out, errOut string) {
	t.Helper()
	var so, se bytes.Buffer
	work := t.TempDir()
	c := cli.IO{Stdin: strings.NewReader(""), Stdout: &so, Stderr: &se, Env: testutil.Env(t, home),
		WorkDir: work, TempDir: t.TempDir(), HomeDir: work, ConfigDir: filepath.Join(work, "cfg")}
	code = Run(args[1:], c)
	return code, so.String(), se.String()
}

func report(t *testing.T, out string) Report {
	t.Helper()
	var r Report
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	return r
}

// TestBrokenWorkspaces runs vet on each tiny workspace in testdata/broken: each breaks exactly
// the rule its folder is named for, and the output matches the saved JSON.
func TestBrokenWorkspaces(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	root := filepath.Join(testutil.Root(), "testdata", "broken")
	dirs, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) < 17 {
		t.Fatalf("only %d broken workspaces", len(dirs))
	}
	for _, d := range dirs {
		if !d.IsDir() { // Finder's .DS_Store is not a fixture
			continue
		}
		rule := d.Name()
		t.Run(rule, func(t *testing.T) {
			ws := filepath.Join(root, rule)
			code, out, errOut := call(t, home, "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
			if errOut != "" {
				t.Fatalf("stderr: %s", errOut)
			}
			r := report(t, out)
			warn := map[string]bool{"dead-file": true, "dead-image": true, "unused-alias": true, "missing-asset-entry": true, "open-todo": true, "unchecked-intake": true, "empty-doc": true}
			list := r.Errors
			if warn[rule] {
				list = r.Warnings
				if len(r.Errors) != 0 || code != 0 || !r.OK {
					t.Fatalf("a warning rule must not fail vet: exit %d, errors %v", code, r.Errors)
				}
			} else if code != 1 || r.OK || len(r.Warnings) != 0 {
				t.Fatalf("exit %d, ok %v, warnings %v", code, r.OK, r.Warnings)
			}
			if len(list) == 0 {
				t.Fatal("no finding")
			}
			allowed := map[string]bool{rule: true}
			for _, f := range list {
				if !allowed[f.Rule] {
					t.Errorf("a different rule fired: %s %s: %s", f.Rule, f.File, f.Message)
				}
			}
			got := strings.ReplaceAll(out, filepath.ToSlash(ws), "<ws>")
			got = strings.ReplaceAll(got, ws, "<ws>")
			saved := filepath.Join(testutil.Root(), "testdata", "broken-expected", rule+".json")
			if *testutil.Update {
				os.MkdirAll(filepath.Dir(saved), 0o755)
				os.WriteFile(saved, []byte(got), 0o644)
			}
			want, err := os.ReadFile(saved)
			if err != nil {
				t.Fatalf("no saved output; run go test ./cmd/smitten/vet -update: %v", err)
			}
			if got != string(want) {
				t.Errorf("output differs from %s\n got: %s\nwant: %s", saved, got, want)
			}
		})
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

const reviewerJSON = `{
  "type": "reviewer",
  "description": "DESC",
  "WHO": "A reader",
  "caresAbout": "Clarity",
  "check": ["One thing"],
  "outOfScope": "Style",
  "alwaysMust": ["A bad thing"]EXTRA
}`

func reviewer(desc, extra string) string {
	s := strings.Replace(reviewerJSON, "DESC", desc, 1)
	s = strings.Replace(s, "WHO", "who", 1)
	return strings.Replace(s, "EXTRA", extra, 1)
}

// panelWorkspace is a workspace whose manuscript names three readers, with feedback entries.
func panelWorkspace(t *testing.T) string {
	ws := t.TempDir()
	write(t, filepath.Join(ws, "work.smit.json"), `{"formats": {"pdf": {}}}`)
	write(t, filepath.Join(ws, "roles", "alpha.json"), reviewer("Alpha reader", `, "weight": "light"`))
	write(t, filepath.Join(ws, "roles", "beta.json"), reviewer("Beta reader", `, "reads": {"export": "html"}`))
	write(t, filepath.Join(ws, "roles", "gone-from-panel.json"), reviewer("Not named", ""))
	write(t, filepath.Join(ws, "roles", "zeta.json"), reviewer("Zeta reader", `, "reads": "export", "weight": "heavy", "references": ["notes/official.txt"]`))
	write(t, filepath.Join(ws, "notes", "official.txt"), "Official text.\r\n")
	write(t, filepath.Join(ws, "feedback", "reviewer-alpha.json"), `[{"id":"a1","what":"w","fix":"Only for alpha","evidence":"e","seen":[]}]`)
	write(t, filepath.Join(ws, "feedback", "skill-intake.json"), `[{"id":"k1","what":"w","fix":"Never listed","evidence":"e","seen":[]}]`)
	write(t, filepath.Join(ws, "feedback", "theme-smit-default.json"), `[
  {"id":"t1","what":"w","fix":"Theme, pdf only","evidence":"e","seen":[],"scope":{"format":"pdf"}},
  {"id":"t2","what":"w","fix":"Theme, html only","evidence":"e","seen":[],"scope":{"format":"html"}}]`)
	write(t, filepath.Join(ws, "documents", "doc", "doc.smit.json"), `{"current":"v1"}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json"), `{"title":"Doc","reviewers":["beta","alpha","zeta"]}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.typ"), "= Doc\n\n== Intro\n\nHello.\n")
	return ws
}

func TestPanelAndPrompts(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	args := []string{"vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t)}
	code, out, errOut := call(t, home, args...)
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out, errOut)
	}
	_, out2, _ := call(t, home, args...)
	if out != out2 {
		t.Error("two runs gave different output")
	}
	r := report(t, out)
	var got []string
	for _, x := range r.Reviewers {
		got = append(got, x.Name+"/"+x.From)
	}
	// sorted by name, the unnamed one absent
	want := "alpha/manuscript beta/manuscript zeta/manuscript"
	if strings.Join(got, " ") != want {
		t.Fatalf("readers: %v", got)
	}
	by := map[string]ReviewerItem{}
	for _, x := range r.Reviewers {
		by[x.Name] = x
	}
	// each reader carries its weight: the file's own, standard when the file has none
	for n, w := range map[string]string{"alpha": "light", "beta": "standard", "zeta": "heavy"} {
		if by[n].Weight != w {
			t.Errorf("%s: weight %q, want %q", n, by[n].Weight, w)
		}
		if !strings.Contains(out, `"weight": "`+w+`"`) {
			t.Errorf("--json lacks weight %q", w)
		}
	}
	// the built-in formats are pdf and html, so the doc exports html and beta, which reads the html export, is not skipped
	if by["beta"].Skipped != "" || by["beta"].Prompt == "" {
		t.Errorf("beta: %+v", by["beta"])
	}
	a := by["alpha"].Prompt
	for _, s := range []string{"You are reviewing a publication", "Who you are: A reader", "Always a must:\n- A bad thing",
		"Title: Doc", "{{context}}", "## Known issues", "- a1: Only for alpha", "- t1: Theme, pdf only", "- t2: Theme, html only"} {
		if !strings.Contains(a, s) {
			t.Errorf("alpha prompt lacks %q\n%s", s, a)
		}
	}
	for _, s := range []string{"Never listed", "{{export"} {
		if strings.Contains(a, s) {
			t.Errorf("alpha prompt has %q", s)
		}
	}
	z := by["zeta"].Prompt
	if !strings.Contains(z, "{{export:pdf}}") || !strings.Contains(z, "Reference text: notes/official.txt\nOfficial text.") || strings.Contains(z, "Only for alpha") {
		t.Errorf("zeta prompt:\n%s", z)
	}
	var fb []string
	for _, f := range r.Feedback {
		fb = append(fb, f.Target+"/"+f.ID)
	}
	if strings.Join(fb, " ") != "reviewer-alpha/a1 theme-smit-default/t1 theme-smit-default/t2" {
		t.Errorf("feedback: %v", fb)
	}
	if r.ContextHash == nil || r.Context == nil || len(*r.ContextHash) != 64 || !strings.HasPrefix(*r.Context, "= Doc") {
		t.Errorf("context: %v %v", r.ContextHash, r.Context)
	}
	// --no-feedback drops the part and the list
	_, out, _ = call(t, home, append(args, "--no-feedback")...)
	r = report(t, out)
	if len(r.Feedback) != 0 || strings.Contains(out, "Known issues") {
		t.Error("--no-feedback kept feedback")
	}
	// --proofread adds the built-in proofreader and leaves the reviewer list as it was
	for _, kind := range []string{"intake", "update", "edit"} {
		_, out, _ = call(t, home, append(args, "--proofread", kind)...)
		r = report(t, out)
		var names []string
		for _, x := range r.Reviewers {
			names = append(names, x.Name)
		}
		if strings.Join(names, " ") != "alpha beta zeta" {
			t.Errorf("--proofread %s changed the reviewers: %v", kind, names)
		}
		p := r.Proofreader
		if p == nil || p.Kind != kind || !strings.Contains(p.Prompt, "You are reviewing a publication") ||
			!strings.Contains(p.Prompt, "The old file:\n{{oldFile}}") || !strings.Contains(p.Prompt, "{{context}}") || strings.Contains(p.Prompt, "baseline") {
			t.Errorf("--proofread %s: %+v", kind, p)
		}
	}
	if strings.Contains(out, `"proofreader"`) == false {
		t.Error("--json lacks proofreader")
	}
	_, out, _ = call(t, home, args...)
	if strings.Contains(out, `"proofreader"`) {
		t.Error("proofreader present without --proofread")
	}
	if code, o, _ := call(t, home, "vet", "doc", "--proofread", "update", "--workspace", ws, "--config", testutil.Config(t)); code != 0 || !strings.Contains(o, "proofreader smit-proofreader-update (built-in, update)\n") || !strings.Contains(o, "The old file:") {
		t.Errorf("--proofread text output (exit %d):\n%s", code, o)
	}
	if code, _, e := call(t, home, "vet", "--proofread", "update", "--workspace", ws, "--config", testutil.Config(t)); code != 2 || !strings.Contains(e, "--proofread needs a doc") {
		t.Errorf("--proofread without a doc: exit %d %s", code, e)
	}
	if code, _, e := call(t, home, append(args, "--proofread", "rewrite")...); code != 2 || !strings.Contains(e, "intake, update, edit") {
		t.Errorf("bad --proofread kind: exit %d %s", code, e)
	}
	// --reviewer lists only that one: from iterate for a reader nothing names
	_, out, _ = call(t, home, append(args, "--reviewer", "gone-from-panel")...)
	if r = report(t, out); len(r.Reviewers) != 1 || r.Reviewers[0].From != "iterate" {
		t.Errorf("--reviewer gone-from-panel: %+v", r.Reviewers)
	}
	if code, _, _ := call(t, home, append(args, "--reviewer", "nobody")...); code != 2 {
		t.Errorf("unknown --reviewer: exit %d", code)
	}
	// the text form: one line per reader and feedback entry, no prompt bodies
	code, out, _ = call(t, home, "vet", "doc", "--workspace", ws, "--config", testutil.Config(t))
	if code != 0 || !strings.Contains(out, "reviewer alpha (manuscript, light, *fair)\n") || !strings.Contains(out, "feedback reviewer-alpha a1: Only for alpha\n") || strings.Contains(out, "You are reviewing") {
		t.Errorf("text output (exit %d):\n%s", code, out)
	}
}

func TestReferenceRules(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	os.Remove(filepath.Join(ws, "notes", "official.txt"))
	write(t, filepath.Join(ws, "roles", "escape.json"), reviewer("Escapes", `, "references": ["../x.txt"]`))
	write(t, filepath.Join(ws, "roles", "pdf.json"), reviewer("Pdf", `, "references": ["notes/a.pdf"]`))
	code, out, _ := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r := report(t, out)
	rules := map[string]string{}
	for _, f := range r.Errors {
		rules[f.File] = f.Rule
	}
	if code != 1 || rules["../../../roles/zeta.json"] != "missing-reference" || rules["../../../roles/escape.json"] != "bad-option" || rules["../../../roles/pdf.json"] != "bad-option" {
		t.Errorf("exit %d, errors %+v", code, r.Errors)
	}
}

func TestConfigErrorsAreAllReportedAndSkipTheRest(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	write(t, filepath.Join(ws, "work.smit.json"), `{"formats": {"gif": {}}}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json"), `{"title": "T", "bogus": 1}`)
	code, out, _ := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r := report(t, out)
	if code != 1 || len(r.Errors) != 2 || r.Context != nil || len(r.Reviewers) != 0 {
		t.Errorf("exit %d: %s", code, out)
	}
}

// A bad qr.caption* or image.caption* value is a bad-option in vet; good ones and the caption arguments
// on a qr and an image vet clean.
func TestCaptionSettingsInVet(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	ms := filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json")
	for key, body := range map[string]string{
		"qr.captionSize":     `{"title": "T", "qr": {"captionSize": "big"}}`,
		"image.captionAlign": `{"title": "T", "image": {"captionAlign": "right"}}`,
		"image.captionWidth": `{"title": "T", "image": {"captionWidth": "wide"}}`,
		"qr.captionWidth":    `{"title": "T", "qr": {"captionWidth": "6 cm"}}`,
	} {
		write(t, ms, body)
		code, out, _ := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
		r := report(t, out)
		if code != 1 || len(r.Errors) != 1 || r.Errors[0].Rule != "bad-option" || !strings.Contains(r.Errors[0].Message, key) {
			t.Errorf("a bad %s: exit %d, %s", key, code, out)
		}
	}
	write(t, ms, `{"title": "T", "links": {"site": "https://example.org/a"}, "qr": {"captionSize": "9pt", "captionWrap": false, "captionWidth": "6cm", "captionAlign": "left"}, "image": {"captionWidth": "8cm", "captionAlign": "left"}}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.typ"), "= T\n\n#qr(\"site\", caption-size: 9pt, caption-wrap: false, caption-width: 6cm, caption-align: left, caption: none)\n\n#pic(\"qr:https://x.org/a\", width: 3cm, caption-align: center, caption-width: 4cm)\n")
	code, out, _ := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	if r := report(t, out); code != 0 || len(r.Errors) != 0 {
		t.Errorf("good caption settings and arguments: exit %d, %s", code, out)
	}
}

// A qr.labelSize that is not a Typst length is a bad-option in vet, as a bad qr.size is; a good
// one, the label arguments on a call and qr.labelWrap vet clean.
func TestQRLabelSettingsInVet(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	ms := filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json")
	write(t, ms, `{"title": "T", "qr": {"labelSize": "big"}}`)
	code, out, _ := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r := report(t, out)
	if code != 1 || len(r.Errors) != 1 || r.Errors[0].Rule != "bad-option" || !strings.Contains(r.Errors[0].Message, "qr.labelSize") {
		t.Errorf("a bad qr.labelSize: exit %d, %s", code, out)
	}
	write(t, ms, `{"title": "T", "qr": {"labelAlign": "right"}}`)
	code, out, _ = call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	if r = report(t, out); code != 1 || len(r.Errors) != 1 || r.Errors[0].Rule != "bad-option" || !strings.Contains(r.Errors[0].Message, "qr.labelAlign") {
		t.Errorf("a bad qr.labelAlign: exit %d, %s", code, out)
	}
	write(t, ms, `{"title": "T", "links": {"site": "https://example.org/a"}, "qr": {"labelSize": "9pt", "labelWrap": false, "labelWidth": "6cm", "labelAlign": "left"}}`)
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.typ"), "= T\n\n#qr(\"site\", label-size: 9pt, label-wrap: false, label-width: 6cm, label-align: left)\n\n#pic(\"qr:https://x.org/a\", width: 3cm, label-align: center, label-width: 4cm)\n")
	code, out, _ = call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	if r = report(t, out); code != 0 || len(r.Errors) != 0 {
		t.Errorf("a good qr.labelSize and the label arguments: exit %d, %s", code, out)
	}
}

func TestArgumentsAndMissingThings(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	cfg := testutil.Config(t)
	for name, c := range map[string][]string{
		"too many args":   {"vet", "doc", "v1", "x", "--workspace", ws, "--config", cfg},
		"missing doc":     {"vet", "nope", "--workspace", ws, "--config", cfg},
		"missing version": {"vet", "doc", "nope", "--workspace", ws, "--config", cfg},
		"no workspace":    {"vet", "doc", "--workspace", filepath.Join(ws, "nope"), "--config", cfg},
		"bad flag":        {"vet", "doc", "--wat", "--workspace", ws, "--config", cfg},
	} {
		if code, _, _ := call(t, home, c...); code != 2 {
			t.Errorf("%s: exit %d, want 2", name, code)
		}
	}
}

// TestPandocReadFails uses a stand-in Pandoc that prints something that is not JSON.
func TestPandocReadFails(t *testing.T) {
	home := testutil.Home(t)
	testutil.BuildProgram(t, testutil.StandIn("pandoc 3.14.0"), filepath.Join(home, tools.Exe("pandoc")))
	ws := panelWorkspace(t)
	code, out, errOut := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r := report(t, out)
	found := false
	for _, f := range r.Errors {
		found = found || f.Rule == "pandoc-read"
	}
	if code != 1 || !found {
		t.Errorf("exit %d, errors %+v, stderr %s", code, r.Errors, errOut)
	}
}

func TestMissingPandocIsExit2(t *testing.T) {
	ws := panelWorkspace(t)
	empty := t.TempDir()
	var so, se bytes.Buffer
	work := t.TempDir()
	c := cli.IO{Stdout: &so, Stderr: &se, Env: []string{"SMITTEN_HOME=" + empty, "PATH=" + empty}, WorkDir: work, TempDir: t.TempDir(), HomeDir: work, ConfigDir: work}
	if code := Run([]string{"doc", "--workspace", ws, "--config", testutil.Config(t)}, c); code != 2 || !strings.Contains(se.String(), "pandoc") {
		t.Errorf("exit %d: %s", code, se.String())
	}
}

// The repo's sample workspace has no errors, so a fresh checkout vets clean.
func TestSampleWorkspaceVetsClean(t *testing.T) {
	testutil.RequireTools(t)
	code, out, _ := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", testutil.Workspace(), "--config", testutil.Config(t))
	r := report(t, out)
	if code != 0 || len(r.Errors) != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
}

// Step 5, stop 5a: the sample doc names first-timer, layout and smit-reviewer-fact-checker; vet lists all three with their
// composed prompts, sorted by name, and two runs give the same bytes and the same contextHash.
func TestSampleDocListsItsReaders(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	args := []string{"vet", "chili-book", "--json", "--workspace", testutil.Workspace(), "--config", testutil.Config(t)}
	code, out, e := call(t, home, args...)
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out, e)
	}
	_, out2, _ := call(t, home, args...)
	if out != out2 {
		t.Error("two runs gave different output")
	}
	r := report(t, out)
	var got []string
	for _, x := range r.Reviewers {
		got = append(got, x.Name)
		if x.Prompt == "" || !strings.Contains(x.Prompt, "You are reviewing a publication") {
			t.Errorf("%s has no composed prompt", x.Name)
		}
	}
	if strings.Join(got, " ") != "first-timer layout smit-reviewer-fact-checker" {
		t.Fatalf("readers: %v", got)
	}
	if r.ContextHash == nil || len(*r.ContextHash) != 64 {
		t.Errorf("contextHash: %v", r.ContextHash)
	}
	if r2 := report(t, out2); r2.ContextHash == nil || *r2.ContextHash != *r.ContextHash {
		t.Error("contextHash differs between runs")
	}
}

// Typst that does not compile is typst-error.
func TestTypstThatDoesNotCompileIsTypstError(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := filepath.Join(t.TempDir(), "ws")
	write(t, filepath.Join(ws, "work.smit.json"), `{}`)
	write(t, filepath.Join(ws, "documents", "d", "doc.smit.json"), `{"current":"v1"}`)
	write(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.smit.json"), `{"title":"T"}`)
	write(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.typ"), "= T\n\n#text(size: \"big\")[x]\n")
	_, out, _ := call(t, home, "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r := report(t, out)
	found := false
	for _, f := range r.Errors {
		if f.Rule == "typst-error" && strings.Contains(f.Message, "manuscript.typ:3:") {
			found = true
		}
	}
	if !found {
		t.Fatalf("want typst-error naming manuscript.typ:3, got %v", r.Errors)
	}
}

// A contents file that styles the outline and adds intro text is plain Typst: vet finds no error.
func TestContentsFileWithSetShowAndTextVetsClean(t *testing.T) {
	testutil.RequireTools(t)
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, testutil.Workspace(), ws)
	body := "Intro line before the list.\n#set outline(indent: 1.5em)\n#set outline.entry(fill: none)\n" +
		"#show outline.entry.where(level: 1): set text(weight: \"bold\")\n#outline(title: [In this book], depth: 2)\n#pagebreak()\n"
	if err := os.WriteFile(filepath.Join(ws, "documents", "chili-book", "v1", "sections", "010-contents.typ"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", ws, "--config", testutil.Config(t))
	if r := report(t, out); code != 0 || len(r.Errors) != 0 {
		t.Fatalf("exit %d: %s", code, out)
	}
}

func TestSwallowedSemicolonIsAVetError(t *testing.T) {
	testutil.RequireTools(t)
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, testutil.Workspace(), ws)
	file := filepath.Join(ws, "documents", "chili-book", "v1", "sections", "010-contents.typ")
	for _, c := range []struct {
		body string
		want int
	}{{"Open #link(\"https://example.org\")[the page]; then go.\n", 1}, {"Open #link(\"https://example.org\")[the page]\\; then go.\n", 0}} {
		if err := os.WriteFile(file, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, _ := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", ws, "--config", testutil.Config(t))
		n := 0
		for _, f := range report(t, out).Errors {
			if f.Rule == "typst-swallowed-semicolon" && f.File == "sections/010-contents.typ" && strings.Contains(f.Message, "line 1") {
				n++
			}
		}
		if n != c.want || (c.want == 1) != (code == 1) {
			t.Errorf("%q: exit %d, %d findings: %s", c.body, code, n, out)
		}
	}
}

// Section files included in an order their number prefixes do not follow are a section-file-order
// warning on the manuscript; vet still exits 0.
func TestSectionFileOrderIsAVetWarning(t *testing.T) {
	testutil.RequireTools(t)
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, testutil.Workspace(), ws)
	ms := filepath.Join(ws, "documents", "chili-book", "v1", "manuscript.typ")
	orig, err := os.ReadFile(ms)
	if err != nil {
		t.Fatal(err)
	}
	count := func() ([]string, int) {
		code, out, _ := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", ws, "--config", testutil.Config(t))
		var got []string
		for _, f := range report(t, out).Warnings {
			if f.Rule == "section-file-order" {
				got = append(got, f.File+": "+f.Message)
			}
		}
		return got, code
	}
	if got, code := count(); len(got) != 0 || code != 0 {
		t.Fatalf("in order: exit %d, warnings %v", code, got)
	}
	swapped := strings.Replace(string(orig), "#include \"sections/010-contents.typ\"", "#include \"sections/TMP\"", 1)
	swapped = strings.Replace(swapped, "#include \"sections/020-start-here.typ\"", "#include \"sections/010-contents.typ\"", 1)
	swapped = strings.Replace(swapped, "#include \"sections/TMP\"", "#include \"sections/020-start-here.typ\"", 1)
	if swapped == string(orig) {
		t.Fatal("the swap changed nothing")
	}
	write(t, ms, swapped)
	got, code := count()
	want := "manuscript.typ: section files are out of reading order: 010-contents.typ comes after 020-start-here.typ"
	if len(got) != 1 || got[0] != want || code != 0 {
		t.Errorf("swapped: exit %d, warnings %v, want [%s]", code, got, want)
	}
}

// A doc with cover marks vets clean, and the glyph check still compiles it and finds its one bad character.
func TestCoverMarksVetClean(t *testing.T) {
	testutil.RequireTools(t)
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, testutil.Workspace(), ws)
	file := filepath.Join(ws, "documents", "chili-book", "v1", "sections", "010-contents.typ")
	write(t, file, "#cover(\"front\")\n= Front\n\n#pagebreak()\n#inner-cover(\"front\")\nInside\n\n#pagebreak()\n#inner-cover-opposite(\"front\")\nOne nobody draws: \U0010FFFD\n")
	code, out, errOut := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r, glyphs := report(t, out), 0
	for _, f := range r.Warnings {
		if f.Rule == "missing-glyph" {
			glyphs++
		}
	}
	if code != 0 || len(r.Errors) != 0 || glyphs != 1 {
		t.Errorf("exit %d, errors %v, warnings %v, stderr %q", code, r.Errors, r.Warnings, errOut)
	}
}

// A character no font can draw is a missing-glyph warning naming the file, line and character;
// the check boxes and ticks the theme's fallback font draws are not.
func TestMissingGlyphIsAVetWarning(t *testing.T) {
	testutil.RequireTools(t)
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, testutil.Workspace(), ws)
	file := filepath.Join(ws, "documents", "chili-book", "v1", "sections", "010-contents.typ")
	write(t, file, "Boxes ☐ ☑ ✓ and one nobody draws: \U0010FFFD\n")
	code, out, _ := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", ws, "--config", testutil.Config(t))
	var got []string
	for _, f := range report(t, out).Warnings {
		if f.Rule == "missing-glyph" {
			got = append(got, f.File+": "+f.Message)
		}
	}
	if len(got) != 1 || !strings.HasPrefix(got[0], "sections/010-contents.typ: line 1:") || !strings.Contains(got[0], "U+10FFFD") {
		t.Errorf("exit %d, findings %q", code, got)
	}
}

// A document the glyph check cannot compile is typst-error naming the glyph check, never silence.
func TestGlyphCheckCompileFailureIsReported(t *testing.T) {
	testutil.RequireTools(t)
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, testutil.Workspace(), ws)
	write(t, filepath.Join(ws, "documents", "chili-book", "v1", "sections", "010-contents.typ"), "#text(size: \"big\")[x]\n")
	_, out, _ := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", ws, "--config", testutil.Config(t))
	for _, f := range report(t, out).Errors {
		if f.Rule == "typst-error" && strings.Contains(f.Message, "glyph check") {
			return
		}
	}
	t.Errorf("want a typst-error from the glyph check, got %s", out)
}

// A doc folder left at the top of the workspace, outside srcDir, is a vet error that names it
// and the move to make.
func TestDocOutsideSrcDirIsAVetError(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	write(t, filepath.Join(ws, "reading-list", "doc.smit.json"), `{"current":"v1"}`)
	code, out, _ := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r := report(t, out)
	var got []rules.Finding
	for _, f := range r.Errors {
		if f.Rule == rules.StrayDoc {
			got = append(got, f)
		}
	}
	if code != 1 || len(got) != 1 || !strings.Contains(got[0].Message, "move reading-list into documents/") {
		t.Fatalf("exit %d, errors %+v", code, r.Errors)
	}
}

// rolesDir names the folder vet reads the pool from, and the known issues come from
// feedback/; the same panel comes out of a renamed folder.
func TestPoolFoldersAreHonoured(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	write(t, filepath.Join(ws, "work.smit.json"), `{"formats": {"pdf": {}}, "rolesDir": "readers"}`)
	if err := os.Rename(filepath.Join(ws, "roles"), filepath.Join(ws, "readers")); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, out, errOut)
	}
	r := report(t, out)
	var got []string
	for _, x := range r.Reviewers {
		got = append(got, x.Name)
	}
	if strings.Join(got, " ") != "alpha beta zeta" {
		t.Errorf("readers: %v", got)
	}
	if p := r.Reviewers[0].Prompt; !strings.Contains(p, "- a1: Only for alpha") {
		t.Errorf("the feedback folder was not read:\n%s", p)
	}
}

// A colour written in a section is a color-literal warning (the theme and swatch own colours); a
// swatch name colors.named does not define is an unknown-swatch error; a defined one, todo and
// plain text give neither.
func TestColorLiteralAndUnknownSwatchInVet(t *testing.T) {
	testutil.RequireTools(t)
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, testutil.Workspace(), ws)
	v1 := filepath.Join(ws, "documents", "chili-book", "v1")
	file := filepath.Join(v1, "sections", "010-contents.typ")
	// The links entry is the one chili-book v1's sections use: the QR in 050 names it, so a replaced
	// manuscript.smit.json has to carry it or vet stops with unknown-link.
	write(t, filepath.Join(v1, "manuscript.smit.json"), `{"title":"T","assets":[{"alias":"local","path":"assets"},{"alias":"logos","path":"../../../shared/logos"}],"links":{"more-about-chili":"https://en.wikipedia.org/wiki/Chili_con_carne"},"colors":{"named":{"planning":"#1757ac"}}}`)
	for _, c := range []struct {
		body           string
		literal, swtch int
	}{
		{"#text(fill: rgb(\"#e2e2e2\"))[a]\n", 1, 0},
		{"#text(fill: swatch(\"planing\"))[a]\n", 0, 1},
		{"#text(fill: swatch(\"planning\"))[a]\n\n#todo[word]\n", 0, 0},
	} {
		write(t, file, c.body)
		code, out, _ := call(t, testutil.Home(t), "vet", "chili-book", "--json", "--workspace", ws, "--config", testutil.Config(t))
		r := report(t, out)
		lit, sw := 0, 0
		for _, f := range r.Warnings {
			if f.Rule == "color-literal" && f.File == "sections/010-contents.typ" && strings.Contains(f.Message, "line 1") {
				lit++
			}
		}
		for _, f := range r.Errors {
			if f.Rule == "unknown-swatch" && f.File == "sections/010-contents.typ" && strings.Contains(f.Message, `"planing"`) {
				sw++
			}
		}
		if lit != c.literal || sw != c.swtch || (c.swtch == 1) != (code == 1) {
			t.Errorf("%q: exit %d, %d color-literal, %d unknown-swatch: %s", c.body, code, lit, sw, out)
		}
	}
}

// tinyWorkspace builds a minimal workspace with one doc "d" that vets clean.
func tinyWorkspace(t *testing.T) string {
	t.Helper()
	ws := filepath.Join(t.TempDir(), "ws")
	write(t, filepath.Join(ws, "work.smit.json"), `{}`)
	write(t, filepath.Join(ws, "documents", "d", "doc.smit.json"), `{"current":"v1"}`)
	write(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.smit.json"), `{"title":"T"}`)
	write(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.typ"), "= T\n\nSome text.\n")
	return ws
}

// A pic whose source starts with qr: is drawn from the link: vet asks for no image file and no
// asset entry for it, and a qr() call still vets clean.
func TestQRPicIsNotAMissingImage(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := tinyWorkspace(t)
	v1 := filepath.Join(ws, "documents", "d", "v1")
	logos := filepath.ToSlash(filepath.Join(testutil.Workspace(), "shared", "logos"))
	write(t, filepath.Join(v1, "manuscript.smit.json"), `{"title":"T","assets":[{"alias":"local","path":"assets"},{"alias":"logos","path":`+strconv.Quote(logos)+`}]}`)
	write(t, filepath.Join(v1, "assets", "assets.smit.json"), `{}`)
	write(t, filepath.Join(v1, "manuscript.typ"),
		"= T\n\n#pic(\"logos/pot.png\", alt: \"pot\", caption: none)\n\n#pic(\"qr:https://example.org/x\", width: 4cm, alt: \"Scan me\", caption: [Get it])\n\n#qr(\"https://example.org/y\", size: 3cm, alt: \"Y\")\n")
	code, out, _ := call(t, home, "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
	if r := report(t, out); code != 0 || len(r.Errors) != 0 || len(r.Warnings) != 0 {
		t.Fatalf("exit %d, errors %v, warnings %v", code, r.Errors, r.Warnings)
	}
}

// twoDocWorkspace has a clean doc "a", a doc "d" with an unknown-theme error, and a doc folder
// left outside srcDir.
func twoDocWorkspace(t *testing.T) string {
	t.Helper()
	ws := tinyWorkspace(t)
	write(t, filepath.Join(ws, "documents", "d", "v1", "manuscript.smit.json"), `{"title":"T","theme":"nope"}`)
	testutil.CopyDir(t, filepath.Join(ws, "documents", "d"), filepath.Join(ws, "documents", "a"))
	write(t, filepath.Join(ws, "documents", "a", "v1", "manuscript.smit.json"), `{"title":"T"}`)
	write(t, filepath.Join(ws, "lost-doc", "doc.smit.json"), `{"current":"v1"}`)
	return ws
}

// vet with no doc checks every doc in name order, prints one block per doc and a totals line,
// exits 1 on an error, and reports the workspace-level stray-doc once.
func TestVetWorkspaceChecksEveryDoc(t *testing.T) {
	testutil.RequireTools(t)
	ws := twoDocWorkspace(t)
	code, out, errOut := call(t, testutil.Home(t), "vet", "--workspace", ws, "--config", testutil.Config(t))
	if code != 1 || errOut != "" {
		t.Fatalf("exit %d, stderr %q\n%s", code, errOut, out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if last := lines[len(lines)-1]; last != "2 docs, 2 errors, 0 warnings" {
		t.Errorf("totals line %q\n%s", last, out)
	}
	ia, id, iw := strings.Index(out, "== a\n"), strings.Index(out, "== d\n"), strings.Index(out, "== workspace\n")
	if ia < 0 || id < ia || iw < id {
		t.Errorf("blocks out of order or missing:\n%s", out)
	}
	if n := strings.Count(out, "stray-doc"); n != 1 {
		t.Errorf("stray-doc appears %d times, want 1:\n%s", n, out)
	}
	if n := strings.Count(out, "unknown-theme"); n != 1 || id > strings.Index(out, "unknown-theme") {
		t.Errorf("unknown-theme should be in d's block once:\n%s", out)
	}
}

// --json with no doc is one entry per doc, each what single-doc vet --json gives, and the
// workspace findings once.
func TestVetWorkspaceJSON(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := twoDocWorkspace(t)
	code, out, _ := call(t, home, "vet", "--json", "--workspace", ws, "--config", testutil.Config(t))
	var w WorkspaceReport
	if err := json.Unmarshal([]byte(out), &w); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if code != 1 || w.OK || len(w.Docs) != 2 || w.Docs["a"] == nil || w.Docs["d"] == nil {
		t.Fatalf("exit %d, %s", code, out)
	}
	if !w.Docs["a"].OK || w.Docs["d"].OK {
		t.Errorf("a ok %v, d ok %v", w.Docs["a"].OK, w.Docs["d"].OK)
	}
	if len(w.Workspace.Errors) != 1 || w.Workspace.Errors[0].Rule != rules.StrayDoc || len(w.Workspace.Warnings) != 0 {
		t.Errorf("workspace findings: %+v", w.Workspace)
	}
	for name, r := range w.Docs {
		_, single, _ := call(t, home, "vet", name, "--json", "--workspace", ws, "--config", testutil.Config(t))
		sr := report(t, single)
		for _, f := range r.Errors {
			if f.Rule == rules.StrayDoc {
				t.Errorf("%s repeats the workspace finding", name)
			}
		}
		if r.Doc != sr.Doc || r.Version != sr.Version || (r.ContextHash == nil) != (sr.ContextHash == nil) || (r.ContextHash != nil && *r.ContextHash != *sr.ContextHash) {
			t.Errorf("%s differs from single-doc vet", name)
		}
	}
}

// A doc that does not load is an error for that doc; the others still run.
func TestVetWorkspaceDocThatFailsToLoad(t *testing.T) {
	testutil.RequireTools(t)
	ws := twoDocWorkspace(t)
	write(t, filepath.Join(ws, "documents", "a", "doc.smit.json"), `{"current":"v9"}`)
	code, out, _ := call(t, testutil.Home(t), "vet", "--json", "--workspace", ws, "--config", testutil.Config(t))
	var w WorkspaceReport
	if err := json.Unmarshal([]byte(out), &w); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if code != 1 || w.Docs["a"] == nil || w.Docs["a"].OK || len(w.Docs["d"].Errors) == 0 {
		t.Fatalf("exit %d\n%s", code, out)
	}
}

// Reviewer prompts are per doc, so --reviewer with no doc is refused.
func TestVetWorkspaceRefusesReviewer(t *testing.T) {
	testutil.RequireTools(t)
	ws := twoDocWorkspace(t)
	code, out, errOut := call(t, testutil.Home(t), "vet", "--reviewer", "alpha", "--workspace", ws, "--config", testutil.Config(t))
	if code != 2 || out != "" || !strings.Contains(errOut, "--reviewer needs a doc") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
}

// Byte-identical images in assets/ are one duplicate-asset warning that names every file.
func TestDuplicateAssetIsAVetWarning(t *testing.T) {
	testutil.RequireTools(t)
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, filepath.Join(testutil.Root(), "testdata", "broken", "dead-image"), ws)
	assets := filepath.Join(ws, "documents", "d", "v1", "assets")
	pic, err := os.ReadFile(filepath.Join(assets, "pic.png"))
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"page-105-1.png", "page-106-1.png", "page-107-1.png"} {
		if err := os.WriteFile(filepath.Join(assets, n), pic, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	other := append(append([]byte{}, pic...), 0) // different bytes: not a duplicate
	if err := os.WriteFile(filepath.Join(assets, "other.png"), other, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := call(t, testutil.Home(t), "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r := report(t, out)
	var got []string
	for _, f := range r.Warnings {
		if f.Rule == "duplicate-asset" {
			got = append(got, f.Message)
		}
	}
	want := "assets/page-106-1.png, assets/page-107-1.png and assets/pic.png are the same picture as assets/page-105-1.png: keep one"
	if code != 0 || len(got) != 1 || got[0] != want {
		t.Errorf("exit %d, want one finding %q, got %q", code, want, got)
	}
}

// A #pic of a file that is a QR code is a qr-as-picture error that gives the link to write instead.
func TestQRAsPictureIsAVetError(t *testing.T) {
	testutil.RequireTools(t)
	const link = "http://www.example.org/HealthandSafety/form.aspx"
	ws := filepath.Join(t.TempDir(), "ws")
	testutil.CopyDir(t, filepath.Join(testutil.Root(), "testdata", "broken", "dead-image"), ws)
	v1 := filepath.Join(ws, "documents", "d", "v1")
	png, err := qr.Encode(link)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(v1, "assets", "page-39-1.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(v1, "assets", "assets.smit.json"), `{ "pic.png": { "alt": "A pixel" }, "page-39-1.png": { "alt": "Scan" } }`)
	write(t, filepath.Join(v1, "manuscript.typ"), "= T\n\n#pic(\"local/pic.png\", alt: \"A pixel\", caption: none)\n\n#pic(\"local/page-39-1.png\", alt: \"Scan\", caption: none)\n")
	code, out, _ := call(t, testutil.Home(t), "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
	r := report(t, out)
	var got []rules.Finding
	for _, f := range r.Errors {
		if f.Rule == "qr-as-picture" {
			got = append(got, f)
		}
	}
	want := "assets/page-39-1.png is a QR code for " + link + ": write #pic(\"qr:" + link + "\") so every export draws it from the link"
	if code != 1 || len(got) != 1 || got[0].Message != want || got[0].File != "assets/page-39-1.png" {
		t.Errorf("exit %d, findings %+v, want message %q", code, got, want)
	}
}

// A reader of the png export is listed when the doc exports pdf, because the pages are made
// from the same source. The built-in formats always include pdf, so no cascade drops it.
func TestPngReaderFollowsPdf(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := panelWorkspace(t)
	write(t, filepath.Join(ws, "roles", "layout.json"), reviewer("Looks at pages", `, "reads": {"export": "png"}`))
	write(t, filepath.Join(ws, "documents", "doc", "v1", "manuscript.smit.json"), `{"title":"Doc","reviewers":["layout"]}`)
	item := func() ReviewerItem {
		_, out, _ := call(t, home, "vet", "doc", "--json", "--workspace", ws, "--config", testutil.Config(t))
		for _, x := range report(t, out).Reviewers {
			if x.Name == "layout" {
				return x
			}
		}
		t.Fatalf("layout not listed:\n%s", out)
		return ReviewerItem{}
	}
	if x := item(); x.Skipped != "" || !strings.Contains(x.Prompt, "{{export:png}}") {
		t.Errorf("with pdf: %+v", x)
	}
}

// A #go or #qr name that links does not define is an unknown-link error naming the file, the
// line and the name; a name in links that no source uses is an unused-link warning; a clean
// use of every name gives neither.
func TestVetUnknownAndUnusedLinks(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	ws := tinyWorkspace(t)
	v1 := filepath.Join(ws, "documents", "d", "v1")
	write(t, filepath.Join(v1, "manuscript.smit.json"), `{"title":"T","links":{"guide-online":"https://example.org/g","spare-page":"https://example.org/s"}}`)
	for _, c := range []struct {
		body             string
		unknown, unused  int
		wantName, wantLn string
	}{
		{"= T\n\n#go(\"guide-online\")[x]\n#qr(\"guide-online\")\n#go(\"spare-page\")\n\n== Ingredients\n\n==== Steps\n", 0, 0, "", ""},
		{"= T\n\n#go(\"guide-online\")[x]\n#go(\"guide-onlin\")[y]\n#go(\"spare-page\")\n\n== Ingredients\n\n==== Steps\n", 1, 0, `"guide-onlin"`, "line 4"},
		{"= T\n\n#pic(\"qr:nowhere\")\n#go(\"guide-online\")\n\n== Ingredients\n\n==== Steps\n", 1, 1, `"nowhere"`, "line 3"},
	} {
		write(t, filepath.Join(v1, "manuscript.typ"), c.body)
		code, out, _ := call(t, home, "vet", "d", "--json", "--workspace", ws, "--config", testutil.Config(t))
		r := report(t, out)
		unknown, unused := 0, 0
		for _, f := range r.Errors {
			if f.Rule == "unknown-link" && f.File == "manuscript.typ" && strings.Contains(f.Message, c.wantName) && strings.Contains(f.Message, c.wantLn) {
				unknown++
			}
		}
		for _, f := range r.Warnings {
			if f.Rule == "unused-link" && f.File == "manuscript.smit.json" && strings.Contains(f.Message, `"spare-page"`) {
				unused++
			}
		}
		if unknown != c.unknown || unused != c.unused || (c.unknown == 1) != (code == 1) {
			t.Errorf("%q: exit %d, %d unknown-link, %d unused-link: %s", c.body, code, unknown, unused, out)
		}
	}
}

// registry writes a user config that registers the given name -> folder pairs.
func registry(t *testing.T, ws map[string]string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"workspaces": ws})
	p := testutil.Config(t)
	write(t, p, string(b))
	return p
}

// --all-workspaces vets every registered workspace in name order: a "== workspace <name>" line,
// then what vet prints for that workspace alone, with --- between two workspaces.
func TestVetAllWorkspacesSeparatorAndOrder(t *testing.T) {
	testutil.RequireTools(t)
	home := testutil.Home(t)
	wa, wb := twoDocWorkspace(t), twoDocWorkspace(t)
	// registered out of order; the names, not the folders, set the order
	cfg := registry(t, map[string]string{"zeta": wa, "alpha": wb})
	code, out, errOut := call(t, home, "vet", "--all-workspaces", "--config", cfg)
	_, one, _ := call(t, home, "vet", "--workspace", wa, "--config", testutil.Config(t))
	want := "== workspace alpha\n" + one + "\n---\n\n== workspace zeta\n" + one
	if code != 1 || errOut != "" || out != want {
		t.Fatalf("exit %d, stderr %q\n got:\n%s\nwant:\n%s", code, errOut, out, want)
	}
}

func TestVetAllWorkspacesUsage(t *testing.T) {
	home := testutil.Home(t)
	ws := twoDocWorkspace(t)
	cfg := registry(t, map[string]string{"a": ws})
	for _, args := range [][]string{
		{"--all-workspaces", "--workspace", "a"},
		{"--all-workspaces", "d"},
		{"--all-workspaces", "--reviewer", "alpha"},
	} {
		code, out, errOut := call(t, home, append([]string{"vet"}, append(args, "--config", cfg)...)...)
		if code != 2 || out != "" || errOut == "" {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out, errOut)
		}
	}
	_, _, errOut := call(t, home, "vet", "--all-workspaces", "--workspace", "a", "--config", cfg)
	if !strings.Contains(errOut, "vet: --all-workspaces and --workspace cannot be used together") {
		t.Errorf("conflict message: %q", errOut)
	}
	code, out, errOut := call(t, home, "vet", "--all-workspaces", "--config", registry(t, map[string]string{}))
	if code != 1 || out != "" || !strings.Contains(errOut, "no workspaces are registered") {
		t.Errorf("empty: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
}

func TestVetAllWorkspacesMissingFolder(t *testing.T) {
	testutil.RequireTools(t)
	ws, gone := twoDocWorkspace(t), filepath.Join(t.TempDir(), "gone")
	cfg := registry(t, map[string]string{"a": gone, "b": ws})
	code, out, errOut := call(t, testutil.Home(t), "vet", "--all-workspaces", "--config", cfg)
	if code != 1 || !strings.HasPrefix(out, "== workspace b\n") || strings.Contains(out, "---") ||
		errOut != "vet: workspace \"a\" at "+gone+" holds no work.smit.json\n" {
		t.Fatalf("exit %d, stderr %q, stdout %q", code, errOut, out)
	}
}

func TestVetAllWorkspacesJSON(t *testing.T) {
	testutil.RequireTools(t)
	wa, wb := twoDocWorkspace(t), twoDocWorkspace(t)
	cfg := registry(t, map[string]string{"zeta": wa, "alpha": wb})
	code, out, _ := call(t, testutil.Home(t), "vet", "--all-workspaces", "--json", "--config", cfg)
	var r struct {
		OK         bool                       `json:"ok"`
		Workspaces map[string]WorkspaceReport `json:"workspaces"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if code != 1 || r.OK || len(r.Workspaces) != 2 || len(r.Workspaces["alpha"].Docs) != 2 || len(r.Workspaces["zeta"].Docs) != 2 {
		t.Fatalf("exit %d\n%s", code, out)
	}
}
