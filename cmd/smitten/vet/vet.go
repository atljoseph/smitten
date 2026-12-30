// Package vet is the vet command: the mechanical check of a manuscript, and the list of
// readers, with their composed prompts, for the review skill.
package vet

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/cli"
	"smitten/internal/intake"
	"smitten/internal/pool"
	"smitten/internal/proofread"
	"smitten/internal/review"
	"smitten/internal/rules"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "all-workspaces", Type: "bool", Default: "false", Text: "vet every workspace the user's user.smit.json registers, in name order, each under a \"== workspace <name>\" line, with --- between them; with --json one object {ok, workspaces: {<name>: report}}; cannot be used with --workspace, a doc or --reviewer"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one JSON object; a reviewers entry is {name, from, reads, description, weight, disposition, prompt | skipped} and, for a composite, also composite (true) and members (the tree, each {reviewer, weight, share, effective, members}, share and effective as numbers from 0 to 1); weight and disposition are the composite's own"},
	{Name: "no-feedback", Type: "bool", Default: "false", Text: "leave feedback entries out"},
	{Name: "reviewer", Type: "string", Default: "", Text: "list only this reviewer, configured or not"},
	{Name: "disposition", Type: "string", Default: "", Text: "the reviewer disposition for this run: easy, fair, hard or roast, for every reviewer it lists, whatever its file or the settings say; needs a doc"},
	{Name: "proofread", Type: "string", Default: "", Text: "print the proofreader that iterate runs after each round, for one kind of run: intake, update or edit; needs a doc; the one the manuscript's proofreaders names for the kind, else a role file called after the kind, in the doc's roles/ or in rolesDir, else the built-in smit-proofreader-<kind>; a named proofreader that is missing, or of another type or kind, exits 2; with --json the report gains proofreader {name, from, kind, prompt}, without it the prompt is printed after the other lines; the review list does not change"},
}

// Report is the --json output.
type Report struct {
	Doc         string           `json:"doc"`
	Version     string           `json:"version"`
	ContextHash *string          `json:"contextHash"`
	Context     *string          `json:"context"`
	OK          bool             `json:"ok"`
	Errors      []rules.Finding  `json:"errors"`
	Warnings    []rules.Finding  `json:"warnings"`
	Feedback    []FeedbackItem   `json:"feedback"`
	Reviewers   []ReviewerItem   `json:"reviewers"`
	NoReviewers string           `json:"noReviewers,omitempty"` // why reviewers is empty
	Proofreader *ProofreaderItem `json:"proofreader,omitempty"`
}

// ProofreaderItem is the proofreader built into iterate, for one kind of run (--proofread).
type ProofreaderItem struct {
	Name string `json:"name"`
	// From is where it was chosen from: manuscript, workspace or built-in.
	From   string `json:"from"`
	Kind   string `json:"kind"`
	Prompt string `json:"prompt"`
}

// FeedbackItem is one matching feedback entry.
type FeedbackItem struct {
	Target string `json:"target"`
	ID     string `json:"id"`
	Fix    string `json:"fix"`
}

// ReviewerItem is one reader the review skill runs.
type ReviewerItem struct {
	Name        string `json:"name"`
	From        string `json:"from"`
	Reads       any    `json:"reads"`
	Description string `json:"description"`
	// WeightFrom and DispositionFrom are where the value was set: command, reviewer (its own file, or the built-in
	// that extends), manuscript, doc, workspace, user, or default when nobody set one.
	Weight          string `json:"weight"`
	WeightFrom      string `json:"weightFrom"`
	Disposition     string `json:"disposition"`
	DispositionFrom string `json:"dispositionFrom"`
	// Composite is set for a composite: one reader wearing the hats of Members, the tree of
	// reviewers (name, weight, share, effective, members) it expands to.
	Composite bool         `json:"composite,omitempty"`
	Members   []*pool.Node `json:"members,omitempty"`
	Prompt    string       `json:"prompt,omitempty"`
	Skipped   string       `json:"skipped,omitempty"`
}

