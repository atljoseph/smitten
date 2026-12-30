// Package pool reads and checks the roles — reviewers, proofreaders and iterators — of a
// workspace (one folder, rolesDir, for all of them) and of a doc (its own roles/): the files vet
// vets.
package pool

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"smitten/internal/jsonc"
	"smitten/internal/review"
	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/starters"
)

// Rubric is the five rubric fields of a reviewer, and of a standard's own review.
type Rubric struct {
	Who        string   `json:"who,omitempty"`
	CaresAbout string   `json:"caresAbout,omitempty"`
	Check      []string `json:"check,omitempty"`
	OutOfScope string   `json:"outOfScope,omitempty"`
	AlwaysMust []string `json:"alwaysMust,omitempty"`
}

// Role is the rubric as the "## Your role" block of a prompt: one line per field that is set, and
// a bulleted list for check and alwaysMust. It ends with a newline.
func (r Rubric) Role() string { return "## Your role\n" + r.Fields() }

// Fields is the lines of the role without its heading, so a composite can put them under a hat.
func (r Rubric) Fields() string {
	var b strings.Builder
	if r.Who != "" {
		fmt.Fprintf(&b, "Who you are: %s\n", r.Who)
	}
	if r.CaresAbout != "" {
		fmt.Fprintf(&b, "What you care about: %s\n", r.CaresAbout)
	}
	bullets(&b, "What to check", r.Check)
	if r.OutOfScope != "" {
		fmt.Fprintf(&b, "Out of scope: %s\n", r.OutOfScope)
	}
	bullets(&b, "Always a must", r.AlwaysMust)
	return b.String()
}

func bullets(b *strings.Builder, label string, items []string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "%s:\n", label)
	for _, i := range items {
		fmt.Fprintf(b, "- %s\n", i)
	}
}

// Empty is true when no field is set.
func (r Rubric) Empty() bool {
	return r.Who == "" && r.CaresAbout == "" && len(r.Check) == 0 && r.OutOfScope == "" && len(r.AlwaysMust) == 0
}

// The types of a role: what the role is. Every role file carries its type, because all
// three kinds share one folder.
const (
	TypeReviewer    = "reviewer"
	TypeProofreader = "proofreader"
	TypeIterator    = "iterator"
)

// Types lists the three role types, in the order the docs list them.
var Types = []string{TypeReviewer, TypeProofreader, TypeIterator}

// ValidType reports whether t is one of Types.
func ValidType(t string) bool {
	for _, x := range Types {
		if x == t {
			return true
		}
	}
	return false
}

// Meta is what a role file says about itself before its full schema is read: its type and
// description, both of which every role file carries, and the kind when it sets one.
type Meta struct {
	Type        string
	Description string
	Kind        string // a proofreader's kind of iterate run, when set
	Composite   bool   // a reviewer file with members
	Extends     string // the built-in a reviewer file starts from, when set
}

// ParseMeta reads a role file's type and description, and whether it is a composite, without
// checking the rest of its schema. vet uses it to tell the types apart; a file whose type or
// description is missing or wrong gets a finding here.
func ParseMeta(b []byte, name string) (Meta, []rules.Finding) {
	// A tolerant read: the rest of the file belongs to the type's own schema, which the
	// caller reads next, so every key is allowed here.
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(jsonc.Clean(b), &raw); err != nil {
		return Meta{}, []rules.Finding{settings.DecodeFinding(err, name)}
	}
	var fs []rules.Finding
	m := Meta{}
	get := func(key string, dst *string) bool {
		b, ok := raw[key]
		if !ok || string(b) == "null" {
			return false
		}
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			fs = append(fs, rules.Finding{Rule: rules.BadOption, File: name, Message: fmt.Sprintf("%s must be a string", key)})
			return true
		}
		*dst = s
		return true
	}
	if !get("type", &m.Type) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: name, Message: "the required key \"type\" is missing: a role file is a reviewer, a proofreader or an iterator"})
	} else if !ValidType(m.Type) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: name, Message: fmt.Sprintf("type must be \"reviewer\", \"proofreader\" or \"iterator\", not %q", m.Type)})
	}
	if !get("description", &m.Description) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: name, Message: "the required key \"description\" is missing"})
	}
	get("extends", &m.Extends)
	get("kind", &m.Kind) // optional here; the proofreader schema checks its value
	if b, ok := raw["members"]; ok && string(b) != "null" {
		m.Composite = true
	}
	return m, fs
}

