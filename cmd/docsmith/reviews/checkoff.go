package reviews

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"unicode"

	"docsmith/internal/journal"
)

// check is one finding of the check-off reviews show prints: what was asked, whether it is done and
// the round files that answered it.
type check struct {
	Reviewer string   `json:"reviewer"`
	Issue    string   `json:"issue"`
	State    string   `json:"state"`
	Rounds   []string `json:"rounds"`
}

// fixed is one entry of a round's fixes, with the round file it sits in.
type fixed struct {
	Reviewers []string `json:"reviewers"`
	Request   string   `json:"request"`
	file      string
}

// fixesOf collects the fixes of the version's rounds that answered this run, oldest first. A round
// that does not parse is passed over: iterations list reports it.
func fixesOf(versionDir, run string) []fixed {
	var out []fixed
	for _, r := range journal.Rounds(versionDir) {
		b, err := os.ReadFile(r.Path)
		if err != nil {
			continue
		}
		var round struct {
			Review string  `json:"review"`
			Fixes  []fixed `json:"fixes"`
		}
		if json.Unmarshal(b, &round) != nil || round.Review != run {
			continue
		}
		for _, f := range round.Fixes {
			f.file = r.File
			out = append(out, f)
		}
	}
	return out
}

// checkoff is one line per finding. The state is the finding's own result and decision, never a
// guess from the rounds; a round is named only when its request quotes the finding.
func checkoff(f journal.Findings, fixes []fixed) []check {
	var out []check
	for _, x := range f.Findings {
		k := check{Reviewer: f.Reviewer, Issue: x.Issue, State: stateOf(x), Rounds: []string{}}
		for _, fx := range fixes {
			if slices.Contains(fx.Reviewers, f.Reviewer) && quotes(fx.Request, x) && !slices.Contains(k.Rounds, fx.file) {
				k.Rounds = append(k.Rounds, fx.file)
			}
		}
		out = append(out, k)
	}
	return out
}

// stateOf is the state of one finding: its result when a round set one, else the person's decision,
// else open.
func stateOf(x journal.Finding) string {
	switch {
	case x.Result != "":
		return x.Result
	case x.Decision == "reject":
		return "rejected"
	case x.Decision == "later":
		return "later"
	}
	return "open"
}

// quotes says whether a round's request is words of the finding. A request is written with quote
// marks around it, and may be only part of what the reader said. A long one may also leave words
// out of the middle, so six words or more match when they come in the finding's own order.
func quotes(request string, x journal.Finding) bool {
	r := plain(request)
	if r == "" {
		return false
	}
	for _, t := range []string{x.Issue, x.Quote, x.Fix} {
		if strings.Contains(plain(t), r) {
			return true
		}
		if words := strings.Fields(r); len(words) >= 6 && inOrder(words, strings.Fields(t)) {
			return true
		}
	}
	return false
}

// inOrder says whether every word is in text, one after the other, with others allowed between. The
// punctuation around a word does not count.
func inOrder(words, text []string) bool {
	i := 0
	for _, w := range text {
		if i < len(words) && bare(w) == bare(words[i]) {
			i++
		}
	}
	return i == len(words)
}

// bare is a word with no punctuation around it.
func bare(w string) string { return strings.TrimFunc(w, unicode.IsPunct) }

// plain is text with one space between words and no quote marks around it.
func plain(s string) string {
	return strings.Trim(strings.Join(strings.Fields(s), " "), "\"\u201c\u201d ")
}
