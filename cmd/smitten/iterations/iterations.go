// Package iterations is the iterations group: the round files of a version, one per round of
// iterate, in <version>/iterations/<run>.json.
//
// A round file says what the round was for, what changed, whether vet was clean and which review
// run the round answered. Its schema is in internal/journal, so a round is checked the same way
// here as anywhere else that reads one.
package iterations

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/journal"
	"smitten/internal/names"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// ListFlags is the flag table of iterations list.
var ListFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "doc", Type: "string", Default: "", Text: "only this doc: every version of it, or one version as <doc>/<version> or with --version"},
	{Name: "version", Type: "string", Default: "", Text: "only this version of --doc"},
	{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {doc, version, file, round, clean}; round is the round number and clean is the round's own clean"},
}

// ShowFlags is the flag table of iterations show.
var ShowFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {doc, version, file, round, errors}; round is the round file's own keys as they sit"},
}

// SaveFlags is the flag table of iterations save.
var SaveFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "file", Type: "string", Default: "", Text: "the round file to save (required); it is checked against the round schema before anything is written"},
	{Name: "run", Type: "string", Default: "", Text: "the name of the round file, <run>.json; without it the file is named with the current day and time to the second, which config <doc> <version> --json previews as nextRun"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {file, path} after writing"},
}

// row is one round file of iterations list.
type row struct {
	Doc     string `json:"doc"`
	Version string `json:"version"`
	File    string `json:"file"`
	Round   int    `json:"round"`
	Clean   bool   `json:"clean"`
}

// showOut is what iterations show prints with --json.
type showOut struct {
	Doc     string          `json:"doc"`
	Version string          `json:"version"`
	File    string          `json:"file"`
	Round   json.RawMessage `json:"round"`
	Errors  []string        `json:"errors"`
}

// saved is what iterations save prints with --json.
type saved struct {
	File string `json:"file"`
	Path string `json:"path"`
}

// RunList prints one line per round file of the versions in scope: the doc, the version, the file,
// the round number and whether the round was clean.
func RunList(args []string, c cli.IO) int {
	const cmd = "iterations list"
	fs := cli.NewFlagSet(cmd, ListFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) > 0 {
		c.Errf("%s: takes no arguments, got %q", cmd, pos)
		return 2
	}
	str, yes := access(fs)
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	vers, err := journal.Versions(s.Workspace, str("doc"), str("version"))
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	rows := []row{}
	var bad []string
	for _, v := range vers {
		for _, r := range journal.Rounds(v.Dir) {
			b, err := os.ReadFile(r.Path)
			if err != nil {
				bad = append(bad, journal.Iterations+"/"+r.File+": cannot read the file: "+err.Error())
				continue
			}
			// A round file that does not fit the schema is listed with what it holds and reported.
			bad = append(bad, journal.Lines(journal.Iterations+"/"+r.File, journal.ValidateRound(b))...)
			n, clean := roundOf(b)
			rows = append(rows, row{Doc: v.Doc, Version: v.Version, File: r.File, Round: n, Clean: clean})
		}
	}
	code := 0
	if len(bad) > 0 {
		code = 1
	}
	if yes("json") {
		printJSON(c, cmd, rows)
		// stdout holds the one JSON document, so a round file that does not fit goes to stderr.
		for _, line := range bad {
			c.Errf("%s: %s", cmd, line)
		}
		return code
	}
	if len(rows) == 0 {
		c.Outf("no iteration rounds")
	}
	t := cli.Table{Head: []string{"DOC", "VERSION", "FILE", "ROUND", "RESULT"}}
	for _, r := range rows {
		clean := "not clean"
		if r.Clean {
			clean = "clean"
		}
		t.Rows = append(t.Rows, []string{r.Doc, r.Version, r.File, strconv.Itoa(r.Round), clean})
	}
	c.Table(t)
	if len(bad) > 0 {
		c.Outf("%s", strings.Join(bad, "\n"))
	}
	if len(rows) > 0 {
		c.Outf("")
		c.Outf("Run smitten iterations show <doc> <version> <file> for one round in full.")
	}
	return code
}