// IteratorFieldDocs is the table of every field an iterator file takes, for the generated
// reference page. It sits beside iteratorFile.
var IteratorFieldDocs = []FieldDoc{
	{Name: "type", Type: `"iterator"`, Needed: true,
		Text:    "What the role is. An iterator file says \"iterator\".",
		Example: `"type": "iterator"`},
	{Name: "description", Type: "text", Needed: true,
		Text:    "One line that says what the iterator does. roles list shows it beside the name.",
		Example: `"description": "The editing persona for this document"`},
	{Name: "who", Type: "text", Needed: true,
		Text:    "The persona the LLM assumes when editing, in a sentence or more: the voice and the care the edits are made in. The proofreader is the checker for the iterator's round.",
		Example: `"who": "The document's own editor, keeping its voice"`},
}

// Iterator is one iterator role file, read: the persona the LLM assumes when editing.
type Iterator struct {
	Name        string
	Description string
	Who         string
}

type iteratorFile struct {
	Type        *string `json:"type"`
	Description *string `json:"description"`
	Who         *string `json:"who"`
}

// ParseIterator reads one iterator role file strictly and checks its required keys.
func ParseIterator(b []byte, label, name string) (*Iterator, []rules.Finding) {
	var f iteratorFile
	if err := jsonc.Unmarshal(b, &f); err != nil {
		return nil, []rules.Finding{settings.DecodeFinding(err, label)}
	}
	var fs []rules.Finding
	bad := func(format string, a ...any) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf(format, a...)})
	}
	it := &Iterator{Name: name}
	str := func(key string, p *string, dst *string) {
		if p == nil {
			bad("the required key %q is missing", key)
			return
		}
		*dst = *p
	}
	str("description", f.Description, &it.Description)
	str("who", f.Who, &it.Who)
	if f.Type != nil && *f.Type != TypeIterator {
		bad("type must be %q, not %q: a reviewer or a proofreader is read by its own schema", TypeIterator, *f.Type)
	}
	return it, fs
}

// Reviewer is one reviewer role file in roles/, read.
type Reviewer struct {
	Name        string
	Description string
	Export      bool   // reads an export, not the manuscript
	Format      string // the export format when Export is set
	Rubric
	References []string
	Weight     string   // WeightLight, WeightStandard or WeightHeavy
	Members    []Member // set for a composite: its members are its hats
	Extends    string   // the built-in this file starts from, already filled in
	// Disposition is the temper the file sets, one of review.Dispositions; "" when it sets none, so the
	// settings can. It is not filled in with fair here: a file that says fair wins over the settings.
	Disposition string
}

// Composite reports whether the reviewer is a composite: one agent wearing its members' hats.
func (r *Reviewer) Composite() bool { return len(r.Members) > 0 }

// IsGate reports whether name is a gate, the quick look after a change. A workspace's own file with a gate's
// name is a gate too. A gate takes no disposition from the settings, only from its file or the command.
func IsGate(name string) bool { return strings.HasPrefix(name, "smit-reviewer-gate-") }

// The weights of a reviewer: how large a model its reader needs. A reviewer file that sets no
// weight is WeightStandard.
const (
	WeightLight    = "light"
	WeightStandard = "standard"
	WeightHeavy    = "heavy"
)

type reviewerFile struct {
	Type        *string         `json:"type"`
	Description *string         `json:"description"`
	Extends     *string         `json:"extends"`
	Replace     []string        `json:"replace"`
	Reads       json.RawMessage `json:"reads"`
	Who         *string         `json:"who"`
	CaresAbout  *string         `json:"caresAbout"`
	OutOfScope  *string         `json:"outOfScope"`
	Check       []string        `json:"check"`
	AlwaysMust  []string        `json:"alwaysMust"`
	References  []string        `json:"references"`
	Weight      *string         `json:"weight"`
	Disposition *string         `json:"disposition"`
	Members     json.RawMessage `json:"members"`
}

// ListNames lists the .json files in dir without the extension, sorted. A file starting with
// a dot is skipped.
func ListNames(dir string) []string {
	ents, _ := os.ReadDir(dir)
	var out []string
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || strings.HasPrefix(n, ".") || !strings.HasSuffix(n, ".json") {
			continue
		}
		out = append(out, strings.TrimSuffix(n, ".json"))
	}
	sort.Strings(out)
	return out
}

