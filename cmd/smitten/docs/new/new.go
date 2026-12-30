// Package new is the docs new command.
package new

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	extractcmd "smitten/cmd/smitten/extract"
	"smitten/internal/assemble"
	"smitten/internal/cli"
	"smitten/internal/extract"
	"smitten/internal/fsutil"
	"smitten/internal/jsonc"
	"smitten/internal/names"
	"smitten/internal/rules"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/site"
	"smitten/internal/typsttemplates"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "as", Type: "string", Default: "", Text: "the label of the new version (required)"},
	{Name: "from", Type: "string", Default: "", Text: "copy a version instead of starting a doc: <version> makes a new draft of the same doc; <doc>/<version> starts the new doc as a copy of another doc's version, dated today, with its title unless --title is given and with that doc's own roles/; with --from-workspace a <version> is a version of the doc of the same name there"},
	session.FromWorkspaceFlag,
	{Name: "template", Type: "string", Default: "", Text: "start a new doc from a Typst template: manuscript.typ is that template's file, as smitten syntax templates list names them (a new doc only; not with --from)"},
	{Name: "title", Type: "string", Default: "", Text: "the title of a new doc; the doc name if omitted (with --from <doc>/<version>, the title of the copy instead of the donor's)"},
	{Name: "source", Type: "string", Default: "", Text: "bring this file or website (a web address) in: keep it in sources/, write extracted/ and copy its images into assets/ (a new doc only)"},
}