// WorkspaceReport is the --json output of vet with no doc: one report per doc, by doc name,
// and the workspace-level findings once.
type WorkspaceReport struct {
	OK        bool               `json:"ok"`
	Docs      map[string]*Report `json:"docs"`
	Workspace Findings           `json:"workspace"`
}

// Findings is the workspace-level findings, split like a Report's.
type Findings struct {
	Errors   []rules.Finding `json:"errors"`
	Warnings []rules.Finding `json:"warnings"`
}

// options are what one doc's vet needs besides the doc.
type options struct {
	noFeedback bool
	only       string
	disp       string // the disposition of every reader this run
	proofread  string // the kind of iterate run to print the proofreader for
	stray      bool   // run the workspace-level checks too (single-doc vet)
}

// Run is the command.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("vet", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("vet: %v", err)
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	if len(pos) > 2 {
		c.Errf("vet: use vet [<doc> [<version>]] [--json] [--no-feedback] [--reviewer <name>] [--disposition <easy|fair|hard|roast>] [--proofread <intake|update|edit>]")
		return 2
	}
	if len(pos) == 0 && str("reviewer") != "" {
		c.Errf("vet: --reviewer needs a doc, because reviewer prompts are per doc; name one: vet <doc> --reviewer %s", str("reviewer"))
		return 2
	}
	if d := str("disposition"); d != "" {
		if !review.ValidDisposition(d) {
			c.Errf("vet: --disposition takes %s, not %q", review.DispositionChoice(), d)
			return 2
		}
		if len(pos) == 0 {
			c.Errf("vet: --disposition needs a doc, because reviewer prompts are per doc; name one: vet <doc> --disposition %s", d)
			return 2
		}
	}
	if kind := str("proofread"); kind != "" {
		if !proofread.ValidKind(kind) {
			c.Errf("vet: --proofread takes %s, not %q", strings.Join(proofread.Kinds, ", "), kind)
			return 2
		}
		if len(pos) == 0 {
			c.Errf("vet: --proofread needs a doc, because the prompt is per doc; name one: vet <doc> --proofread %s", kind)
			return 2
		}
	}
	allWs := str("all-workspaces") == "true"
	if allWs && (str("workspace") != "" || len(pos) > 0 || str("reviewer") != "") {
		if str("workspace") != "" {
			c.Errf("vet: --all-workspaces and --workspace cannot be used together")
		} else {
			c.Errf("vet: --all-workspaces vets every workspace as a whole; it takes no doc and no --reviewer")
		}
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: !allWs, Lenient: true})
	if err != nil {
		return session.Fail(c, err)
	}
	o := options{noFeedback: str("no-feedback") == "true", only: str("reviewer"), disp: str("disposition"), proofread: str("proofread"), stray: true}
	if allWs {
		return runAll(c, s, o, str("json") == "true")
	}
	if len(pos) == 0 {
		return runWorkspace(c, s, o, str("json") == "true")
	}
	version := ""
	if len(pos) > 1 {
		version = pos[1]
	}
	rep, all, err := vetDoc(c, s, pos[0], version, o)
	if err != nil {
		return session.Fail(c, err)
	}
	return finish(c, rep, all, str("json") == "true")
}

// runAll vets every workspace the user config registers, in name order, with the no-doc vet of
// each. A registered folder with no work.smit.json is named on stderr and skipped; the exit is 1.
func runAll(c cli.IO, s *session.Session, o options, asJSON bool) int {
	if len(s.User.Workspaces) == 0 {
		c.Errf("vet: no workspaces are registered in %s", s.UserPath)
		return 1
	}
	names := s.RegisteredNames()
	code := 0
	first := true
	reports := map[string]*WorkspaceReport{}
	for _, n := range names {
		ws := settings.AbsFrom(c.HomeDir, c.WorkDir, s.User.Workspaces[n])
		if _, err := os.Stat(filepath.Join(ws, "work.smit.json")); err != nil {
			c.Errf("vet: workspace %q at %s holds no work.smit.json", n, ws)
			code = 1
			continue
		}
		one := *s
		one.Workspace = ws
		rep, lines, err := vetWorkspace(c, &one, o)
		if err != nil {
			c.Errf("vet: workspace %q: %v", n, err)
			code = 1
			continue
		}
		if !rep.OK {
			code = 1
		}
		reports[n] = rep
		if asJSON {
			continue
		}
		if !first {
			c.Outf("")
			c.Outf("---")
			c.Outf("")
		}
		first = false
		c.Outf("== workspace %s", n)
		for _, l := range lines {
			c.Outf("%s", l)
		}
	}
	if asJSON {
		writeJSON(c, struct {
			OK         bool                        `json:"ok"`
			Workspaces map[string]*WorkspaceReport `json:"workspaces"`
		}{code == 0, reports})
	}
	return code
}