// LoadReviewer reads one reviewer strictly and checks its required keys.
func LoadReviewer(path, label, name string) (*Reviewer, []rules.Finding) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, []rules.Finding{{Rule: rules.BadJSON, File: label, Message: err.Error()}}
	}
	return ParseReviewer(b, label, name)
}

// ParseReviewer reads one reviewer's bytes strictly and checks its required keys.
func ParseReviewer(b []byte, label, name string) (*Reviewer, []rules.Finding) {
	var f reviewerFile
	if err := jsonc.Unmarshal(b, &f); err != nil {
		fd := settings.DecodeFinding(err, label)
		if fd.Rule == rules.UnknownField && strings.Contains(err.Error(), `"baseline"`) {
			fd.Message = `json: unknown field "baseline": the proofreader that checks no words are lost is built into iterate now, so a reviewer file no longer sets baseline`
		}
		return nil, []rules.Finding{fd}
	}
	var fs []rules.Finding
	bad := func(format string, a ...any) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf(format, a...)})
	}
	r := &Reviewer{Name: name, References: f.References, Weight: WeightStandard}
	str := func(key string, p *string, dst *string) {
		if p == nil {
			bad("the required key %q is missing", key)
			return
		}
		*dst = *p
	}
	if f.Type == nil {
		bad("the required key %q is missing: a role file is a reviewer, a proofreader or an iterator", "type")
	} else if *f.Type != TypeReviewer {
		bad("type must be %q, not %q: a proofreader or an iterator is read by its own schema", TypeReviewer, *f.Type)
	}
	str("description", f.Description, &r.Description)
	if len(f.Members) > 0 && string(f.Members) != "null" {
		r.Members = membersOf(f.Members, bad)
		// A composite may carry its own who: the aggregate is also a personality, not only a tree of hats.
		if f.Who != nil {
			r.Who = *f.Who
		}
		for _, k := range []struct {
			key string
			set bool
		}{{"caresAbout", f.CaresAbout != nil}, {"check", f.Check != nil}, {"outOfScope", f.OutOfScope != nil}, {"alwaysMust", f.AlwaysMust != nil}} {
			if k.set {
				bad("a composite (members) takes no %q: each member's role is its hat", k.key)
			}
		}
	} else if f.Extends == nil {
		str("who", f.Who, &r.Who)
		str("caresAbout", f.CaresAbout, &r.CaresAbout)
		str("outOfScope", f.OutOfScope, &r.OutOfScope)
		if f.Check == nil {
			bad("the required key %q is missing", "check")
		}
		if f.AlwaysMust == nil {
			bad("the required key %q is missing", "alwaysMust")
		}
		r.Check, r.AlwaysMust = f.Check, f.AlwaysMust
	}
	if f.Extends == nil && f.Replace != nil {
		bad("replace needs extends: it names the lists of the built-in that the file's own take the place of")
	}
	if f.Extends != nil {
		if msg := r.extend(f); msg != "" {
			bad("%s", msg)
		}
	}
	if err := readsOf(f.Reads, r); err != nil {
		bad("reads %v", err)
	}
	if f.Weight != nil {
		switch *f.Weight {
		case WeightLight, WeightStandard, WeightHeavy:
			r.Weight = *f.Weight
		default:
			bad("weight must be %q, %q or %q, not %q", WeightLight, WeightStandard, WeightHeavy, *f.Weight)
		}
	}
	if d := f.Disposition; d != nil {
		if review.ValidDisposition(*d) {
			r.Disposition = *d
		} else {
			bad("disposition must be %s, not %q", review.DispositionChoice(), *d)
		}
	}
	return r, fs
}

func readsOf(raw json.RawMessage, r *Reviewer) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		switch s {
		case "manuscript":
			return nil
		case "export":
			r.Export, r.Format = true, "pdf"
			return nil
		}
		return fmt.Errorf("must be \"manuscript\", \"export\" or {\"export\": format}, not %q", s)
	}
	var o struct {
		Export string `json:"export"`
	}
	if err := jsonc.Unmarshal(raw, &o); err != nil || !slices.Contains(readable, o.Export) {
		return fmt.Errorf("must be \"manuscript\", \"export\" or {\"export\": %s}", ReadableChoice())
	}
	r.Export, r.Format = true, o.Export
	return nil
}