// Run starts a doc, or copies a version into a draft.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("docs new", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if len(pos) != 1 {
		c.Errf("docs new: give one <doc>; use docs new <doc> --as <label> [--from <version>] [--title <text>]")
		return 2
	}
	doc, label, from, title := pos[0], str("as"), str("from"), str("title")
	// a version label has no slash, so a slash makes the donor <doc>/<version>
	donorDoc, donorVer, cross := strings.Cut(from, "/")
	fromWS, ok := session.FromWorkspace(c, "docs new", fs)
	if !ok {
		return 2
	}
	if fromWS != "" && !cross { // a version of the doc of the same name in that workspace
		donorDoc, donorVer, cross = doc, from, true
	}
	copying := from != "" && !cross // a new draft of this doc
	if label == "" {
		c.Errf("docs new: --as <label> is required")
		return 2
	}
	if set["from"] && from == "" {
		c.Errf("docs new: --from needs a version")
		return 2
	}
	if copying && set["title"] {
		c.Errf("docs new: --title goes with a new doc only; the copy keeps its title (edit the file to change it)")
		return 2
	}
	tmpl := str("template")
	if set["template"] && tmpl == "" {
		c.Errf("docs new: --template needs a template name (see smitten syntax templates list)")
		return 2
	}
	var tmplText string
	var tmplInfo typsttemplates.Info
	if set["template"] {
		if set["from"] {
			c.Errf("docs new: --template goes with a new doc only, not with --from; the copy keeps its manuscript.typ")
			return 2
		}
		if tmplText, ok = typsttemplates.Get(tmpl); !ok {
			c.Errf("docs new: unknown template %q; the templates are %s", tmpl, strings.Join(typsttemplates.Names(), ", "))
			return 2
		}
		tmplInfo = typsttemplates.InfoOf(tmpl)
	}
	source := str("source")
	if set["source"] && source == "" {
		c.Errf("docs new: --source needs a file or a web address")
		return 2
	}
	website := ""
	if site.IsURL(source) {
		website = source
	} else if source != "" {
		source = settings.AbsFrom(c.HomeDir, c.WorkDir, source)
	}
	if from != "" && set["source"] {
		c.Errf("docs new: --source goes with a new doc only; the copy keeps its sources/")
		return 2
	}
	if strings.ContainsAny(title, "\r\n") {
		c.Errf("docs new: --title must be one line")
		return 2
	}
	if !names.ValidLabel(label) {
		c.Errf("docs new: the label %q is letters, digits, dot, dash and underscore, starts with a letter or digit and does not end in a dot", label)
		return 2
	}
	if cross && (donorDoc == "" || donorVer == "") {
		c.Errf("docs new: --from %q is not <version> or <doc>/<version>", from)
		return 2
	}
	if !copying && !names.ValidName(doc) {
		c.Errf("docs new: the doc name %q must be lowercase letters, digits and hyphens, starting with a letter or digit", doc)
		return 2
	}
	if !copying && names.In(doc, names.ReservedDocs) {
		c.Errf("docs new: the name %q is reserved: a command reads it as a verb (vet rules, export formats, config list|show|set|man)", doc)
		return 2
	}
	for _, n := range reservedBy(doc, label, copying) {
		c.Errf("docs new: the name %q is reserved", n)
		return 1
	}
	s, err := session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), FromWorkspace: fromWS, NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	if fromWS != "" && s.Donor == s.Workspace && !strings.Contains(from, "/") {
		donorDoc, donorVer, cross, copying = "", "", false, true // the same folder: as if --from-workspace was not given
		if set["title"] {
			c.Errf("docs new: --title goes with a new doc only; the copy keeps its title (edit the file to change it)")
			return 2
		}
	}
	work, found := settings.Read(filepath.Join(s.Workspace, "work.smit.json"), settings.Workspace, "work.smit.json")
	if rules.HasErrors(found) {
		return session.Fail(c, fmt.Errorf("cannot read the workspace settings:\n%s", strings.TrimRight(rules.Lines(found), "\n")))
	}
	dirs := settings.LoadDirs(s.Workspace)
	if !copying && names.In(doc, dirs.All()) {
		c.Errf("docs new: the name %q is reserved: it is one of the workspace's folders", doc)
		return 1
	}
	docDir := settings.DocDir(s.Workspace, doc)
	where := ""
	if fromWS != "" {
		where = fmt.Sprintf(" (looked in the workspace %q given by --from-workspace)", fromWS)
	}
	if copying {
		return copyVersion(c, docDir, doc, from, label)
	}
	if cross {
		var newTitle *string
		if set["title"] {
			newTitle = &title
		}
		return copyFromDoc(c, s.Workspace, docDir, settings.DocDir(s.Donor, donorDoc), donorDoc, donorVer, doc, label, where, newTitle)
	}
	var tl extract.Tools
	if website != "" {
		if _, err := os.Lstat(docDir); err == nil { // before the site is read, which can take minutes
			c.Errf("docs new: %s already exists", docDir)
			return 1
		}
		if source, err = extractcmd.Website(c, "docs new", website, extractcmd.Pick{}, s.User, work); err != nil {
			c.Errf("docs new: %v", err)
			return 1
		}
	}
	if source != "" {
		ext, ok := extract.TypeOf(source)
		if !ok {
			c.Errf("docs new: %q is not a type smitten reads; it reads %s", filepath.Base(source), strings.Join(extract.Types, ", "))
			return 2
		}
		if st, err := os.Stat(source); err != nil || st.IsDir() {
			c.Errf("docs new: cannot open the source %s", source)
			return 2
		}
		if tl, err = extract.ToolsFor(c, extract.NeedsPandoc(ext)); err != nil {
			return session.Fail(c, err)
		}
	}
	return newDoc(c, s.Workspace, docDir, doc, label, title, source, website != "", tmplText, tmplInfo, dirs.All(), tl)
}