// RunShow prints one round file in full.
func RunShow(args []string, c cli.IO) int {
	const cmd = "iterations show"
	fs := cli.NewFlagSet(cmd, ShowFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 3 {
		c.Errf("%s: give <doc> <version> <file>; iterations list shows the rounds a version holds", cmd)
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
	file := roundName(pos[2])
	if !names.ValidLabel(strings.TrimSuffix(file, ".json")) {
		c.Errf("%s: the round file name %q is letters, digits, dot, dash and underscore, starts with a letter or digit and does not end in a dot", cmd, file)
		return 2
	}
	path := filepath.Join(v.Dir, journal.Iterations, file)
	b, err := os.ReadFile(path)
	if err != nil {
		var held []string
		for _, r := range journal.Rounds(v.Dir) {
			held = append(held, r.File)
		}
		list := "no rounds"
		if len(held) > 0 {
			list = strings.Join(held, ", ")
		}
		c.Errf("%s: %s/%s holds no round file %q; it holds %s", cmd, v.Doc, v.Version, file, list)
		return 2
	}
	bad := []string{}
	bad = append(bad, journal.Lines(journal.Iterations+"/"+file, journal.ValidateRound(b))...)
	data, ok := journal.CompactObject(b)
	if !ok {
		data = "null"
		bad = append(bad, journal.Iterations+"/"+file+": is not one JSON object")
	}
	out := showOut{Doc: v.Doc, Version: v.Version, File: file, Round: json.RawMessage(data), Errors: bad}
	if yes("json") {
		printJSON(c, cmd, out)
		if len(bad) > 0 {
			return 1
		}
		return 0
	}
	c.Outf("%s/%s  %s", v.Doc, v.Version, file)
	c.Outf("")
	indented(c, out.Round)
	if len(bad) > 0 {
		c.Outf("%s", strings.Join(bad, "\n"))
		return 1
	}
	return 0
}

// RunSave writes one round file into a version's iterations folder, naming it with the current day
// and time to the second when --run is not given.
func RunSave(args []string, c cli.IO) int {
	const cmd = "iterations save"
	fs := cli.NewFlagSet(cmd, SaveFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 2 {
		c.Errf("%s: give <doc> <version>; use %s <doc> <version> --file <path> [--run <run>]", cmd, cmd)
		return 2
	}
	str, yes := access(fs)
	src := str("file")
	if src == "" {
		c.Errf("%s: --file <path> is required", cmd)
		return 2
	}
	name := str("run")
	if name == "" {
		name = journal.NextRun(c)
	}
	name = roundName(name)
	if !names.ValidLabel(strings.TrimSuffix(name, ".json")) {
		c.Errf("%s: the round name %q is letters, digits, dot, dash and underscore, starts with a letter or digit and does not end in a dot", cmd, str("run"))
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
	if probs := journal.ValidateRound(b); len(probs) > 0 {
		for _, line := range journal.Lines(filepath.Base(src), probs) {
			c.Errf("%s: %s", cmd, line)
		}
		return 1
	}
	dir := filepath.Join(v.Dir, journal.Iterations)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	path := filepath.Join(dir, name)
	// A round is history: a second round saved under the same name would erase the first.
	if _, err := os.Lstat(path); err == nil {
		c.Errf("%s: %s/%s already holds the round %s, so nothing was written; leave --run out to name the round with the time, or give another name", cmd, v.Doc, v.Version, name)
		return 1
	}
	if err := fsutil.WriteAtomic(path, b); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if yes("json") {
		printJSON(c, cmd, saved{File: name, Path: path})
		return 0
	}
	c.Outf("%s", path)
	return 0
}

// access reads the parsed flags of an iterations verb: str for a value, yes for a flag that was set.
func access(fs *flag.FlagSet) (func(string) string, func(string) bool) {
	return func(n string) string { return fs.Lookup(n).Value.String() },
		func(n string) bool { return fs.Lookup(n).Value.String() == "true" }
}

// versionOf is the <doc> <version> of an iterations verb: one version folder of the workspace.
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

// roundName is the file name of a round: --run and <file> both take the name with or without its
// .json.
func roundName(name string) string {
	if strings.HasSuffix(name, ".json") {
		return name
	}
	return name + ".json"
}

// roundOf reads the round number and clean of a round file. A file that does not fit the schema is
// listed with what it holds: the number when it has one, clean when it says so.
func roundOf(b []byte) (int, bool) {
	var v struct {
		Round json.Number `json:"round"`
		Clean *bool       `json:"clean"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return 0, false
	}
	n, _ := v.Round.Int64()
	clean := false
	if v.Clean != nil {
		clean = *v.Clean
	}
	return int(n), clean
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
