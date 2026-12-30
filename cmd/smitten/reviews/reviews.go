// Package reviews is the reviews group: the review runs of a finished version, the findings each
// reader saved in them, and whether the run is closed.
//
// A version keeps its reviews in <version>/reviews/<run>/: one findings file per reader
// (<reviewer>.json) and a run.json that says whether the run is closed. A run folder with no
// run.json is open. The schema of every file is in internal/journal, so a file is checked the same
// way here, in vet and in any command that reads a review later.
package reviews

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/journal"
	"smitten/internal/names"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// ListFlags is the flag table of reviews list.
var ListFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "doc", Type: "string", Default: "", Text: "only this doc: every version of it, or one version as <doc>/<version> or with --version"},
	{Name: "version", Type: "string", Default: "", Text: "only this version of --doc"},
	{Name: "open", Type: "bool", Default: "false", Text: "only the runs that are not closed; cannot be used with --closed"},
	{Name: "closed", Type: "bool", Default: "false", Text: "only the runs that are closed; cannot be used with --open"},
	{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {doc, version, run, closed, findings}; findings are the findings file names of the run, run.json left out"},
}

// ShowFlags is the flag table of reviews show.
var ShowFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {doc, version, run, closed, closedOn, reviewers, checkoff, errors}; reviewers is one entry per findings file, {file, findings} with findings the file's own keys as they sit; checkoff is one entry per finding, {reviewer, issue, state, rounds}, with state done, failed, rejected, later or open and rounds the round files that answered it"},
}

// SaveFlags is the flag table of reviews save.
var SaveFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "reviewer", Type: "string", Default: "", Text: "the reader the file is saved for (required): a run keeps one file per reader, <reviewer>.json, and the file's own reviewer key must be this name"},
	{Name: "file", Type: "string", Default: "", Text: "the findings file to save (required); it is checked against the findings schema before anything is written"},
	{Name: "run", Type: "string", Default: "", Text: "the review run to save into; without it the run is named with the current day and time to the second, which config <doc> <version> --json previews as nextRun"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {reviewer, run, file, path} after writing"},
}

// CloseFlags is the flag table of reviews close and reviews reopen, which write the same file.
var CloseFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {doc, version, run, closed, closedOn, path}"},
}

// ReopenFlags is the flag table of reviews reopen.
var ReopenFlags = CloseFlags

// row is one review run of reviews list.
type row struct {
	Doc      string   `json:"doc"`
	Version  string   `json:"version"`
	Run      string   `json:"run"`
	Closed   bool     `json:"closed"`
	Findings []string `json:"findings"`
}

// shown is one findings file of reviews show: its name and its own keys.
type shown struct {
	File     string          `json:"file"`
	Findings json.RawMessage `json:"findings"`
}

// showOut is what reviews show prints with --json.
type showOut struct {
	Doc       string   `json:"doc"`
	Version   string   `json:"version"`
	Run       string   `json:"run"`
	Closed    bool     `json:"closed"`
	ClosedOn  string   `json:"closedOn"`
	Reviewers []shown  `json:"reviewers"`
	Checkoff  []check  `json:"checkoff"`
	Errors    []string `json:"errors"`
}

// saved is what reviews save prints with --json.
type saved struct {
	Reviewer string `json:"reviewer"`
	Run      string `json:"run"`
	File     string `json:"file"`
	Path     string `json:"path"`
}

// statusOut is what reviews close and reviews reopen print with --json.
type statusOut struct {
	Doc      string `json:"doc"`
	Version  string `json:"version"`
	Run      string `json:"run"`
	Closed   bool   `json:"closed"`
	ClosedOn string `json:"closedOn"`
	Path     string `json:"path"`
}