func newDoc(c cli.IO, ws, docDir, doc, label, title, source string, website bool, template string, info typsttemplates.Info, reserved []string, tl extract.Tools) int {
	if _, err := os.Lstat(docDir); err == nil {
		c.Errf("docs new: %s already exists", docDir)
		return 1
	}
	if title == "" {
		title = doc
	}
	tmp := filepath.Join(ws, fsutil.TmpName(""))
	if err := os.Mkdir(tmp, 0o755); err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	defer os.RemoveAll(tmp) // gone after the rename; removes what a failure left
	ver := filepath.Join(tmp, label)
	msKeys := map[string]any{
		"title":  title,
		"date":   today(c),
		"assets": []map[string]string{{"alias": "local", "path": "assets"}},
	}
	if template != "" {
		maps.Copy(msKeys, info.Settings())
	}
	ms, _ := marshal(msKeys)
	manuscript := "= " + title + "\n"
	if template != "" {
		manuscript = template
	}
	files := []struct {
		path string
		data string
	}{
		{filepath.Join(tmp, "doc.smit.json"), string(mustMarshal(map[string]string{"current": label}))},
		{filepath.Join(ver, "manuscript.smit.json"), string(ms)},
		{filepath.Join(ver, assemble.Manuscript), manuscript},
		{filepath.Join(ver, "assets", "assets.smit.json"), "{}\n"},
	}
	for _, d := range []string{filepath.Join(ver, "sections"), filepath.Join(ver, "assets")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			c.Errf("docs new: %v", err)
			return 2
		}
	}
	for _, f := range files {
		if err := os.WriteFile(f.path, []byte(f.data), 0o644); err != nil {
			c.Errf("docs new: %v", err)
			return 2
		}
	}
	if source != "" {
		if code := bringIn(c, source, website, tmp, ver, reserved, tl); code != 0 {
			return code
		}
	}
	if err := os.MkdirAll(filepath.Dir(docDir), 0o755); err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	if err := os.Rename(tmp, docDir); err != nil {
		c.Errf("docs new: cannot move the new doc into place: %v", err)
		return 2
	}
	writeAbout(c, docDir)
	c.Outf("%s", filepath.Join(docDir, label))
	if source != "" {
		c.Outf("%s", filepath.Join(docDir, label, "extracted"))
	}
	return 0
}

