// Package search is the search command: it finds words in the text of the docs, whatever the markup
// between them, and says under which heading and at which line they are.
package search

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"smitten/internal/assemble"
	"smitten/internal/assetmeta"
	"smitten/internal/cli"
	"smitten/internal/journal"
	"smitten/internal/names"
	"smitten/internal/rules"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "in", Type: "string", Default: "sections", Text: "where to look: sections (the text of the doc), reviews (what the reviewers found), settings (the .smit.json files) or notes (the .md files beside the doc, such as ABOUT.md)"},
	{Name: "doc", Type: "string", Default: "", Text: "only this doc: <doc> (its current version) or <doc>/<version>"},
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "all-workspaces", Type: "bool", Default: "false", Text: "search every workspace the user's user.smit.json registers; cannot be used with --workspace or --doc"},
	{Name: "regex", Type: "bool", Default: "false", Text: "read the words as a regular expression (Go's syntax)"},
	{Name: "limit", Type: "int", Default: "20", Text: "print at most this many places; 0 prints all"},
	{Name: "json", Type: "bool", Default: "false", Text: "print one compact JSON object {total, hits}: total counts every place found, hits holds up to --limit of them, each {workspace, doc, version, file, line, heading, text}; doc and version are empty for the workspace's own file"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
}

// places are the values of --in.
var places = []string{"sections", "reviews", "settings", "notes"}

// hit is one passage that holds the words.
type hit struct {
	Workspace string `json:"workspace"`
	Doc       string `json:"doc"`
	Version   string `json:"version"`
	File      string `json:"file"`           // absolute
	Line      int    `json:"line,omitempty"` // left out for a review: a finding is not one line
	Heading   string `json:"heading"`
	Text      string `json:"text"`
}

// Run prints the places that hold the words.
func Run(args []string, c cli.IO) int {
	const cmd = "search"
	fs := cli.NewFlagSet(cmd, Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	yes := func(n string) bool { return str(n) == "true" }
	words := strings.TrimSpace(strings.Join(pos, " "))
	if words == "" {
		c.Errf("%s: give the words to look for; use %s \"<words>\"", cmd, cmd)
		return 2
	}
	in := str("in")
	if !slices.Contains(places, in) {
		c.Errf("%s: --in is one of %s, not %q", cmd, strings.Join(places, ", "), in)
		return 2
	}
	limit, err := strconv.Atoi(str("limit"))
	if err != nil || limit < 0 {
		c.Errf("%s: --limit %q is not a number, 0 or more", cmd, str("limit"))
		return 2
	}
	if yes("all-workspaces") && (str("workspace") != "" || str("doc") != "") {
		c.Errf("%s: --all-workspaces cannot be used with --workspace or --doc", cmd)
		return 2
	}
	re, err := pattern(words, yes("regex"))
	if err != nil {
		c.Errf("%s: --regex: %v", cmd, err)
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: !yes("all-workspaces")})
	if err != nil {
		return session.Fail(c, err)
	}
	names.StartRun(io.Discard) // a doc with an old name of a built-in is not what this command is about
	f := &finder{s: s, re: re, in: in, hits: []hit{}, seen: map[string]bool{}, note: func(format string, a ...any) { c.Errf("note: "+format, a...) }}
	if yes("all-workspaces") {
		if len(s.User.Workspaces) == 0 {
			c.Errf("%s: no workspaces are registered in %s", cmd, s.UserPath)
			return 2
		}
		for _, n := range s.RegisteredNames() {
			dir := settings.AbsFrom(c.HomeDir, c.WorkDir, s.User.Workspaces[n])
			if _, err := os.Stat(filepath.Join(dir, "work.smit.json")); err != nil {
				f.note("the workspace %q at %s holds no work.smit.json, so it was not searched", n, dir)
				continue
			}
			f.workspace(n, dir)
		}
	} else if doc, version, _ := strings.Cut(str("doc"), "/"); doc != "" {
		f.name, f.ws = s.WorkspaceName(), s.Workspace
		if err := f.doc(doc, version); err != nil {
			c.Errf("%s: --doc %q: %v", cmd, str("doc"), err)
			return 2
		}
	} else {
		f.workspace(s.WorkspaceName(), s.Workspace)
	}
	total, shown := len(f.hits), f.hits
	if limit > 0 && total > limit {
		shown = f.hits[:limit]
	}
	if yes("json") {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(struct {
			Total int   `json:"total"`
			Hits  []hit `json:"hits"`
		}{total, shown}); err != nil {
			c.Errf("%s: %v", cmd, err)
			return 2
		}
		c.Stdout.Write(b.Bytes())
		return 0
	}
	if total == 0 {
		c.Errf("%s: nothing in the %s has %q; --in looks in %s", cmd, in, words, others(in))
		return 1
	}
	f.print(c, shown, yes("all-workspaces"))
	return 0
}

