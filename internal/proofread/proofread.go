// Package proofread is the proofreader that iterate runs after each round: it compares an
// export with the old file, word for word. A proofreader is a role file (type "proofreader")
// with a kind that says which iterate run it is for. docsmith ships one built-in proofreader
// per kind (starters/roles); a workspace may add its own in rolesDir, and a doc in its roles/.
package proofread

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"docsmith/internal/jsonc"
	"docsmith/internal/pool"
	"docsmith/internal/rules"
	"docsmith/internal/settings"
	"docsmith/starters"
)

// Kinds are the kinds of iterate run, in the order the skill meets them.
var Kinds = []string{"intake", "update", "edit"}

// ValidKind reports whether kind is one of Kinds.
func ValidKind(kind string) bool {
	for _, k := range Kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// Proofreader is one proofreader role file, read.
type Proofreader struct {
	Name        string
	Description string
	Kind        string
	pool.Rubric
	// From is where it was chosen from: manuscript, doc, workspace or built-in (set by Select).
	From string
}

type proofreaderFile struct {
	Type        *string  `json:"type"`
	Description *string  `json:"description"`
	Kind        *string  `json:"kind"`
	Who         *string  `json:"who"`
	CaresAbout  *string  `json:"caresAbout"`
	OutOfScope  *string  `json:"outOfScope"`
	Check       []string `json:"check"`
	AlwaysMust  []string `json:"alwaysMust"`
}

// Parse reads one proofreader's bytes strictly and checks its required keys.
func Parse(b []byte, label, name string) (*Proofreader, []rules.Finding) {
	var f proofreaderFile
	if err := jsonc.Unmarshal(b, &f); err != nil {
		return nil, []rules.Finding{settings.DecodeFinding(err, label)}
	}
	var fs []rules.Finding
	bad := func(format string, a ...any) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf(format, a...)})
	}
	p := &Proofreader{Name: name}
	str := func(key string, v *string, dst *string) {
		if v == nil {
			bad("the required key %q is missing", key)
			return
		}
		*dst = *v
	}
	if f.Type == nil {
		bad("the required key %q is missing: a role file is a reviewer, a proofreader or an iterator", "type")
	} else if *f.Type != pool.TypeProofreader {
		bad("type must be %q, not %q: a reviewer or an iterator is read by its own schema", pool.TypeProofreader, *f.Type)
	}
	str("description", f.Description, &p.Description)
	str("kind", f.Kind, &p.Kind)
	str("who", f.Who, &p.Who)
	str("caresAbout", f.CaresAbout, &p.CaresAbout)
	str("outOfScope", f.OutOfScope, &p.OutOfScope)
	if f.Check == nil {
		bad("the required key %q is missing", "check")
	}
	if f.AlwaysMust == nil {
		bad("the required key %q is missing", "alwaysMust")
	}
	p.Check, p.AlwaysMust = f.Check, f.AlwaysMust
	if f.Kind != nil && !ValidKind(p.Kind) {
		bad("kind must be %s, not %q", strings.Join(Kinds, ", "), p.Kind)
	}
	return p, fs
}

// Prompt is the proofreader's prompt for a run, without its final newline: its role, then the
// context and the old file. It carries {{context}} and {{oldFile}} where the skill puts the
// passages.
func (p *Proofreader) Prompt() string {
	return strings.TrimRight(p.Role()+"\n## Context\n{{context}}\n\nThe old file:\n{{oldFile}}", "\n")
}

// builtInProofreaders lists the built-in role files whose type is proofreader, sorted.
func builtInProofreaders() []string {
	var out []string
	for _, n := range starters.Names(starters.Roles) {
		b, _ := starters.Get(starters.Roles, n)
		if m, _ := pool.ParseMeta(b, n); m.Type == pool.TypeProofreader {
			out = append(out, n)
		}
	}
	return out
}

// Load reads the proofreader called name: the doc's file, else the workspace's, else the
// built-in. The
// returned error is ErrNotFound-wrapped when there is none, and lists the findings when the file
// does not read.
func Load(ws, doc, name string) (*Proofreader, error) {
	it, err := pool.Read(ws, doc, starters.Roles, name)
	if err != nil {
		return nil, err
	}
	label := func(path string) string {
		if rel, err := filepath.Rel(ws, path); err == nil {
			return filepath.ToSlash(rel)
		}
		return path
	}
	p, fs := Parse(it.Data, it.Label(label), name)
	if rules.HasErrors(fs) {
		return nil, fmt.Errorf("the proofreader %q does not read:\n%s", name, strings.TrimRight(rules.Lines(fs), "\n"))
	}
	p.From = it.From
	return p, nil
}

// Select chooses the proofreader for one kind of run: the one the manuscript names for the
// kind (named is its proofreaders key), else a role file of the doc or the workspace called after the kind, else
// the built-in smith-role-proofreader-<kind>. Whatever is chosen must be of that kind; anything
// else is an error.
func Select(ws, doc, kind string, named map[string]string) (*Proofreader, error) {
	if !ValidKind(kind) {
		return nil, fmt.Errorf("%q is not a kind of run; use %s", kind, strings.Join(Kinds, ", "))
	}
	for k := range named {
		if !ValidKind(k) {
			return nil, fmt.Errorf("the manuscript's proofreaders names %q, which is not a kind of run; use %s", k, strings.Join(Kinds, ", "))
		}
	}
	name, from := "smith-role-proofreader-"+kind, ""
	if pool.HasOwn(ws, doc, starters.Roles, kind) {
		name = kind
	}
	if n := named[kind]; n != "" {
		name, from = n, pool.FromManuscript
	}
	p, err := Load(ws, doc, name)
	if errors.Is(err, pool.ErrNotFound) {
		return nil, fmt.Errorf("the proofreader %q is neither a file in the doc's %s/ or the workspace's %s/ nor a built-in proofreader (built in: %s)",
			name, settings.DocRoles, settings.LoadDirs(ws).Roles, strings.Join(builtInProofreaders(), ", "))
	}
	if err != nil {
		return nil, err
	}
	if from != "" {
		p.From = from
	}
	if p.Kind != kind {
		return nil, fmt.Errorf("the proofreader %q has kind %q, not %q: it cannot run for a %s", name, p.Kind, kind, kind)
	}
	return p, nil
}
