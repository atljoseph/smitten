package vet

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"docsmith/internal/jsonc"
	"docsmith/internal/pool"
	"docsmith/internal/rules"
	"docsmith/internal/settings"
)

type fbScope struct {
	Theme    string `json:"theme"`
	Format   string `json:"format"`
	Reviewer string `json:"reviewer"`
}

type fbEntry struct {
	ID       *string  `json:"id"`
	What     *string  `json:"what"`
	Fix      *string  `json:"fix"`
	Evidence *string  `json:"evidence"`
	Seen     []string `json:"seen"`
	Helped   []string `json:"helped"`
	Scope    *fbScope `json:"scope"`
}

// match is a feedback entry that applies to this manuscript. reviewer is set when the entry
// is about one reviewer only, so only that reviewer's prompt carries it.
type match struct {
	FeedbackItem
	reviewer string
}

var fbKinds = map[string]bool{"skill": true, "theme": true, "reviewer": true, "docs": true}

// feedback reads the feedback folder and returns the entries that match this manuscript. With
// --no-feedback it reads nothing.
func (v *vetter) feedback() ([]FeedbackItem, []rules.Finding) {
	v.matches = nil
	if v.noFeedback {
		return nil, nil
	}
	var out []rules.Finding
	dir := settings.Join(v.ws, v.dirs.Feedback)
	panel := map[string]bool{}
	for _, n := range v.panelNames() {
		panel[n] = true
	}
	formats := map[string]bool{}
	for _, f := range v.res.Settings.FormatNames() {
		formats[f] = true
	}
	for _, name := range pool.ListNames(dir) {
		path := filepath.Join(dir, name+".json")
		label := v.label(path)
		kind, target := name, ""
		if i := strings.Index(name, "-"); i >= 0 {
			kind, target = name[:i], name[i+1:]
		}
		if !fbKinds[kind] {
			out = append(out, rules.Finding{Rule: rules.BadOption, File: label, Message: "the file name must start with skill-, theme-, reviewer- or docs-"})
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			out = append(out, rules.Finding{Rule: rules.BadJSON, File: label, Message: err.Error()})
			continue
		}
		var entries []fbEntry
		if err := jsonc.Unmarshal(b, &entries); err != nil {
			out = append(out, settings.DecodeFinding(err, label))
			continue
		}
		for i, e := range entries {
			for key, p := range map[string]*string{"id": e.ID, "what": e.What, "fix": e.Fix, "evidence": e.Evidence} {
				if p == nil {
					out = append(out, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf("entry %d: the required key %q is missing", i+1, key)})
				}
			}
			if e.Seen == nil {
				out = append(out, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf("entry %d: the required key %q is missing", i+1, "seen")})
			}
			if e.ID == nil || e.Fix == nil || e.Seen == nil {
				continue
			}
			if kind == "skill" || kind == "docs" {
				continue // never listed
			}
			m := match{FeedbackItem: FeedbackItem{Target: name, ID: *e.ID, Fix: *e.Fix}}
			switch kind {
			case "theme":
				if v.res.Settings.Theme != target {
					continue
				}
			case "reviewer":
				if !panel[target] {
					continue
				}
				m.reviewer = target
			}
			if s := e.Scope; s != nil {
				if s.Theme != "" && s.Theme != v.res.Settings.Theme {
					continue
				}
				if s.Format != "" && !formats[s.Format] {
					continue
				}
				if s.Reviewer != "" {
					if !panel[s.Reviewer] {
						continue
					}
					m.reviewer = s.Reviewer
				}
			}
			v.matches = append(v.matches, m)
		}
	}
	sort.SliceStable(v.matches, func(i, j int) bool {
		a, b := v.matches[i], v.matches[j]
		if a.Target != b.Target {
			return a.Target < b.Target
		}
		return a.ID < b.ID
	})
	var items []FeedbackItem
	for _, m := range v.matches {
		items = append(items, m.FeedbackItem)
	}
	return items, out
}
