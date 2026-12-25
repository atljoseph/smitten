// Package templatenew is themes headers new and themes footers new: they differ only in the kind.
package templatenew

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/names"
	"smitten/internal/ordjson"
	"smitten/internal/pagetext"
	"smitten/internal/session"
	"smitten/internal/settings"
)

// Flags is the flag table of the command of a kind.
func Flags(kind string) []cli.Flag {
	return []cli.Flag{
		{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
		{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
		{Name: "from", Type: "string", Default: pagetext.Default(kind), Text: "copy this template: one in the workspace's work.smit.json, else a built-in (" + strings.Join(pagetext.Names(kind), ", ") + "); or <doc> (its current version) or <doc>/<version>, that version's own page." + key(kind) + "; a name that is a template is read as a template"},
		session.FromWorkspaceFlag,
	}
}

// key is the page key of a kind: header for headers, footer for footers.
func key(kind string) string { return strings.TrimSuffix(kind, "s") }

// Run writes <kind>.<name> into the workspace's work.smit.json and prints what it wrote. A name
// the kind already holds is exit 1 and nothing changes.
func Run(kind string, args []string, c cli.IO) int {
	cmd := "themes " + kind + " new"
	fs := cli.NewFlagSet(cmd, Flags(kind))
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if len(pos) != 1 {
		c.Errf("%s: give one <name>; use %s <name> [--from <%s> | --from <doc>[/<version>]]", cmd, cmd, key(kind))
		return 2
	}
	name, from := pos[0], fs.Lookup("from").Value.String()
	fromWS, ok := session.FromWorkspace(c, cmd, fs)
	if !ok {
		return 2
	}
	if !names.ValidName(name) {
		c.Errf("%s: the name %q must be lowercase letters, digits and hyphens, starting with a letter or digit", cmd, name)
		return 2
	}
	s, err := session.Open(c, session.Options{Workspace: fs.Lookup("workspace").Value.String(), Config: fs.Lookup("config").Value.String(), FromWorkspace: fromWS, NeedWorkspace: true})
	if err != nil {
		return session.Fail(c, err)
	}
	path := filepath.Join(s.Workspace, "work.smit.json")
	b, err := os.ReadFile(path)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	text, err := source(s, kind, from)
	if err != nil {
		where := ""
		if fromWS != "" {
			where = fmt.Sprintf(" (looked in the workspace %q given by --from-workspace)", fromWS)
		}
		c.Errf("%s: --from %q: %v%s", cmd, from, err, where)
		return 2
	}
	out, err := with(b, kind, name, text)
	if err != nil {
		if _, dup := err.(exists); dup {
			c.Errf("%s: %v; nothing was changed", cmd, err)
			return 1
		}
		c.Errf("%s: cannot change %s: %v", cmd, path, err)
		return 2
	}
	if err := fsutil.WriteAtomic(path, out); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	c.Outf("%s.%s in %s", kind, name, path)
	return 0
}

// source is the text --from names: a template of the donor workspace, else of the built-ins, else
// the page.header or page.footer of a version of the donor's docs.
func source(s *session.Session, kind, from string) (settings.Text, error) {
	if !strings.Contains(from, "/") {
		wl, _ := settings.Read(filepath.Join(s.Donor, "work.smit.json"), settings.Workspace, "work.smit.json")
		if t, ok := settings.FindTemplate(wl, kind, from); ok {
			return t.Text, nil
		}
	}
	doc, version, _ := strings.Cut(from, "/")
	dir := settings.DocDir(s.Donor, doc)
	if st, err := os.Stat(filepath.Join(dir, "doc.smit.json")); err != nil || st.IsDir() || doc == "" || strings.HasPrefix(doc, ".") {
		return settings.Text{}, fmt.Errorf("neither a %s template in work.smit.json or the built-ins nor a doc", key(kind))
	}
	if version == "" {
		dl, _ := settings.Read(filepath.Join(dir, "doc.smit.json"), settings.Doc, "doc.smit.json")
		if version = dl.Current; version == "" {
			return settings.Text{}, fmt.Errorf("the doc %q has no current version; name one with --from %s/<version>", doc, doc)
		}
	}
	ml, fs := settings.Read(filepath.Join(dir, version, "manuscript.smit.json"), settings.Manuscript, "manuscript.smit.json")
	if ml == nil || len(fs) > 0 && ml.Title == "" {
		return settings.Text{}, fmt.Errorf("the version %q does not exist in the doc %q", version, doc)
	}
	var t *settings.Text
	if ml.Page != nil {
		t = ml.Page.Header
		if kind == pagetext.Footers {
			t = ml.Page.Footer
		}
	}
	if t == nil || t.Off {
		return settings.Text{}, fmt.Errorf("the page block of %s/%s sets no page.%s", doc, version, key(kind))
	}
	if t.Parts == nil && settings.IsTemplateName(t.Value) {
		wl, _ := settings.Read(filepath.Join(s.Donor, "work.smit.json"), settings.Workspace, "work.smit.json")
		tpl, ok := settings.FindTemplate(wl, kind, t.Value)
		if !ok {
			return settings.Text{}, fmt.Errorf("page.%s of %s/%s names %q, which is neither in %s of work.smit.json nor built in", key(kind), doc, version, t.Value, kind)
		}
		return tpl.Text, nil
	}
	return *t, nil
}

// exists is the error of a name the kind already holds.
type exists struct{ kind, name string }

func (e exists) Error() string { return e.kind + "." + e.name + " is already in work.smit.json" }

// with returns the work.smit.json bytes b with <kind>.<name> added, every other key kept with its
// value and place.
func with(b []byte, kind, name string, text settings.Text) ([]byte, error) {
	top, err := ordjson.Members(b)
	if err != nil {
		return nil, err
	}
	var own []ordjson.Member
	li := ordjson.Find(top, kind)
	if li >= 0 {
		if own, err = ordjson.Members(top[li].Val); err != nil {
			return nil, fmt.Errorf("%s: %w", kind, err)
		}
	}
	if ordjson.Find(own, name) >= 0 {
		return nil, exists{kind, name}
	}
	pv, err := json.Marshal(text)
	if err != nil {
		return nil, err
	}
	own = append(own, ordjson.Member{Key: name, Val: pv})
	lv, err := ordjson.Object(own, "  ")
	if err != nil {
		return nil, err
	}
	if li >= 0 {
		top[li].Val = lv
	} else {
		top = append(top, ordjson.Member{Key: kind, Val: lv})
	}
	out, err := ordjson.Object(top, "")
	return append(out, '\n'), err
}
