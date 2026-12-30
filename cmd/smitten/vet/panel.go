package vet

import (
	"fmt"
	"sort"
	"strings"

	"smitten/internal/pool"
	"smitten/internal/review"
	"smitten/internal/rules"
)

// panelNames is the pool reviewers the manuscript names, deduplicated.
func (v *vetter) panelNames() []string {
	var out []string
	seen := map[string]bool{}
	add := func(n string) {
		if !seen[n] && v.revNames[v.rev(n)] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, n := range v.res.Layers.Manuscript.Reviewers {
		add(n)
	}
	return out
}

// lookup is the pool.Lookup of the reviewers vet loaded, by the name a file, a built-in or an old
// built-in name gives.
func (v *vetter) lookup(name string) (*pool.Reviewer, bool) {
	k := v.rev(name)
	return v.reviewers[k], v.revNames[k]
}

func hasHat(hats []*pool.Node, name string) bool {
	for _, h := range hats {
		if h.Reviewer == name {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// starred is a value for the text output: with a star when it is a default, and with the settings file that set it.
func starred(value, from string) string {
	switch from {
	case "command", "reviewer":
		return value
	case "default":
		return review.Starred(value, true)
	}
	return review.Starred(value, true) + " from " + from
}

// noReviewers is why the list of readers is empty, so that an empty list never reads as a clean review.
func (v *vetter) noReviewers(assembled bool) string {
	switch {
	case !assembled:
		return "the doc has an error to fix first, so there is no text to give a reviewer"
	case len(v.res.Layers.Manuscript.Reviewers) == 0:
		return "this version names none. A review then uses a default set (smitten skills show review), and --reviewer <name> gives the prompt of any one"
	}
	return "none of the reviewers this version names was found"
}

// panel lists the readers: the pool reviewers the manuscript names, sorted by name.
// --reviewer lists any one reviewer. A reader that reads a format the doc does
// not export is listed with a skipped reason and no prompt; png counts as exported when pdf is.
func (v *vetter) panel() []ReviewerItem {
	ms := v.res.Layers.Manuscript.Reviewers
	var names []string
	if v.only != "" {
		names = []string{v.only}
	} else {
		names = v.panelNames()
	}
	var out []ReviewerItem
	for _, n := range names {
		r := v.reviewers[v.rev(n)]
		if r == nil {
			continue
		}
		from := "iterate"
		if contains(ms, n) {
			from = "manuscript"
		}
		var reads any = "manuscript"
		if r.Export {
			reads = map[string]string{"export": r.Format}
		}
		item := ReviewerItem{Name: n, From: from, Reads: reads, Description: r.Description}
		item.Weight, item.WeightFrom = pool.WeightOf(v.res, v.rev(n), r)
		item.Disposition, item.DispositionFrom = pool.DispositionOf(v.res, v.rev(n), r, v.disp)
		var tree *pool.Node
		if r.Composite() {
			tree, _ = pool.Expand(n, v.lookup)
			item.Composite = tree != nil
			if tree != nil {
				item.Members = tree.Members
			}
		}
		if r.Export && !v.res.Settings.CanExport(r.Format) {
			item.Skipped = fmt.Sprintf("this doc does not export %s", r.Format)
		} else {
			item.Prompt = v.prompt(r.Rubric, n, r, tree, item.Disposition)
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

// prompt composes one reader's prompt from the parts, in order: the frame, the rubric,
// the context, headed by the disposition's words, and the known issues. The manuscript itself is held
// once, in the report's context field; the prompt carries {{context}} where it belongs. A
// composite (tree is its expansion) has one prompt: the manuscript once, and each leaf reviewer's
// role as a hat in place of a role of its own.
func (v *vetter) prompt(rub pool.Rubric, name string, r *pool.Reviewer, tree *pool.Node, disposition string) string {
	var b strings.Builder
	var hats []*pool.Node
	b.WriteString(review.Frame())
	b.WriteString("\n\n")
	if tree != nil {
		hats = tree.Leaves()
		b.WriteString(pool.HatsRole(hats, rub.Who))
	} else {
		b.WriteString(rub.Role())
	}
	b.WriteString("\n## Context\n")
	fmt.Fprintf(&b, "Title: %s\n", v.res.Layers.Manuscript.Title)
	b.WriteString("\n")
	b.WriteString(review.DispositionBlock(disposition))
	if r != nil && r.Export {
		fmt.Fprintf(&b, "{{export:%s}}\n", r.Format)
	} else {
		b.WriteString("{{context}}\n")
	}
	refs := []string(nil)
	if r != nil {
		refs = append(refs, r.References...)
	}
	for _, h := range hats {
		refs = append(refs, h.R.References...)
	}
	if r != nil {
		for _, ref := range refs {
			t, err := pool.ReferenceText(v.ws, ref)
			if err != nil {
				v.extra = append(v.extra, rules.Finding{Rule: rules.MissingReference, File: name,
					Message: fmt.Sprintf("the reader %q reviews without a reference: %v", name, err)})
				continue
			}
			if t != "" {
				fmt.Fprintf(&b, "\nReference text: %s\n%s\n", ref, t)
			}
		}
	}
	var known []match
	for _, m := range v.matches {
		if m.reviewer == "" || m.reviewer == name || hasHat(hats, m.reviewer) {
			known = append(known, m)
		}
	}
	if len(known) > 0 {
		b.WriteString("\n## Known issues\n")
		for _, m := range known {
			fmt.Fprintf(&b, "- %s: %s\n", m.ID, m.Fix)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}