func copyVersion(c cli.IO, docDir, doc, from, label string) int {
	if st, err := os.Stat(filepath.Join(docDir, "doc.smit.json")); err != nil || st.IsDir() || strings.HasPrefix(doc, ".") {
		c.Errf("docs new: the doc %q does not exist in %s", doc, filepath.Dir(docDir))
		return 2
	}
	src := filepath.Join(docDir, from)
	if st, err := os.Stat(filepath.Join(src, "manuscript.smit.json")); err != nil || st.IsDir() || strings.HasPrefix(from, ".") || strings.ContainsAny(from, `/\`) {
		c.Errf("docs new: the version %q does not exist in the doc %q", from, doc)
		return 2
	}
	ents, err := os.ReadDir(docDir)
	if err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	for _, e := range ents {
		if strings.EqualFold(e.Name(), label) {
			c.Errf("docs new: %q clashes with %q in %s; a label is compared without regard to letter case", label, e.Name(), docDir)
			return 1
		}
	}
	tmp := filepath.Join(docDir, fsutil.TmpName(""))
	defer os.RemoveAll(tmp)
	if code := copyTree(c, src, tmp, nil); code != 0 {
		return code
	}
	dst := filepath.Join(docDir, label)
	if err := os.Rename(tmp, dst); err != nil {
		c.Errf("docs new: cannot move the copy into place: %v", err)
		return 2
	}
	c.Outf("%s", dst)
	return 0
}

// copyTree copies the version folder src to dst and stamps the copy with today's date, and with
// title when one is given: what --from copies, for a new draft and for a copy from another doc.
func copyTree(c cli.IO, src, dst string, title *string) int {
	skip := map[string]bool{"reviews": true, "iterations": true, "extracted": true}
	if err := fsutil.CopyTree(src, dst, skip); err != nil {
		c.Errf("docs new: cannot copy %s: %v", src, err)
		return 2
	}
	ms := filepath.Join(dst, "manuscript.smit.json")
	if err := stampKey(ms, "date", today(c)); err != nil {
		c.Errf("docs new: cannot set the date of the copy: %v", err)
		return 2
	}
	if title != nil {
		if err := stampKey(ms, "title", *title); err != nil {
			c.Errf("docs new: cannot set the title of the copy: %v", err)
			return 2
		}
	}
	return 0
}

// copyFromDoc starts the new doc as a copy of another doc's version: the version folder is copied
// into a temporary doc folder, which is renamed into place, so a failure leaves nothing behind.
func copyFromDoc(c cli.IO, ws, docDir, donorDir, donorDoc, donorVer, doc, label, where string, title *string) int {
	if st, err := os.Stat(filepath.Join(donorDir, "doc.smit.json")); err != nil || st.IsDir() || strings.HasPrefix(donorDoc, ".") {
		c.Errf("docs new: the doc %q does not exist in %s%s", donorDoc, filepath.Dir(donorDir), where)
		return 2
	}
	src := filepath.Join(donorDir, donorVer)
	if st, err := os.Stat(filepath.Join(src, "manuscript.smit.json")); err != nil || st.IsDir() || strings.HasPrefix(donorVer, ".") || strings.ContainsAny(donorVer, `/\`) {
		c.Errf("docs new: the version %q does not exist in the doc %q%s", donorVer, donorDoc, where)
		return 2
	}
	if _, err := os.Lstat(docDir); err == nil {
		c.Errf("docs new: %s already exists", docDir)
		return 1
	}
	tmp := filepath.Join(ws, fsutil.TmpName(""))
	if err := os.Mkdir(tmp, 0o755); err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	defer os.RemoveAll(tmp)
	if code := copyTree(c, src, filepath.Join(tmp, label), title); code != 0 {
		return code
	}
	// the donor doc's own roles come along: the copied version may name them
	roles := filepath.Join(donorDir, settings.DocRoles)
	if st, err := os.Stat(roles); err == nil && st.IsDir() {
		if err := fsutil.CopyTree(roles, filepath.Join(tmp, settings.DocRoles), nil); err != nil {
			c.Errf("docs new: cannot copy %s: %v", roles, err)
			return 2
		}
	}
	if err := os.WriteFile(filepath.Join(tmp, "doc.smit.json"), mustMarshal(map[string]string{"current": label}), 0o644); err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	if err := os.MkdirAll(filepath.Dir(docDir), 0o755); err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	if err := os.Rename(tmp, docDir); err != nil {
		c.Errf("docs new: cannot move the new doc into place: %v", err)
		return 2
	}
	writeAbout(c, docDir)
	c.Outf("%s", filepath.Join(docDir, label))
	return 0
}

// writeAbout writes a new doc's ABOUT.md: the three headings a person can read without a guide,
// each with a hint of what goes there, for the author to fill in. A doc that already holds an ABOUT.md keeps it —
// the file is the author's, and a new version is not a licence to overwrite it. A failure to
// write is reported and does not fail the command: the doc is already in place.
func writeAbout(c cli.IO, docDir string) {
	p := filepath.Join(docDir, "ABOUT.md")
	if _, err := os.Stat(p); err == nil {
		return
	}
	stub := "# About this document\n\n" +
		"## Who reads it\n\n<!-- A line or two: who it is for, and what they need from it. -->\n\n" +
		"## How they read it\n\n<!-- Printed, on a phone, on a screen in a meeting. -->\n\n" +
		"## Author's choices\n\n<!-- A line with its date for each choice that should stay, such as a word never to use. -->\n"
	if err := os.WriteFile(p, []byte(stub), 0o644); err != nil {
		c.Errf("docs new: cannot write ABOUT.md: %v", err)
	}
}

// today is the date a new version is stamped with: the local date, or SOURCE_DATE_EPOCH's.
func today(c cli.IO) string {
	d, ok := c.Today()
	if !ok {
		c.Errf("warning: SOURCE_DATE_EPOCH %q is not a whole number of seconds; the date uses the local date", c.Getenv("SOURCE_DATE_EPOCH"))
	}
	return d
}

// keyValue finds a top-level-looking "key": "string" pair, the string read with its escapes.
func keyValue(key string) *regexp.Regexp {
	return regexp.MustCompile(`"` + key + `"\s*:\s*"(?:\\.|[^"\\])*"`)
}

