package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"docsmith/internal/cli"
	"docsmith/internal/fsutil"
	"docsmith/internal/names"
	"docsmith/internal/pool"
	"docsmith/internal/session"
	"docsmith/internal/settings"
	"docsmith/starters"
)

// NewUsage is the usage line of a new-<kind> command.
func NewUsage(cmd string) string {
	own := ""
	if cmd == "roles new" {
		own = " [--doc <doc>] [--type <type>]"
	}
	return cmd + " --name <name> --from <donor>" + own + " [--from-workspace <name or folder>] [--workspace <name or folder>] [--config <path>] [--json]"
}

// NewFlags is the flag table of a new-<kind> command: --name and --from are both required. what is
// the thing --from copies and builtIn says what built-ins there are.
func NewFlags(what, builtIn string) []cli.Flag {
	return []cli.Flag{
		{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
		{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json"},
		{Name: "name", Type: "string", Default: "", Text: "the name of the new " + what + ": lowercase letters, digits and hyphens; required"},
		{Name: "from", Type: "string", Default: "", Text: "copy this " + what + "; required: one a manuscript or doc of the workspace uses, one in the workspace, else " + builtIn + "; left off, nothing is written and the donors are listed (name, source type, source name)"},
		session.FromWorkspaceFlag,
		{Name: "json", Type: "bool", Default: "false", Text: "with no --from, print the stop as one JSON object {error, donors: [{name, type, source}]}, with roleType on each donor of roles, on stdout (exit 2) instead of the list on stderr"},
	}
}

// Donor is one thing --from can name: its name, the type of source that holds it (built-in, global,
// workspace, doc or manuscript) and that source's name (the workspace, the doc or doc/version, or
// built-in). RoleType is the role's type (reviewer, proofreader or iterator), set for roles only.
type Donor struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Source   string `json:"source"`
	RoleType string `json:"roleType,omitempty"`
}

// Donors lists the donors of a kind in the target workspace, once each, sorted by name. A name two
// tiers hold is listed with the nearest tier, the order list --doc uses: built-in, global,
// workspace, doc, manuscript. The doc and manuscript tiers are what each doc's current version
// uses, read by the code list --doc runs.
func Donors(s *session.Session, kind string) []Donor {
	rank := map[string]int{}
	for i, t := range tierNames {
		rank[t] = i
	}
	best := map[string]Donor{}
	add := func(name, tier, source string) {
		if cur, ok := best[name]; ok && rank[cur.Type] >= rank[tier] {
			return
		}
		best[name] = Donor{Name: name, Type: tier, Source: source}
	}
	builtDir, _ := s.Home.FindItem("themes")
	var inBuilt, inWS []string
	if kind == starters.Themes {
		for _, it := range themeItems(builtDir) {
			inBuilt = append(inBuilt, it.Name)
		}
		for _, it := range themeItems(settings.Join(s.Workspace, settings.LoadDirs(s.Workspace).Themes)) {
			inWS = append(inWS, it.Name)
		}
	} else {
		inBuilt = starters.Names(kind)
		inWS = pool.ListNames(settings.Join(s.Workspace, settings.LoadDirs(s.Workspace).Of(kind)))
	}
	for _, n := range inBuilt {
		add(n, "built-in", "built-in")
	}
	for _, n := range inWS {
		add(n, "workspace", s.WorkspaceName())
	}
	if kind == starters.Roles {
		for _, doc := range settings.ListDocs(s.Workspace) {
			for _, n := range pool.ListNames(settings.DocRolesDir(s.Workspace, doc)) {
				add(n, "doc", doc)
			}
		}
	}
	assets, _ := s.Home.FindItem("assets")
	for _, doc := range settings.ListDocs(s.Workspace) {
		res, err := settings.Resolve(s.Workspace, doc, "", s.BuiltIn, s.User, nil, assets, s.C.HomeDir)
		if err != nil || res.Version == "" {
			continue
		}
		items, err := docItems(s, kind, res)
		if err != nil {
			continue
		}
		for _, it := range items {
			if !donorHeld(s, kind, builtDir, it) {
				continue
			}
			switch it.Tier {
			case "global":
				add(it.Name, it.Tier, "user.smith.json")
			case "doc":
				add(it.Name, it.Tier, doc)
			case "manuscript":
				add(it.Name, it.Tier, doc+"/"+res.Version)
			}
		}
	}
	out := make([]Donor, 0, len(best))
	for _, d := range best {
		out = append(out, d)
	}
	if kind == starters.Roles {
		for i := range out {
			doc := ""
			if out[i].Type == "doc" || out[i].Type == "manuscript" {
				doc, _ = parseDoc(out[i].Source)
			}
			if it, err := pool.Read(s.Donor, doc, kind, out[i].Name); err == nil {
				if m, _ := pool.ParseMeta(it.Data, out[i].Name); m.Type != "" {
					out[i].RoleType = m.Type
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// donorHeld says whether the item a doc names can be copied: it is a file or folder somewhere.
func donorHeld(s *session.Session, kind, builtDir string, it DocItem) bool {
	if kind == starters.Themes {
		dir, _ := settings.ThemeDir(s.Workspace, builtDir, it.Name)
		st, err := os.Stat(dir)
		return err == nil && st.IsDir()
	}
	return it.From != "not found"
}

// NewParams is what a new-<kind> command was given. Type is the --type of roles new, empty for
// every other kind. Doc is its --doc: the doc whose own roles/ folder the new role goes in.
type NewParams struct {
	Name, From, FromWorkspace, Workspace, Config, Type, Doc string
	JSON                                                    bool
}

// ParseNew reads the arguments of a new-<kind> command and checks --name. It returns false with the
// message printed, and the exit code, when the command cannot go on. reserved is a name the kind
// refuses besides device names.
func ParseNew(c cli.IO, cmd string, flags []cli.Flag, reserved string, args []string) (NewParams, int, bool) {
	fs := cli.NewFlagSet(cmd, flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return NewParams{}, 2, false
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	p := NewParams{Name: str("name"), From: str("from"), Workspace: str("workspace"), Config: str("config"), JSON: str("json") == "true"}
	if f := fs.Lookup("type"); f != nil {
		p.Type = f.Value.String()
	}
	if f := fs.Lookup("doc"); f != nil {
		p.Doc = f.Value.String()
	}
	if len(pos) > 0 || p.Name == "" {
		how := ""
		if len(pos) > 0 {
			how = ", not as an argument"
		}
		c.Errf("%s: give the name with --name <name>%s\nusage: docsmith %s", cmd, how, NewUsage(cmd))
		return p, 2, false
	}
	var ok bool
	if p.FromWorkspace, ok = session.FromWorkspace(c, cmd, fs); !ok {
		return p, 2, false
	}
	if !names.ValidName(p.Name) {
		c.Errf("%s: the name %q must be lowercase letters, digits and hyphens, starting with a letter or digit", cmd, p.Name)
		return p, 2, false
	}
	if names.WindowsDevice(p.Name) || (reserved != "" && p.Name == reserved) {
		c.Errf("%s: the name %q is reserved", cmd, p.Name)
		return p, 1, false
	}
	return p, 0, true
}

// OpenNew opens the session of a new-<kind> command. With no --from it writes nothing: it prints the
// donors (on stderr, or one JSON object on stdout with --json) and returns exit 2.
func OpenNew(c cli.IO, cmd, kind string, p NewParams) (*session.Session, int, bool) {
	s, err := session.Open(c, session.Options{Workspace: p.Workspace, Config: p.Config, FromWorkspace: p.FromWorkspace, NeedWorkspace: true})
	if err != nil {
		return nil, session.Fail(c, err), false
	}
	if p.From != "" {
		return s, 0, true
	}
	donors := Donors(s, kind)
	if p.Type != "" {
		kept := []Donor{}
		for _, d := range donors {
			if d.RoleType == p.Type {
				kept = append(kept, d)
			}
		}
		donors = kept
	}
	msg := cmd + ": give --from <donor>; nothing was written"
	if len(donors) == 0 {
		msg += ". There is no donor to copy"
	}
	if p.JSON {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(struct {
			Error  string  `json:"error"`
			Donors []Donor `json:"donors"`
		}{msg, donors})
		c.Stdout.Write(b.Bytes())
		return nil, 2, false
	}
	c.Errf("%s. The donors are, one per line, the name, the source type and the source name:", msg)
	for _, d := range donors {
		c.Errf("  %s  %s  %s", d.Name, d.Type, d.Source)
	}
	return nil, 2, false
}

// RunNew is roles new (kind is the starters kind): it writes <kind>/<name>.json in the workspace, or in
// the doc --doc names,
// copied from --from, and prints the path. flags is the command's table. It refuses to overwrite.
// When p.Type is set (roles new only), --from must be a role of that type and the donor list is held
// to it.
func RunNew(cmd, kind string, flags []cli.Flag, args []string, c cli.IO) int {
	p, code, ok := ParseNew(c, cmd, flags, "", args)
	if !ok {
		return code
	}
	if kind == starters.Roles && p.Type != "" && !pool.ValidType(p.Type) {
		c.Errf("%s: --type must be \"reviewer\", \"proofreader\" or \"iterator\", not %q", cmd, p.Type)
		return 2
	}
	s, code, ok := OpenNew(c, cmd, kind, p)
	if !ok {
		return code
	}
	dir := settings.Join(s.Workspace, settings.LoadDirs(s.Workspace).Of(kind))
	if p.Doc != "" {
		if strings.Contains(p.Doc, "/") {
			c.Errf("%s: --doc takes a doc, not a version: all versions of a doc share its roles", cmd)
			return 2
		}
		if st, err := os.Stat(filepath.Join(settings.DocDir(s.Workspace, p.Doc), "doc.smith.json")); err != nil || st.IsDir() || !names.ValidName(p.Doc) {
			c.Errf("%s: --doc %q is not a doc in %s", cmd, p.Doc, settings.SrcDir(s.Workspace))
			return 2
		}
		dir = settings.DocRolesDir(s.Workspace, p.Doc)
	}
	target := filepath.Join(dir, p.Name+".json")
	if _, err := os.Lstat(target); err == nil {
		c.Errf("%s: %s already exists; nothing was changed", cmd, target)
		return 1
	}
	it, err := readDonor(s, kind, p)
	if errors.Is(err, pool.ErrNotFound) {
		c.Errf("%s: --from %q is neither a role of a doc, a file in %s nor a built-in%s", cmd, p.From, settings.Join(s.Donor, settings.LoadDirs(s.Donor).Of(kind)), InWorkspace(p.FromWorkspace))
		return 2
	}
	if err != nil {
		c.Errf("%s: cannot read --from %q: %v", cmd, p.From, err)
		return 2
	}
	if kind == starters.Roles && p.Type != "" {
		m, _ := pool.ParseMeta(it.Data, p.From)
		if m.Type != p.Type {
			if m.Type == "" {
				c.Errf("%s: --from %q has no readable type, not a %s role; nothing was written", cmd, p.From, p.Type)
			} else {
				c.Errf("%s: --from %q is a %q role, not a %s; nothing was written", cmd, p.From, m.Type, p.Type)
			}
			return 2
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	if err := fsutil.WriteVia(s.Workspace, target, it.Data); err != nil {
		c.Errf("%s: %v", cmd, err)
		return 2
	}
	c.Outf("%s", target)
	return 0
}

// readDonor reads what --from names, the closest first: the role of the doc --doc gives, the
// workspace's, a built-in, then a role only one doc holds. <doc>/<name> is that doc's own role.
func readDonor(s *session.Session, kind string, p NewParams) (pool.Item, error) {
	if doc, name, ok := strings.Cut(p.From, "/"); ok {
		if !names.ValidName(doc) || !pool.DocHas(s.Donor, doc, name) {
			return pool.Item{}, pool.ErrNotFound
		}
		return pool.Read(s.Donor, doc, kind, name)
	}
	doc := ""
	if s.Donor == s.Workspace {
		doc = p.Doc
	}
	it, err := pool.Read(s.Donor, doc, kind, p.From)
	if !errors.Is(err, pool.ErrNotFound) {
		return it, err
	}
	switch docs := pool.DocsWith(s.Donor, p.From); len(docs) {
	case 0:
		return it, err
	case 1:
		return pool.Read(s.Donor, docs[0], kind, p.From)
	default:
		return it, fmt.Errorf("more than one doc has it (%s); name one as <doc>/%s", strings.Join(docs, ", "), p.From)
	}
}

// InWorkspace is the words that name the --from-workspace a name was not found in.
func InWorkspace(fromWS string) string {
	if fromWS == "" {
		return ""
	}
	return fmt.Sprintf(" (looked in the workspace %q given by --from-workspace)", fromWS)
}