// readable are the exports a reviewer may read: those that extract can turn back into text or pages.
var readable = []string{"pdf", "png", "svg", "html", "docx", "pptx"}

// ReadableChoice is every name in readable as prose.
func ReadableChoice() string {
	last := len(readable) - 1
	return strings.Join(readable[:last], ", ") + " or " + readable[last]
}

// inside reports whether rel is a relative path that stays inside its base folder.
func inside(rel string) bool {
	if rel == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, "\\") || (len(rel) >= 2 && rel[1] == ':') {
		return false
	}
	c := filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel)))
	return c != ".." && !strings.HasPrefix(c, "../")
}

// CheckReferences checks each reference path of a reviewer: relative, inside the workspace, a
// .md or .txt file, and present (missing-reference).
func CheckReferences(ws string, r *Reviewer, label string) []rules.Finding {
	var fs []rules.Finding
	for _, ref := range r.References {
		switch {
		case !inside(ref):
			fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label,
				Message: fmt.Sprintf("reference %q must be a relative path that stays inside the workspace", ref)})
		case !strings.EqualFold(filepath.Ext(ref), ".md") && !strings.EqualFold(filepath.Ext(ref), ".txt"):
			fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label,
				Message: fmt.Sprintf("reference %q must be a .md or .txt file; run extract on other files first", ref)})
		default:
			if _, ok := settings.ExactPath(ws, ref); !ok {
				fs = append(fs, rules.Finding{Rule: rules.MissingReference, File: label,
					Message: fmt.Sprintf("reference %q is not a file in the workspace (letter case must match)", ref)})
			}
		}
	}
	return fs
}

// ReferenceText reads a reference file. It returns an error when the file is not in the
// workspace or cannot be read, so a caller can tell that from an empty file.
func ReferenceText(ws, ref string) (string, error) {
	if !inside(ref) {
		return "", fmt.Errorf("reference %q must be a relative path that stays inside the workspace", ref)
	}
	p, ok := settings.ExactPath(ws, ref)
	if !ok {
		return "", fmt.Errorf("reference %q is not a file in the workspace", ref)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", fmt.Errorf("reference %q cannot be read: %v", ref, err)
	}
	s := strings.TrimPrefix(string(b), "\xef\xbb\xbf")
	return strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n"), nil
}

// CheckUsed runs the file-only rules for what one manuscript uses, and nothing else: the
// reviewers the manuscript names, and their references. A name is a file in the doc or the
// workspace, or a built-in. It never looks at a reviewer file the manuscript does not use, so one bad note in
// the pool cannot stop an export. label turns a path into the name findings print.
func CheckUsed(ws, doc string, label func(string) string, reviewers []string) []rules.Finding {
	var out []rules.Finding
	dirs := settings.LoadDirs(ws)
	haveReviewer := func(n string) bool { return Has(ws, doc, starters.Roles, n) }
	var want []string
	for _, n := range reviewers {
		if !haveReviewer(n) {
			out = append(out, rules.Finding{Rule: rules.UnknownReviewer, File: "manuscript.smit.json",
				Message: fmt.Sprintf("the manuscript names the reviewer %q, which is neither a file in the doc's %s/ or the workspace's %s/ nor a built-in role", n, settings.DocRoles, dirs.Roles)})
			continue
		}
		want = append(want, n)
	}
	sort.Strings(want)
	get := ReviewerLookup(ws, doc)
	seen := map[string]bool{}
	for len(want) > 0 {
		n := want[0]
		want = want[1:]
		if seen[n] {
			continue
		}
		seen[n] = true
		it, err := Read(ws, doc, starters.Roles, n)
		if err != nil {
			continue
		}
		r, fs := ParseReviewer(it.Data, it.Label(label), n)
		out = append(out, fs...)
		if r == nil {
			continue
		}
		out = append(out, CheckReferences(ws, r, it.Label(label))...)
		if r.Composite() {
			_, cfs := Expand(n, get)
			for _, f := range cfs {
				f.File = it.Label(label)
				out = append(out, f)
			}
			for _, m := range r.Members {
				want = append(want, m.Reviewer)
			}
		}
	}
	return out
}