// others names the places that were not searched.
func others(in string) string {
	rest := slices.DeleteFunc(slices.Clone(places), func(p string) bool { return p == in })
	return strings.Join(rest[:len(rest)-1], ", ") + " or " + rest[len(rest)-1]
}

// pattern matches the words in any case. A space between two of them is any space.
func pattern(words string, regex bool) (*regexp.Regexp, error) {
	if !regex {
		fs := strings.Fields(strings.NewReplacer("‘", "'", "’", "'", "“", `"`, "”", `"`).Replace(words))
		for i := range fs {
			fs[i] = regexp.QuoteMeta(fs[i])
		}
		words = strings.Join(fs, `\s+`)
	}
	return regexp.Compile("(?i)" + words)
}

type finder struct {
	s        *session.Session
	re       *regexp.Regexp
	in       string
	name, ws string // the workspace being searched
	d, v     string // the doc and the version
	hits     []hit
	seen     map[string]bool // the assets.smit.json files read: docs can share one
	note     func(format string, a ...any)
}

func (f *finder) workspace(name, dir string) {
	f.name, f.ws, f.d, f.v = name, dir, "", ""
	if f.in == "settings" {
		f.lines(filepath.Join(dir, "work.smit.json"))
	}
	for _, d := range settings.ListDocs(dir) {
		if err := f.doc(d, ""); err != nil {
			f.note("%s was not searched: %v", d, err)
		}
	}
}

// doc searches one version of a doc, the current one when none is named.
func (f *finder) doc(doc, version string) error {
	assets, _ := f.s.Home.FindItem("assets")
	res, err := settings.Resolve(f.ws, doc, version, f.s.BuiltIn, f.s.User, nil, assets, f.s.C.HomeDir)
	if err != nil {
		return err
	}
	if res.Version == "" {
		return fmt.Errorf("it has no current version; name one with --doc %s/<version>", doc)
	}
	f.d, f.v = doc, res.Version
	switch f.in {
	case "sections":
		f.sections(res)
	case "reviews":
		f.reviews(res)
	case "settings":
		f.lines(filepath.Join(res.DocDir, "doc.smit.json"))
		f.lines(filepath.Join(res.VersionDir, "manuscript.smit.json"))
		for _, a := range res.Aliases {
			f.lines(filepath.Join(a.Dir, assetmeta.File))
		}
	case "notes":
		for _, dir := range []string{res.DocDir, res.VersionDir} {
			ents, _ := os.ReadDir(dir)
			for _, e := range ents {
				if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".md") {
					f.markdown(filepath.Join(dir, e.Name()))
				}
			}
		}
	}
	return nil
}

func (f *finder) sections(res *settings.Resolved) {
	label := func(p string) string {
		if rel, err := filepath.Rel(res.VersionDir, p); err == nil {
			return filepath.ToSlash(rel)
		}
		return p
	}
	lines, problems, _ := assemble.AssembleLines(filepath.Join(res.VersionDir, assemble.Manuscript), label)
	for _, p := range problems {
		if p.Rule == rules.MissingInclude {
			f.note("%s/%s: %s: %s", f.d, f.v, p.File, p.Message)
		}
	}
	var b strings.Builder
	starts := make([]int, len(lines))
	for i, l := range lines {
		starts[i] = b.Len()
		b.WriteString(l.Text + "\n")
	}
	for _, p := range typstWords(b.String()) {
		if m := f.match(p.text); m != nil {
			l := lines[sort.SearchInts(starts, p.at[m[0]]+1)-1]
			f.add(l.File, l.N, p.heads, f.around(p.text, m))
		}
	}
}

// markdown searches a file of notes.
func (f *finder) markdown(path string) {
	text, err := assemble.ReadText(path)
	if err != nil {
		f.note("cannot read %s: %v", path, err)
		return
	}
	for _, p := range markdownWords(text) {
		if m := f.match(p.text); m != nil {
			f.add(path, 1+strings.Count(text[:p.at[m[0]]], "\n"), p.heads, f.around(p.text, m))
		}
	}
}

// lines searches a settings file, a line at a time. A file that is not there holds nothing.
func (f *finder) lines(path string) {
	if f.seen[path] {
		return
	}
	f.seen[path] = true
	text, err := assemble.ReadText(path)
	if err != nil {
		if !os.IsNotExist(err) {
			f.note("cannot read %s: %v", path, err)
		}
		return
	}
	for i, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if m := f.match(l); m != nil {
			f.add(path, i+1, nil, f.around(l, m))
		}
	}
}