// RunList prints one line per review run of the versions in scope: the doc, the version, the run
// folder, whether it is closed and the findings files it holds.
func RunList(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("reviews list", ListFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("reviews list: %v", err)
		return 2
	}
	if len(pos) > 0 {
		c.Errf("reviews list: takes no arguments, got %q", pos)
		return 2
	}
	str, yes := access(fs)
	if yes("open") && yes("closed") {
		c.Errf("reviews list: --open and --closed cannot be used together")
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	vers, err := journal.Versions(s.Workspace, str("doc"), str("version"))
	if err != nil {
		c.Errf("reviews list: %v", err)
		return 2
	}
	rows := []row{}
	var bad []string
	for _, v := range vers {
		for _, r := range journal.Runs(v.Dir) {
			// A run.json that does not fit the schema is listed as open and reported: the run is
			// there whether or not its status reads.
			if _, probs := journal.ReadStatus(r.Path); len(probs) > 0 {
				bad = append(bad, journal.Lines(relRun(r.Name, journal.RunFile), probs)...)
			}
			if (yes("open") && r.Status.Closed) || (yes("closed") && !r.Status.Closed) {
				continue
			}
			files := r.Files
			if files == nil {
				files = []string{}
			}
			rows = append(rows, row{Doc: v.Doc, Version: v.Version, Run: r.Name, Closed: r.Status.Closed, Findings: files})
		}
	}
	code := 0
	if len(bad) > 0 {
		code = 1
	}
	if yes("json") {
		printJSON(c, "reviews list", rows)
		// stdout holds the one JSON document, so a run.json that does not fit goes to stderr.
		for _, line := range bad {
			c.Errf("reviews list: %s", line)
		}
		return code
	}
	if len(rows) == 0 {
		c.Outf("no review runs")
	}
	t := cli.Table{Head: []string{"DOC", "VERSION", "RUN", "STATUS", "FINDINGS"}}
	for _, r := range rows {
		t.Rows = append(t.Rows, []string{r.Doc, r.Version, r.Run, state(r.Closed, ""), fileNames(r.Findings)})
	}
	c.Table(t)
	printProblems(c, bad)
	if len(rows) > 0 {
		c.Outf("")
		c.Outf("Run smitten reviews show <doc> <version> <run> for one run in full.")
	}
	return code
}

// RunShow prints one review run in full: its status and every findings file it holds.
func RunShow(args []string, c cli.IO) int {
	const cmd = "reviews show"
	fs := cli.NewFlagSet(cmd, ShowFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 3 {
		c.Errf("%s: give <doc> <version> <run>; reviews list shows the runs a version holds", cmd)
		return 2
	}
	str, yes := access(fs)
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	v, code := versionOf(c, cmd, s, pos[0], pos[1])
	if code != 0 {
		return code
	}
	dir, code := runDir(c, cmd, v, pos[2])
	if code != 0 {
		return code
	}
	run := pos[2]
	bad := []string{}
	st, probs := journal.ReadStatus(dir)
	bad = append(bad, journal.Lines(relRun(run, journal.RunFile), probs)...)
	reviewers := []shown{}
	checks := []check{}
	fixes := fixesOf(v.Dir, run)
	for _, name := range findings(dir) {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			bad = append(bad, relRun(run, name)+": cannot read the file: "+err.Error())
			continue
		}
		bad = append(bad, journal.Lines(relRun(run, name), journal.ValidateFindings(b))...)
		data, ok := journal.CompactObject(b)
		if !ok {
			data = "null"
		}
		reviewers = append(reviewers, shown{File: name, Findings: json.RawMessage(data)})
		if f, err := journal.DecodeFindings(b); err == nil {
			checks = append(checks, checkoff(f, fixes)...)
		}
	}
	out := showOut{Doc: v.Doc, Version: v.Version, Run: run, Closed: st.Closed, ClosedOn: st.ClosedOn, Reviewers: reviewers, Checkoff: checks, Errors: bad}
	if yes("json") {
		printJSON(c, cmd, out)
		if len(bad) > 0 {
			return 1
		}
		return 0
	}
	c.Outf("%s/%s  %s  %s", v.Doc, v.Version, pos[2], state(st.Closed, st.ClosedOn))
	for _, r := range reviewers {
		c.Outf("")
		c.Outf("%s", r.File)
		indented(c, r.Findings)
	}
	if len(checks) > 0 {
		c.Outf("")
		c.Outf("Check-off")
	}
	for _, k := range checks {
		line := "  " + k.State + "  " + k.Reviewer + ": " + k.Issue
		if len(k.Rounds) > 0 {
			line += "  (" + journal.Iterations + "/" + strings.Join(k.Rounds, ", ") + ")"
		}
		c.Outf("%s", line)
	}
	printProblems(c, bad)
	if len(bad) > 0 {
		return 1
	}
	return 0
}

// RunSave writes one reader's findings file into a review run, naming the run with the current day
// and time to the second when --run is not given.
func RunSave(args []string, c cli.IO) int {
	const cmd = "reviews save"
	fs := cli.NewFlagSet(cmd, SaveFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 2 {
		c.Errf("%s: give <doc> <version>; use %s <doc> <version> --reviewer <name> --file <path> [--run <run>]", cmd, cmd)
		return 2
	}
	str, yes := access(fs)
	reviewer := str("reviewer")
	if reviewer == "" {
		c.Errf("%s: --reviewer <name> is required", cmd)
		return 2
	}
	if !names.ValidLabel(reviewer) {
		c.Errf("%s: the reviewer name %q is letters, digits, dot, dash and underscore, starts with a letter or digit and does not end in a dot", cmd, reviewer)
		return 2
	}
	if reviewer+".json" == journal.RunFile {
		c.Errf("%s: the reviewer name %q would write %s, the run's own status file", cmd, reviewer, journal.RunFile)
		return 2
	}
	src := str("file")
	if src == "" {
		c.Errf("%s: --file <path> is required", cmd)
		return 2
	}
	run := str("run")
	if run == "" {
		run = journal.NextRun(c)
	}
	if !names.ValidLabel(run) {
		c.Errf("%s: the run name %q is letters, digits, dot, dash and underscore, starts with a letter or digit and does not end in a dot", cmd, run)
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	v, code := versionOf(c, cmd, s, pos[0], pos[1])
	if code != 0 {
		return code
	}
	src = settings.AbsFrom(c.HomeDir, c.WorkDir, src)
	b, err := os.ReadFile(src)
	if err != nil {
		c.Errf("%s: cannot read %s: %v", cmd, src, err)
		return 2
	}
	if probs := journal.ValidateFindings(b); len(probs) > 0 {
		for _, line := range journal.Lines(filepath.Base(src), probs) {
			c.Errf("%s: %s", cmd, line)
		}
		return 1
	}
	var f journal.Findings
	if err := json.Unmarshal(b, &f); err != nil { // a file that fits the schema reads
		c.Errf("%s: cannot read %s: %v", cmd, src, err)
		return 1
	}
	if f.Reviewer != reviewer {
		c.Errf("%s: the file says its reviewer is %q, not %q; give --reviewer %q or fix the file", cmd, f.Reviewer, reviewer, f.Reviewer)
		return 1
	}
	dir := filepath.Join(v.Dir, journal.Reviews, run)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	path := filepath.Join(dir, reviewer+".json")
	if err := fsutil.WriteAtomic(path, b); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if yes("json") {
		printJSON(c, cmd, saved{Reviewer: reviewer, Run: run, File: reviewer + ".json", Path: path})
		return 0
	}
	c.Outf("%s", path)
	return 0
}

// RunClose closes a review run: the run is over, its findings answered or set aside.
func RunClose(args []string, c cli.IO) int { return setStatus(c, "reviews close", args, true) }

// RunReopen opens a review run again, after close.
func RunReopen(args []string, c cli.IO) int { return setStatus(c, "reviews reopen", args, false) }

// setStatus writes the run.json of one run, closed or open. A run closed before keeps its first day, which
// is written nowhere else, so a run.json that is there and cannot be read stops the command.
func setStatus(c cli.IO, cmd string, args []string, closed bool) int {
	fs := cli.NewFlagSet(cmd, CloseFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 3 {
		c.Errf("%s: give <doc> <version> <run>; reviews list --open shows the runs that are open", cmd)
		return 2
	}
	str, yes := access(fs)
	if !names.ValidLabel(pos[2]) {
		c.Errf("%s: the run name %q is letters, digits, dot, dash and underscore, starts with a letter or digit and does not end in a dot", cmd, pos[2])
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	v, code := versionOf(c, cmd, s, pos[0], pos[1])
	if code != 0 {
		return code
	}
	dir, code := runDir(c, cmd, v, pos[2])
	if code != 0 {
		return code
	}
	path := filepath.Join(dir, journal.RunFile)
	if _, err := os.ReadFile(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		c.Errf("%s: cannot read %s, so it was left alone: %v", cmd, path, err)
		return 2
	}
	on := ""
	if st, _ := journal.ReadStatus(dir); closed && st.Closed {
		on = st.ClosedOn
	} else {
		if err := fsutil.WriteAtomic(path, journal.StatusJSON(c, closed)); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 2
		}
		if closed {
			on = journal.Date(c)
		}
	}
	if yes("json") {
		printJSON(c, cmd, statusOut{Doc: v.Doc, Version: v.Version, Run: pos[2], Closed: closed, ClosedOn: on, Path: path})
		return 0
	}
	if closed {
		c.Outf("%s/%s  %s  closed on %s", v.Doc, v.Version, pos[2], on)
	} else {
		c.Outf("%s/%s  %s  open", v.Doc, v.Version, pos[2])
	}
	return 0
}

// access reads the parsed flags of a reviews verb: str for a value, yes for a flag that was set.
func access(fs *flag.FlagSet) (func(string) string, func(string) bool) {
	return func(n string) string { return fs.Lookup(n).Value.String() },
		func(n string) bool { return fs.Lookup(n).Value.String() == "true" }
}

// versionOf is the <doc> <version> of a reviews verb: one version folder of the workspace.
func versionOf(c cli.IO, cmd string, s *session.Session, doc, version string) (journal.Version, int) {
	vers, err := journal.Versions(s.Workspace, doc, version)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return journal.Version{}, 2
	}
	if len(vers) != 1 {
		c.Errf("%s: %s/%s is not a version of %s", cmd, doc, version, s.Workspace)
		return journal.Version{}, 2
	}
	return vers[0], 0
}

// runDir is the folder of one review run, and an error naming the runs the version holds when the
// run is not there.
func runDir(c cli.IO, cmd string, v journal.Version, run string) (string, int) {
	dir := filepath.Join(v.Dir, journal.Reviews, run)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		var names []string
		for _, r := range journal.Runs(v.Dir) {
			names = append(names, r.Name)
		}
		held := "no runs"
		if len(names) > 0 {
			held = strings.Join(names, ", ")
		}
		c.Errf("%s: %s/%s holds no review run %q; it holds %s", cmd, v.Doc, v.Version, run, held)
		return "", 2
	}
	return dir, 0
}

// relRun is the path of one file of a review run, as the version folder sees it.
func relRun(run, name string) string {
	return journal.Reviews + "/" + run + "/" + name
}

// findings lists the findings file names of a run folder, run.json left out, in name order.
func findings(dir string) []string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || e.Name() == journal.RunFile || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		out = append(out, e.Name())
	}
	return out
}

// state is a run's status as one word: open, or closed with the day it was closed.
func state(closed bool, on string) string {
	if !closed {
		return "open"
	}
	if on == "" {
		return "closed"
	}
	return "closed on " + on
}

// fileNames is the findings files of a run as one line, or what to say when it holds none.
func fileNames(files []string) string {
	if len(files) == 0 {
		return "(no findings files)"
	}
	return strings.Join(files, ", ")
}

// printProblems writes the schema problems of the files a command read, one line each.
func printProblems(c cli.IO, bad []string) {
	if len(bad) == 0 {
		return
	}
	c.Outf("%s", strings.Join(bad, "\n"))
}

// indented writes one file's own JSON, indented, as it sits on disk.
func indented(c cli.IO, data json.RawMessage) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		c.Outf("%s", string(data))
		return
	}
	c.Stdout.Write(append(buf.Bytes(), '\n'))
}

// printJSON writes v as one compact JSON document on stdout, so a program can parse it whole.
func printJSON(c cli.IO, cmd string, v any) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		c.Errf("%s: %v", cmd, err)
		return
	}
	c.Stdout.Write(b.Bytes())
}
