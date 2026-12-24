package pool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"docsmith/internal/rules"
)

// Member is one entry of a composite's members list: a reviewer (or another composite) and its
// share weight. It is not the model weight of a reviewer.
type Member struct {
	Reviewer string  `json:"reviewer"`
	Weight   float64 `json:"weight"`
}

// membersOf reads a members list. The weight is read raw so that a text or missing weight is a
// bad-option naming members, not a decode error. A problem is reported through bad.
func membersOf(raw json.RawMessage, bad func(format string, a ...any)) []Member {
	var list []struct {
		Reviewer *string         `json:"reviewer"`
		Weight   json.RawMessage `json:"weight"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&list); err != nil {
		bad("members must be a list of {\"reviewer\": name, \"weight\": number}: %v", err)
		return nil
	}
	if len(list) == 0 {
		bad("members must list at least one {\"reviewer\": name, \"weight\": number}")
		return nil
	}
	var out []Member
	for i, m := range list {
		if m.Reviewer == nil || *m.Reviewer == "" {
			bad("members[%d] needs a \"reviewer\" name", i)
			continue
		}
		var w float64
		if len(m.Weight) == 0 || json.Unmarshal(m.Weight, &w) != nil || w <= 0 {
			bad("members[%d] (%s) needs a \"weight\" that is a number above 0 (a member's share is its weight over the sum of the weights; there is no default)", i, *m.Reviewer)
			continue
		}
		out = append(out, Member{Reviewer: *m.Reviewer, Weight: w})
	}
	return out
}

// Node is one reviewer in the tree a composite expands to. Share is the node's weight over the
// sum of its siblings' weights; Effective is the product of the shares down the tree.
type Node struct {
	Reviewer  string  `json:"reviewer"`
	Weight    float64 `json:"weight"`
	Share     float64 `json:"share"`
	Effective float64 `json:"effective"`
	Members   []*Node `json:"members,omitempty"`

	// R is the reviewer the name resolved to.
	R *Reviewer `json:"-"`
}

// Lookup finds a reviewer by name: found is false for a name no file or built-in has, and a
// found reviewer is nil when its file does not read (the pool check reports that itself).
type Lookup func(name string) (r *Reviewer, found bool)

// Expand resolves the members of the composite root into a tree. Its findings are the ones the
// root owns, each reported once however many composites hold the root: an unknown member the root
// lists itself (unknown-reviewer), and a loop the root is part of, when the root's name sorts
// first in the loop (reviewer-cycle, "a -> b -> a"). A member that is unknown, in a loop or
// unreadable is left out of the tree but still counts in the sum its siblings' shares divide by.
// The findings carry no File; the caller sets it. A root that is not a composite gives nil.
func Expand(root string, get Lookup) (*Node, []rules.Finding) {
	r, ok := get(root)
	if !ok || r == nil || !r.Composite() {
		return nil, nil
	}
	n := &Node{Reviewer: root, Share: 1, Effective: 1, R: r}
	var fs []rules.Finding
	var walk func(n *Node, path []string)
	walk = func(n *Node, path []string) {
		sum := 0.0
		for _, m := range n.R.Members {
			sum += m.Weight
		}
		for _, m := range n.R.Members {
			mr, found := get(m.Reviewer)
			switch {
			case !found:
				if len(path) == 1 {
					fs = append(fs, rules.Finding{Rule: rules.UnknownReviewer,
						Message: fmt.Sprintf("the composite %q names the member %q, which is neither a reviewer file nor a built-in reviewer", root, m.Reviewer)})
				}
				continue
			case inPath(path, m.Reviewer) >= 0:
				loop := append(append([]string{}, path[inPath(path, m.Reviewer):]...), m.Reviewer)
				if inPath(path, m.Reviewer) == 0 && smallest(loop[:len(loop)-1]) == root {
					fs = append(fs, rules.Finding{Rule: rules.ReviewerCycle,
						Message: fmt.Sprintf("the composite %q contains itself: %s", root, strings.Join(loop, " -> "))})
				}
				continue
			case mr == nil:
				continue
			}
			share := m.Weight / sum
			c := &Node{Reviewer: m.Reviewer, Weight: m.Weight, Share: share, Effective: n.Effective * share, R: mr}
			n.Members = append(n.Members, c)
			if mr.Composite() {
				walk(c, append(append([]string{}, path...), m.Reviewer))
			}
		}
	}
	walk(n, []string{root})
	return n, fs
}

func inPath(path []string, name string) int {
	for i, p := range path {
		if p == name {
			return i
		}
	}
	return -1
}

func smallest(names []string) string {
	s := names[0]
	for _, n := range names[1:] {
		if n < s {
			s = n
		}
	}
	return s
}

// Leaves lists the non-composite reviewers of the tree in order, a reviewer reached by two paths
// once, with its effective shares added. The nodes returned are copies; the tree is not changed.
func (n *Node) Leaves() []*Node {
	var out []*Node
	at := map[string]int{}
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, m := range n.Members {
			if m.R != nil && m.R.Composite() {
				walk(m)
				continue
			}
			if i, ok := at[m.Reviewer]; ok {
				out[i].Effective += m.Effective
				continue
			}
			at[m.Reviewer] = len(out)
			c := *m
			out = append(out, &c)
		}
	}
	walk(n)
	return out
}