// reviews searches the findings of every review run of the version, each finding one place.
func (f *finder) reviews(res *settings.Resolved) {
	for _, run := range journal.Runs(res.VersionDir) {
		for _, name := range run.Files {
			path := filepath.Join(run.Path, name)
			b, err := os.ReadFile(path)
			var found journal.Findings
			if err == nil {
				found, err = journal.DecodeFindings(b)
			}
			if err != nil {
				f.note("cannot read %s: %v", path, err)
				continue
			}
			heads := []string{run.Name, found.Reviewer}
			f.fields(path, heads, [][2]string{{"summary", found.Summary}})
			for _, x := range found.Findings {
				f.fields(path, heads, [][2]string{{"issue", x.Issue}, {"quote", x.Quote}, {"fix", x.Fix}, {"where", x.Where}})
			}
		}
	}
}

// fields adds the first of the texts that holds the words, with its name before it.
func (f *finder) fields(path string, heads []string, texts [][2]string) {
	for _, t := range texts {
		text := strings.Join(strings.Fields(t[1]), " ")
		if m := f.match(text); m != nil {
			f.add(path, 0, heads, t[0]+": "+f.around(text, m))
			return
		}
	}
}

// match is where the words are first in a text; an empty match is none.
func (f *finder) match(text string) []int {
	for _, m := range f.re.FindAllStringIndex(text, -1) {
		if m[1] > m[0] {
			return m
		}
	}
	return nil
}

func (f *finder) add(file string, line int, heads []string, text string) {
	if len(heads) > 1 && f.in == "sections" {
		heads = heads[1:] // the first is the title of the doc
	}
	f.hits = append(f.hits, hit{f.name, f.d, f.v, file, line, strings.Join(heads, " › "), text})
}

// side is how much of a passage is shown before and after the words, in bytes, and long the most that is
// shown of the words, which --regex can make a whole passage.
const side, long = 70, 200

// around is the words with some of the text on both sides, cut between words, and how often the
// passage holds them when it is more than once.
func (f *finder) around(text string, m []int) string {
	a, b, end := 0, len(text), min(m[1], m[0]+long)
	if m[0] > side {
		a = m[0] - side
		if n := strings.IndexByte(text[a:m[0]], ' '); n >= 0 {
			a += n + 1
		}
		for !utf8.RuneStart(text[a]) {
			a++
		}
	}
	if end+side < len(text) {
		b = end + side
		if n := strings.LastIndexByte(text[end:b], ' '); n >= 0 {
			b = end + n
		}
		for !utf8.RuneStart(text[b]) {
			b--
		}
	}
	out := text[a:b]
	if a > 0 {
		out = "…" + out
	}
	if b < len(text) {
		out += "…"
	}
	if n := len(f.re.FindAllStringIndex(text, -1)); n > 1 {
		out += fmt.Sprintf(" (%d times)", n)
	}
	return out
}

// print writes the hits under the version they are in, then how many there are.
func (f *finder) print(c cli.IO, shown []hit, named bool) {
	group := func(h hit) string {
		g := "work.smit.json"
		if h.Doc != "" {
			g = h.Doc + "/" + h.Version
		}
		if named {
			g = h.Workspace + ": " + g
		}
		return g
	}
	last := ""
	for i, h := range shown {
		if g := group(h); g != last {
			if i > 0 {
				c.Outf("")
			}
			c.Outf("%s", g)
			last = g
		}
		at := h.File
		if rel, err := filepath.Rel(c.WorkDir, h.File); err == nil && !strings.HasPrefix(rel, "..") {
			at = rel
		}
		if h.Line > 0 {
			at += ":" + strconv.Itoa(h.Line)
		}
		if h.Heading != "" {
			at += "  " + h.Heading
		}
		c.Outf("  %s", at)
		c.Outf("    %s", h.Text)
	}
	c.Outf("")
	total := len(f.hits)
	if len(shown) == total {
		c.Outf("%d found.", total)
		return
	}
	var order []string
	rest := map[string]int{}
	for _, h := range f.hits[len(shown):] {
		g := group(h)
		if rest[g] == 0 {
			order = append(order, g)
		}
		rest[g]++
	}
	for i, g := range order {
		order[i] = fmt.Sprintf("%s (%d)", g, rest[g])
	}
	if len(order) > 10 {
		order = append(order[:10], fmt.Sprintf("and %d more docs", len(order)-10))
	}
	c.Outf("%d of %d. The rest: %s. --limit 0 shows all.", len(shown), total, strings.Join(order, ", "))
}