// stampKey sets the string key of a copied manuscript file to value, in place so comments and
// key order stay: the value is replaced when the key is there, else the key is added first.
func stampKey(path, key, value string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(jsonc.Clean(b), &top); err != nil {
		return err
	}
	enc, _ := marshal(value)
	line := `"` + key + `": ` + string(bytes.TrimSpace(enc))
	var out []byte
	if _, has := top[key]; has {
		loc := keyValue(key).FindIndex(b)
		if loc == nil {
			return fmt.Errorf("cannot find %q in %s", key, path)
		}
		out = append(append(append([]byte{}, b[:loc[0]]...), line...), b[loc[1]:]...)
	} else {
		i := bytes.IndexByte(b, '{') + 1
		comma := ","
		if len(top) == 0 {
			comma = ""
		}
		out = append(append(append([]byte{}, b[:i]...), "\n  "+line+comma...), b[i:]...)
	}
	return os.WriteFile(path, out, 0o644)
}

func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func mustMarshal(v any) []byte {
	b, _ := marshal(v)
	return b
}

// reservedBy lists the names given that the plan reserves: device names and the names a doc
// folder holds (as a label). The workspace's own folder names are checked once it is known.
func reservedBy(doc, label string, copying bool) []string {
	var out []string
	if names.WindowsDevice(label) || names.In(label, names.ReservedLabels) {
		out = append(out, label)
	}
	if !copying && names.WindowsDevice(doc) {
		out = append(out, doc)
	}
	return out
}

// bringIn keeps the original in <doc>/sources/ under a safe name, writes the version's
// extracted/ and copies the images into the version's assets/ under the same names. All of it
// happens inside the temporary doc folder, so a failure leaves nothing behind.
func bringIn(c cli.IO, source string, website bool, tmp, ver string, reserved []string, tl extract.Tools) int {
	ext, _ := extract.TypeOf(source)
	ex := filepath.Join(ver, "extracted")
	if err := os.Mkdir(ex, 0o755); err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	if _, err := extract.Build(source, ex, tl, extract.Defaults); err != nil {
		var r *extract.Refusal
		if errors.As(err, &r) {
			c.Errf("docs new: %s", r.Msg)
			return 1
		}
		c.Errf("docs new: %v", err)
		return 2
	}
	src := filepath.Join(tmp, "sources")
	if err := os.Mkdir(src, 0o755); err != nil {
		c.Errf("docs new: %v", err)
		return 2
	}
	if err := fsutil.CopyFile(source, filepath.Join(src, names.SourceName(filepath.Base(source), reserved)+ext)); err != nil {
		c.Errf("docs new: cannot keep the original: %v", err)
		return 2
	}
	if list := filepath.Join(filepath.Dir(source), site.ListFile); website {
		if err := fsutil.CopyFile(list, filepath.Join(src, site.ListFile)); err != nil {
			c.Errf("docs new: cannot keep the list of pages: %v", err)
			return 2
		}
	}
	ents, err := os.ReadDir(filepath.Join(ex, "images"))
	if err != nil && !os.IsNotExist(err) {
		c.Errf("docs new: cannot read the images folder: %v", err)
		return 2
	}
	meta := map[string]map[string]string{}
	for _, e := range ents {
		if err := fsutil.CopyFile(filepath.Join(ex, "images", e.Name()), filepath.Join(ver, "assets", e.Name())); err != nil {
			c.Errf("docs new: cannot copy an image: %v", err)
			return 2
		}
		meta[e.Name()] = map[string]string{"alt": ""}
	}
	// one entry per saved image, with an empty alt for the intake skill to fill, so vet does not
	// warn on every image
	if len(meta) > 0 {
		if err := os.WriteFile(filepath.Join(ver, "assets", "assets.smit.json"), mustMarshal(meta), 0o644); err != nil {
			c.Errf("docs new: %v", err)
			return 2
		}
	}
	return 0
}