// runWorkspace prints the no-doc vet of the session's workspace and exits 1 on an error.
func runWorkspace(c cli.IO, s *session.Session, o options, asJSON bool) int {
	out, lines, err := vetWorkspace(c, s, o)
	if err != nil {
		return session.Fail(c, err)
	}
	if asJSON {
		writeJSON(c, out)
	} else {
		for _, l := range lines {
			c.Outf("%s", l)
		}
	}
	if out.OK {
		return 0
	}
	return 1
}

// vetWorkspace vets the current version of every doc, in name order, then the workspace-level
// checks once, and returns the report and the text lines. A doc that does not load is an error
// for that doc; the others still run.
func vetWorkspace(c cli.IO, s *session.Session, o options) (*WorkspaceReport, []string, error) {
	docs := settings.ListDocs(s.Workspace)
	if len(docs) == 0 {
		return nil, nil, fmt.Errorf("the workspace %s has no doc to vet", s.Workspace)
	}
	sort.Strings(docs)
	o.stray = false
	out := &WorkspaceReport{Docs: map[string]*Report{}}
	errs, warns := 0, 0
	var text []string
	for _, d := range docs {
		rep, all, err := vetDoc(c, s, d, "", o)
		if err != nil {
			rep = &Report{Doc: d}
			all = []rules.Finding{{Rule: rules.BadOption, File: filepath.ToSlash(filepath.Join(settings.Join(s.Workspace, settings.LoadDirs(s.Workspace).Src), d)), Message: err.Error()}}
		}
		fillReport(rep, all)
		out.Docs[d] = rep
		errs, warns = errs+len(rep.Errors), warns+len(rep.Warnings)
		text = append(text, "== "+d)
		text = append(text, reportLines(rep)...)
	}
	wsFindings := strayDocs(s.Workspace, settings.LoadDirs(s.Workspace), s.Workspace)
	rules.Sort(wsFindings)
	out.Workspace = Findings{Errors: []rules.Finding{}, Warnings: []rules.Finding{}}
	for _, f := range wsFindings {
		if f.Severity() == rules.Error {
			out.Workspace.Errors = append(out.Workspace.Errors, f)
		} else {
			out.Workspace.Warnings = append(out.Workspace.Warnings, f)
		}
	}
	errs, warns = errs+len(out.Workspace.Errors), warns+len(out.Workspace.Warnings)
	out.OK = errs == 0
	text = append(text, wsLines(out.Workspace)...)
	text = append(text, fmt.Sprintf("%d docs, %d errors, %d warnings", len(docs), errs, warns))
	return out, text, nil
}

// wsLines is the "== workspace" block of the workspace-level findings; none when there are none.
func wsLines(f Findings) []string {
	if len(f.Errors)+len(f.Warnings) == 0 {
		return nil
	}
	lines := []string{"== workspace"}
	for _, e := range f.Errors {
		lines = append(lines, e.Line())
	}
	for _, w := range f.Warnings {
		lines = append(lines, w.Line())
	}
	return lines
}

