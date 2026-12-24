package vet

import (
	"fmt"
	"sort"
	"strings"

	"docsmith/internal/pool"
	"docsmith/internal/review"
	"docsmith/internal/rules"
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

// writeHats writes a composite's role: one agent, one hat per leaf reviewer, headed by its name and
// its effective share. who is the composite's own personality, written before the hats when the file
// sets one.
func (v *vetter) writeHats(b *strings.Builder, hats []*pool.Node, who string) {
	b.WriteString("## Your role\n")
	if who != "" {
		fmt.Fprintf(b, "Who you are: %s\n", who)
	}
	b.WriteString("You are one reader wearing several hats. Read the manuscript once, then look at it through each hat below.\n")
	b.WriteString("A hat's share is how much of your attention it gets: a larger share means spend more attention there. A share does not change what is a must: a problem a hat's rules call a must is a must at any share.\n")
	b.WriteString("Each finding names its hat: add \"hat\": \"<the hat's name>\" to the finding, beside the five fields above.\n")
	for _, h := range hats {
		fmt.Fprintf(b, "\n### Hat: %s, %.0f%% of your attention\n%s", h.Reviewer, h.Effective*100, h.R.Fields())
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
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
	formats := v.res.Settings.FormatNames()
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
		item := ReviewerItem{Name: n, From: from, Reads: reads, Description: r.Description, Weight: r.Weight}
		var tree *pool.Node
		if r.Composite() {
			tree, _ = pool.Expand(n, v.lookup)
			item.Composite = tree != nil
			if tree != nil {
				item.Members = tree.Members
			}
		}
		if r.Export && !contains(formats, r.Format) && !(r.Format == "png" && contains(formats, "pdf")) {
			item.Skipped = fmt.Sprintf("this doc does not export %s", r.Format)
		} else {
			item.Prompt = v.prompt(r.Rubric, n, r, tree)
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

// prompt composes one reader's prompt from the parts, in order: the frame, the rubric,
// the context and the known issues. The manuscript itself is held
// once, in the report's context field; the prompt carries {{context}} where it belongs. A
// composite (tree is its expansion) has one prompt: the manuscript once, and each leaf reviewer's
// role as a hat in place of a role of its own.
func (v *vetter) prompt(rub pool.Rubric, name string, r *pool.Reviewer, tree *pool.Node) string {
	var b strings.Builder
	var hats []*pool.Node
	b.WriteString(review.Frame())
	b.WriteString("\n\n")
	if tree != nil {
		hats = tree.Leaves()
		v.writeHats(&b, hats, rub.Who)
	} else {
		b.WriteString(rub.Role())
	}
	b.WriteString("\n## Context\n")
	fmt.Fprintf(&b, "Title: %s\n", v.res.Layers.Manuscript.Title)
	b.WriteString("\n")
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
