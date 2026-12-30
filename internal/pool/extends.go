package pool

import (
	"cmp"
	"fmt"
	"strings"

	"smitten/internal/names"
	"smitten/starters"
)

// extend fills r from the built-in reviewer the file extends. The lists (check, alwaysMust,
// references) are the built-in's and then the file's own, or only the file's own when replace names the
// list; any other field the file sets replaces the
// built-in's, and one it leaves out is the built-in's. Only a built-in can be extended; a built-in may
// extend another, which is filled in first. It returns what is wrong, or "".
func (r *Reviewer) extend(f reviewerFile) string {
	name := *f.Extends
	if len(r.Members) > 0 {
		return "a reviewer takes extends or members, not both"
	}
	data, ok := starters.Get(starters.Roles, names.Current(names.KindRoles, name))
	if !ok {
		return fmt.Sprintf("extends names %q, which is not a built-in reviewer (roles list shows them)", name)
	}
	base, _ := ParseReviewer(data, name, name)
	if base == nil || base.Name == "" || !isReviewer(data) {
		return fmt.Sprintf("extends names %q, which is not a reviewer", name)
	}
	if base.Composite() {
		return fmt.Sprintf("extends names %q, which is a composite: name it in members instead", name)
	}
	own := map[string][]string{"check": f.Check, "alwaysMust": f.AlwaysMust, "references": f.References}
	replaced := map[string]bool{}
	for _, k := range f.Replace {
		if list, ok := own[k]; !ok {
			return fmt.Sprintf("replace names %q; it takes check, alwaysMust and references (any other field replaces the built-in's by itself)", k)
		} else if list == nil {
			return fmt.Sprintf("replace names %q, which the file does not set", k)
		}
		replaced[k] = true
	}
	list := func(key string, base []string) []string {
		if replaced[key] {
			return own[key]
		}
		return append(append([]string(nil), base...), own[key]...)
	}
	r.Extends = names.Current(names.KindRoles, name)
	r.Rubric = Rubric{
		Who:        or(f.Who, base.Who),
		CaresAbout: or(f.CaresAbout, base.CaresAbout),
		OutOfScope: or(f.OutOfScope, base.OutOfScope),
		Check:      list("check", base.Check),
		AlwaysMust: list("alwaysMust", base.AlwaysMust),
	}
	r.References = list("references", base.References)
	r.Weight, r.Disposition = base.Weight, base.Disposition // the file's own, when set, is read after this
	if len(f.Reads) == 0 || string(f.Reads) == "null" {
		r.Export, r.Format = base.Export, base.Format
	}
	return ""
}

func isReviewer(data []byte) bool {
	m, _ := ParseMeta(data, "")
	return m.Type == TypeReviewer
}

func or(p *string, base string) string {
	if p != nil {
		return *p
	}
	return base
}

// HatsRole is a composite's "## Your role" block: one agent, one hat per leaf reviewer, headed by its
// name and its effective share. who is the composite's own personality, written before the hats when
// the file sets one.
func HatsRole(hats []*Node, who string) string {
	var b strings.Builder
	b.WriteString("## Your role\n")
	if who != "" {
		fmt.Fprintf(&b, "Who you are: %s\n", who)
	}
	b.WriteString("You are one reader wearing several hats. Read the manuscript once, then look at it through each hat below.\n")
	b.WriteString("A hat's share is how much of your attention it gets: a larger share means spend more attention there. A share does not change what is a must: a problem a hat's rules call a must is a must at any share.\n")
	b.WriteString("Each finding names its hat: add \"hat\": \"<the hat's name>\" to the finding, beside the five fields above.\n")
	for _, h := range hats {
		fmt.Fprintf(&b, "\n### Hat: %s, %.0f%% of your attention\n%s", h.Reviewer, h.Effective*100, h.R.Fields())
	}
	return b.String()
}

// Filled is a reviewer as its reader gets it: what a file with extends or members comes to.
type Filled struct {
	// Weight is the one the file sets, or the built-in it extends, else standard.
	Weight string `json:"weight"`
	// WeightUnset is true when neither set one, so a setting can still change it.
	WeightUnset bool   `json:"-"`
	Reads       string `json:"reads"` // "manuscript" or the export format
	Role        string `json:"role"`  // the "## Your role" block of the prompt
	// Disposition is the one the file sets, or the built-in it extends; left out when neither does.
	Disposition string `json:"disposition,omitempty"`
}

// Fill is the filled-in version of the reviewer of that name; nil for a name that is not one, and for
// a file that has neither extends nor members, which already says all of it.
func Fill(name string, get Lookup) *Filled {
	r, ok := get(name)
	if !ok || r == nil || (r.Extends == "" && !r.Composite()) {
		return nil
	}
	f := &Filled{Weight: cmp.Or(r.Weight, WeightStandard), WeightUnset: r.Weight == "", Reads: "manuscript", Disposition: r.Disposition}
	if r.Export {
		f.Reads = r.Format
	}
	if r.Composite() {
		tree, _ := Expand(name, get)
		if tree == nil {
			return nil
		}
		f.Role = HatsRole(tree.Leaves(), r.Who)
	} else {
		f.Role = r.Role()
	}
	return f
}