// vetDoc runs every check on one doc and returns its report and findings. The error is for a
// doc or a tool that cannot be read at all.
func vetDoc(c cli.IO, s *session.Session, doc, version string, o options) (*Report, []rules.Finding, error) {
	assets, _ := s.Home.FindItem("assets")
	res, err := settings.Resolve(s.Workspace, doc, version, s.BuiltIn, s.User, s.UserFindings, assets, c.HomeDir)
	if err != nil {
		return nil, nil, err
	}
	rep := &Report{Doc: doc, Version: res.Version}
	// a config file that does not read: report every one, skip the checks that need the settings
	for _, f := range res.Findings {
		if f.Rule == rules.BadJSON || f.Rule == rules.UnknownField || f.Rule == rules.BadOption {
			return rep, res.Findings, nil
		}
	}
	pi := tools.Inspect(s.Home, "pandoc")
	if msg := pi.Problem(); msg != "" {
		return nil, nil, fmt.Errorf("%s", msg)
	}
	themes, looked := s.Home.FindItem("themes")
	if themes == "" {
		return nil, nil, fmt.Errorf("the themes folder was not found. Looked in: %s. Set SMITTEN_HOME to a folder that holds themes/, fonts/ and assets/, or use a dev build.", strings.Join(looked, "; "))
	}
	work, err := os.MkdirTemp(session.TmpParent(c), "smitten-work-")
	if err != nil {
		return nil, nil, fmt.Errorf("cannot make a temporary folder: %v", err)
	}
	defer os.RemoveAll(work)
	pandoc, _ := filepath.Abs(pi.Path)
	p, err := assemble.Prepare(assemble.Input{Res: res, Pandoc: pandoc, Env: c.Env, Work: work})
	if err != nil {
		return nil, nil, err
	}
	// When assembly stops on an error (missing-include, bad-option on an include, or unsafe-code), there is
	// no manuscript text to hand out: context and contextHash are null and no reader is listed.
	assembled := true
	for _, f := range p.Findings {
		if f.Rule == rules.MissingInclude || f.Rule == rules.BadOption || f.Rule == rules.UnsafeCode {
			assembled = false
		}
	}
	if assembled {
		rep.Context, rep.ContextHash = &p.Text, &p.Hash
	}

	v := &vetter{res: res, ws: s.Workspace, dirs: settings.LoadDirs(s.Workspace), p: p, themes: themes, home: c.HomeDir, env: c.Env, work: work, noFeedback: o.noFeedback, only: o.only, disp: o.disp}
	all := append([]rules.Finding{}, res.Findings...)
	all = append(all, p.Findings...)
	for _, f := range p.Files {
		if text, err := assemble.ReadText(f); err == nil {
			rel, _ := filepath.Rel(res.VersionDir, f)
			all = append(all, rules.CheckSwallowedSemicolon(text, filepath.ToSlash(rel))...)
			all = append(all, rules.CheckColors(text, filepath.ToSlash(rel), res.Settings.Colors.Named)...)
		}
	}
	all = append(all, checkSectionFileOrder(res.VersionDir, p.Files)...)
	all = append(all, v.theme()...)
	if ti := tools.Inspect(s.Home, "typst"); ti.Problem() == "" {
		v.typst, _ = filepath.Abs(ti.Path)
	} else {
		v.typstMsg = ti.Problem()
	}
	v.fontDirs = s.Home.FontDirs(s.Workspace)
	all = append(all, v.checkPool()...)
	if v.fatal != "" {
		return nil, nil, fmt.Errorf("%s", v.fatal)
	}
	if v.only != "" && (!v.hasReviewerFile(v.only) || v.reviewers[v.rev(v.only)] == nil) {
		known := make([]string, 0, len(v.reviewers))
		for n := range v.reviewers {
			known = append(known, n)
		}
		sort.Strings(known)
		return nil, nil, fmt.Errorf("the reviewer %q is not a loadable reviewer in %s, in %s or built in. Known reviewers: %s", v.only, settings.DocRolesDir(s.Workspace, res.Doc), settings.Join(s.Workspace, v.dirs.Roles), strings.Join(known, ", "))
	}
	all = append(all, v.checkFiles()...)
	all = append(all, v.checkGlyphs()...)
	all = append(all, v.checkPaper()...)
	all = append(all, v.checkFonts(s.Home, c)...)
	rec, ifs := intake.Load(filepath.Join(res.VersionDir, intake.File), intake.File)
	all = append(all, ifs...)
	all = append(all, rec.Unchecked(intake.File)...)
	all = append(all, v.checkOutDir()...)
	if o.stray {
		all = append(all, v.checkStrayDocs()...)
	}
	fb, fbFindings := v.feedback()
	all = append(all, fbFindings...)
	rep.Feedback = fb
	if assembled {
		rep.Reviewers = v.panel()
		if o.proofread != "" {
			pr, err := proofread.Select(s.Workspace, res.Doc, o.proofread, res.Layers.Manuscript.Proofreaders)
			if err != nil {
				return nil, nil, err
			}
			rep.Proofreader = &ProofreaderItem{Name: pr.Name, From: pr.From, Kind: pr.Kind, Prompt: review.Frame() + "\n\n" + pr.Prompt()}
		}
		all = append(all, v.extra...)
	}
	if len(rep.Reviewers) == 0 {
		rep.NoReviewers = v.noReviewers(assembled)
	}
	return rep, all, nil
}

// fillReport sorts the findings into the report's errors and warnings and fills the empty lists.
func fillReport(rep *Report, all []rules.Finding) {
	rules.Sort(all)
	rep.Errors, rep.Warnings = []rules.Finding{}, []rules.Finding{}
	for _, f := range all {
		if f.Severity() == rules.Error {
			rep.Errors = append(rep.Errors, f)
		} else {
			rep.Warnings = append(rep.Warnings, f)
		}
	}
	if rep.Feedback == nil {
		rep.Feedback = []FeedbackItem{}
	}
	if rep.Reviewers == nil {
		rep.Reviewers = []ReviewerItem{}
	}
	rep.OK = len(rep.Errors) == 0
}

// reportLines is the text output of one report.
func reportLines(rep *Report) []string {
	var out []string
	for _, f := range rep.Errors {
		out = append(out, f.Line())
	}
	for _, f := range rep.Warnings {
		out = append(out, f.Line())
	}
	stars := false
	for _, r := range rep.Reviewers {
		weight, disposition := starred(r.Weight, r.WeightFrom), starred(r.Disposition, r.DispositionFrom)
		stars = stars || strings.Contains(weight+disposition, "*")
		out = append(out, fmt.Sprintf("reviewer %s (%s, %s, %s)", r.Name, r.From, weight, disposition))
	}
	if stars {
		out = append(out, "* is a default: the reviewer's own file does not set it")
	}
	if rep.Proofreader != nil {
		out = append(out, fmt.Sprintf("proofreader %s (%s, %s)", rep.Proofreader.Name, rep.Proofreader.From, rep.Proofreader.Kind), rep.Proofreader.Prompt)
	}
	for _, f := range rep.Feedback {
		out = append(out, fmt.Sprintf("feedback %s %s: %s", f.Target, f.ID, f.Fix))
	}
	return out
}

func writeJSON(c cli.IO, v any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
	c.Stdout.Write(b.Bytes())
}

// finish sorts the findings and prints the report. The report goes to stdout whether vet
// exits 0 or 1.
func finish(c cli.IO, rep *Report, all []rules.Finding, asJSON bool) int {
	fillReport(rep, all)
	if asJSON {
		writeJSON(c, rep)
	} else {
		for _, l := range reportLines(rep) {
			c.Outf("%s", l)
		}
		if rep.NoReviewers != "" {
			c.Outf("no reviewers: %s", rep.NoReviewers)
		}
		// always said, so a doc that passes does not read as vet having done nothing
		c.Outf("%s/%s: %d errors, %d warnings", rep.Doc, rep.Version, len(rep.Errors), len(rep.Warnings))
	}
	if rep.OK {
		return 0
	}
	return 1
}

// checkSectionFileOrder gives section-file-order from the files the manuscript read, in include order:
// the ones that sit directly in sections/.
func checkSectionFileOrder(versionDir string, files []string) []rules.Finding {
	var names []string
	seen := map[string]bool{}
	for _, f := range files {
		rel, err := filepath.Rel(versionDir, f)
		if err != nil || filepath.ToSlash(filepath.Dir(rel)) != "sections" || seen[f] {
			continue
		}
		seen[f] = true
		names = append(names, filepath.Base(f))
	}
	return rules.CheckSectionFileOrder(names, "manuscript.typ")
}
