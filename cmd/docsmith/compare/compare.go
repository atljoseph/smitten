// Package compare is the compare command: the word check of two files.
package compare

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/text/unicode/norm"

	"docsmith/internal/cli"
	"docsmith/internal/extract"
	"docsmith/internal/session"
	"docsmith/internal/settings"
)

// Flags is the flag table.
var Flags = []cli.Flag{
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smith.json (not read; every command takes it)"},
}

// Starting values, to tune on the sample and the guide PDF in step 4a.
const (
	flagPercent    = 5.0   // loss over this is flagged
	flagWords      = 2     // more lost words than this are flagged, however small the percent
	maxLost        = 500   // lost words listed
	maxDiffWords   = 20000 // more differing words than this stops the diff
	mergeGap       = 16    // differences with this many shared words or fewer between them are one passage
	contextWords   = 8     // shared words kept on each side of a passage
	maxPassages    = 50    // passages listed
	minRepeatPgs   = 3     // a line must repeat on at least this many pages to be furniture
	headerLines    = 3     // a page-top line is a repeated header within its first this many lines
	maxHeaderRun   = 8     // a wrapped header spreads over at most this many lines
	minHeaderWords = 2     // a wrapped header has at least this many words
)

var types = []string{".pdf", ".docx", ".pptx", ".html", ".htm", ".md", ".txt"}

type fileInfo struct {
	File  string `json:"file"`
	Words int    `json:"words"`
}

// Diff is one passage that differs.
type Diff struct {
	Where string `json:"where"`
	A     string `json:"a"`
	B     string `json:"b"`
}

// Result is the one JSON object compare prints.
type Result struct {
	A           fileInfo `json:"a"`
	B           fileInfo `json:"b"`
	LostPercent float64  `json:"lostPercent"`
	Flag        bool     `json:"flag"`
	Diffs       []Diff   `json:"diffs"`
	Truncated   bool     `json:"truncated"`
	// Order-free loss: the words of A that B lacks, counted by occurrence.
	LostWords       int         `json:"lostWords"`
	Lost            []Lost      `json:"lost"`
	LostTruncated   bool        `json:"lostTruncated,omitempty"`
	Moved           int         `json:"moved"`
	Furniture       []Furniture `json:"furniture"`
	RepeatedHeaders []Header    `json:"repeatedHeaders"`
}

// Lost is a word A holds more often than B does.
type Lost struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
	Pages []int  `json:"pages,omitempty"`
}

// Furniture is a line left out of one side because it repeats on at least half of its pages.
type Furniture struct {
	Side  string `json:"side"`
	Line  string `json:"line"`
	Pages int    `json:"pages"`
}

// Header is a line left out of one side because it opens a page and repeats an earlier line.
type Header struct {
	Side  string `json:"side"`
	Line  string `json:"line"`
	Pages []int  `json:"pages"`
}

// Run compares two files.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("compare", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("compare: %v", err)
		return 2
	}
	if len(pos) != 2 {
		c.Errf("compare: give two files; use compare <file-a> <file-b>")
		return 2
	}
	pos = []string{settings.AbsFrom(c.HomeDir, c.WorkDir, pos[0]), settings.AbsFrom(c.HomeDir, c.WorkDir, pos[1])}
	needs := false
	for _, p := range pos {
		ext := strings.ToLower(filepath.Ext(p))
		ok := false
		for _, t := range types {
			ok = ok || t == ext
		}
		if !ok {
			c.Errf("compare: %q is not a type compare reads; it reads %s", filepath.Base(p), strings.Join(types, ", "))
			return 2
		}
		needs = needs || extract.NeedsPandoc(ext) && ext != ".md" && ext != ".txt"
		if _, err := os.Stat(p); err != nil {
			c.Errf("compare: cannot open %s: %v", p, err)
			return 2
		}
	}
	tl, err := extract.ToolsFor(c, needs)
	if err != nil {
		return session.Fail(c, err)
	}
	var texts [2]string
	for i, p := range pos {
		t, err := extract.ReadText(p, tl, extract.Defaults)
		if err != nil {
			var r *extract.Refusal
			if errors.As(err, &r) {
				c.Errf("compare: %s", r.Msg)
				return 1
			}
			c.Errf("compare: %v", err)
			return 2
		}
		texts[i] = t
	}
	res := Compare(filepath.Base(pos[0]), texts[0], filepath.Base(pos[1]), texts[1])
	b, _ := json.MarshalIndent(res, "", "  ")
	c.Outf("%s", b)
	return 0
}

// Compare cleans both texts the same way, drops the page furniture it lists, counts the words of
// A that B lacks as a bag (order does not matter) and lists the passages that differ in order.
func Compare(nameA, textA, nameB, textB string) Result {
	sa, sb := prepare(textA, "a", true), prepare(textB, "b", false)
	wa, wb := sa.words, sb.words
	r := Result{A: fileInfo{nameA, len(wa)}, B: fileInfo{nameB, len(wb)}, Diffs: []Diff{}, Lost: []Lost{},
		Furniture: append(sa.furniture, sb.furniture...), RepeatedHeaders: append(sa.headers, sb.headers...)}
	if r.Furniture == nil {
		r.Furniture = []Furniture{}
	}
	if r.RepeatedHeaders == nil {
		r.RepeatedHeaders = []Header{}
	}
	hunks, trunc := diffWords(wa, wb, maxDiffWords)
	// A positions the ordered diff deleted, by word: the best guess of where a loss sits.
	deleted := map[string][]int{}
	nDeleted := 0
	for _, h := range hunks {
		for i := h.as; i < h.ae; i++ {
			deleted[wa[i]] = append(deleted[wa[i]], i)
			nDeleted++
		}
	}
	lost := bagLoss(wa, wb)
	// A passage the two sides spell with the same letters and other spaces is not a loss
	// (behind-\nthe-scenes against behind-the-\nscenes).
	for _, h := range hunks {
		if h.as < h.ae && h.bs < h.be && strings.Join(wa[h.as:h.ae], "") == strings.Join(wb[h.bs:h.be], "") {
			for _, w := range wa[h.as:h.ae] {
				if lost[w] > 0 {
					lost[w]--
					if lost[w] == 0 {
						delete(lost, w)
					}
				}
			}
		}
	}
	words := make([]string, 0, len(lost))
	for w := range lost {
		words = append(words, w)
		r.LostWords += lost[w]
	}
	sort.Slice(words, func(i, j int) bool {
		if lost[words[i]] != lost[words[j]] {
			return lost[words[i]] > lost[words[j]]
		}
		return words[i] < words[j]
	})
	for _, w := range words {
		if len(r.Lost) >= maxLost {
			r.LostTruncated = true
			break
		}
		r.Lost = append(r.Lost, Lost{Word: w, Count: lost[w], Pages: lostPages(wa, sa.pages, w, lost[w], deleted[w])})
	}
	if len(wa) > 0 {
		r.LostPercent = math.Round(float64(r.LostWords)/float64(len(wa))*1000) / 10
	}
	r.Flag = r.LostPercent > flagPercent || r.LostWords > flagWords
	if trunc {
		r.Truncated, r.Flag = true, true
		return r
	}
	r.Moved = max(0, nDeleted-r.LostWords)
	// merge hunks closer than mergeGap shared words into passages
	var ps []hunk
	for _, h := range hunks {
		if n := len(ps); n > 0 && h.as-ps[n-1].ae <= mergeGap {
			ps[n-1].ae, ps[n-1].be = h.ae, h.be
			continue
		}
		ps = append(ps, h)
	}
	for i, p := range ps {
		if i >= maxPassages {
			r.Truncated = true
			break
		}
		as, ae := max(0, p.as-contextWords), min(len(wa), p.ae+contextWords)
		bs, be := max(0, p.bs-contextWords), min(len(wb), p.be+contextWords)
		a, b := strings.Join(wa[as:ae], " "), strings.Join(wb[bs:be], " ")
		first := wa[as:ae]
		if len(first) == 0 {
			first = wb[bs:be]
		}
		if len(first) > 3 {
			first = first[:3]
		}
		where := fmt.Sprintf("%q", strings.Join(first, " "))
		if as < len(sa.pages) && sa.pages[as] > 0 && ae > as {
			where = fmt.Sprintf("page %d, %s", sa.pages[as], where)
		}
		r.Diffs = append(r.Diffs, Diff{Where: where, A: a, B: b})
	}
	return r
}

// bagLoss counts, per word, how many more times A holds it than B. A word one side wrote joined
// and the other split in two (a hyphen broken at a line end) is not a loss: the pair cancels.
func bagLoss(wa, wb []string) map[string]int {
	count := map[string]int{}
	for _, w := range wa {
		count[w]++
	}
	extra := map[string]int{}
	for _, w := range wb {
		if count[w] > 0 {
			count[w]--
		} else {
			extra[w]++
		}
	}
	lost := map[string]int{}
	for w, n := range count {
		if n > 0 {
			lost[w] = n
		}
	}
	cancel := func(joined, split map[string]int) {
		for w := range joined {
			rs := []rune(w)
			for cut := 1; cut < len(rs) && joined[w] > 0; cut++ {
				x, y := string(rs[:cut]), string(rs[cut:])
				for joined[w] > 0 && split[x] > 0 && split[y] > 0 && (x != y || split[x] > 1) {
					joined[w]--
					split[x]--
					split[y]--
				}
			}
		}
	}
	cancel(lost, extra)
	cancel(extra, lost)
	for w, n := range lost {
		if n <= 0 {
			delete(lost, w)
		}
	}
	return lost
}

// lostPages gives the pages of the n occurrences of w that count as lost: those the ordered
// diff deleted first, then the others.
func lostPages(wa []string, pa []int, w string, n int, deleted []int) []int {
	pos := append([]int{}, deleted...)
	in := map[int]bool{}
	for _, p := range deleted {
		in[p] = true
	}
	for i, x := range wa {
		if x == w && !in[i] {
			pos = append(pos, i)
		}
	}
	seen := map[int]bool{}
	var pages []int
	for _, p := range pos[:min(n, len(pos))] {
		if pg := pa[p]; pg > 0 && !seen[pg] {
			seen[pg] = true
			pages = append(pages, pg)
		}
	}
	sort.Ints(pages)
	return pages
}

var (
	pageRe   = regexp.MustCompile(`^<!-- page (\d+) -->$`)
	digitsRe = regexp.MustCompile(`[0-9]+`)
	marker   = regexp.MustCompile(`^\s*(?:[•◦▪●·]\s*|[–*-]\s+|\d{1,2}[.)]\s+|\(\d{1,2}\)\s+|\(?[A-Za-z][.)]\s+)`)
	// a break at a line end joins with the next line; inside a word these split it in two.
	breaks = "-‐‑‒–—"
	soft   = "\u00ad"
	glyphs = "•◦▪●·‣⁃"
	quotes = strings.NewReplacer("‘", "'", "’", "'", "“", `"`, "”", `"`)
)

type line struct {
	text string
	page int
}

// side is one text after clean-up.
type side struct {
	words     []string
	pages     []int // page each word started on, 0 when the text has no page markers
	furniture []Furniture
	headers   []Header
}

// lineKey is what makes two lines the same furniture: digits become N and runs of space one.
func lineKey(s string) string {
	return strings.Join(strings.Fields(digitsRe.ReplaceAllString(s, "N")), " ")
}

// prepare applies the clean-up set out under compare output: it drops page furniture and, when
// headers is true, repeated headers (and lists them), then cuts the rest into words. Only A has
// its headers dropped: a header B repeats only adds words, so dropping it from B can only invent loss.
func prepare(text, name string, headers bool) side {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var lines []line
	page, pages := 0, 0
	for _, l := range strings.Split(text, "\n") {
		if m := pageRe.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			fmt.Sscan(m[1], &page)
			pages++
			continue
		}
		lines = append(lines, line{l, page})
	}
	var s side
	if pages > 0 {
		lines = dropFurniture(lines, pages, name, &s)
		if headers {
			lines = dropHeaders(lines, name, &s)
		}
	}
	glue := false
	for _, l := range lines {
		t := strings.TrimRight(marker.ReplaceAllString(l.text, ""), " \t")
		endsBreak := t != "" && strings.ContainsRune("-‐‑"+soft, lastRune(t))
		t = strings.Map(func(r rune) rune {
			switch {
			case strings.ContainsRune(soft, r):
				return -1
			case strings.ContainsRune(breaks, r):
				return ' '
			}
			return r
		}, t)
		t = quotes.Replace(norm.NFKC.String(t))
		var toks []string
		for _, w := range strings.Fields(t) {
			if strings.Trim(w, glyphs) != "" {
				toks = append(toks, w)
			}
		}
		if glue && len(toks) > 0 && len(s.words) > 0 {
			s.words[len(s.words)-1] += toks[0]
			toks = toks[1:]
		}
		for _, w := range toks {
			s.words = append(s.words, w)
			s.pages = append(s.pages, l.page)
		}
		if len(toks) > 0 || glue {
			glue = endsBreak
		} else if endsBreak {
			glue = true
		}
	}
	return s
}

// dropFurniture removes every line whose key is on at least half of the pages (and on at least
// minRepeatPgs), and lists each key once.
func dropFurniture(lines []line, pages int, name string, s *side) []line {
	on := map[string]map[int]bool{}
	var order []string
	for _, l := range lines {
		k := lineKey(l.text)
		if k == "" || l.page == 0 {
			continue
		}
		if on[k] == nil {
			on[k] = map[int]bool{}
			order = append(order, k)
		}
		on[k][l.page] = true
	}
	is := func(k string) bool { return k != "" && len(on[k]) >= minRepeatPgs && len(on[k])*2 >= pages }
	for _, k := range order {
		if is(k) {
			s.furniture = append(s.furniture, Furniture{name, k, len(on[k])})
		}
	}
	kept := lines[:0:0]
	for _, l := range lines {
		if !is(lineKey(l.text)) {
			kept = append(kept, l)
		}
	}
	return kept
}

// dropHeaders removes the header of a table that runs on and lists it. Two kinds go. A run of
// whole lines, anywhere on a page, that reads word for word like a run of lines of the page
// before and holds at least minHeaderWords words: a header that wraps over several lines on
// one page and over fewer on the other still matches, and an extractor may place it below
// other text. And a single line among the first headerLines lines that repeats a line of any
// earlier page.
func dropHeaders(lines []line, name string, s *side) []line {
	earlier := map[string]bool{}
	var seen map[string]bool // runs of words of the page before
	var kept []line
	hdr := map[string][]int{}
	var order []string
	note := func(k string, page int) {
		if hdr[k] == nil {
			order = append(order, k)
		}
		hdr[k] = append(hdr[k], page)
	}
	for i := 0; i < len(lines); {
		j := i
		for j < len(lines) && lines[j].page == lines[i].page {
			j++
		}
		page := lines[i:j]
		var idx []int // positions of the non-empty lines
		for p, l := range page {
			if lineKey(l.text) != "" {
				idx = append(idx, p)
			}
		}
		drop := map[int]bool{}
		if page[0].page > 0 {
			for st := 0; st < len(idx); {
				best, bestKey := 0, ""
				var words []string
				for e := st; e < min(len(idx), st+maxHeaderRun); e++ {
					words = append(words, strings.Fields(lineKey(page[idx[e]].text))...)
					k := strings.Join(words, " ")
					if seen[k] && len(words) >= minHeaderWords {
						best, bestKey = e-st+1, k
					}
				}
				if best == 0 {
					st++
					continue
				}
				for _, p := range idx[st : st+best] {
					drop[p] = true
				}
				note(bestKey, page[0].page)
				st += best
			}
		}
		n := 0
		for p, l := range page {
			k := lineKey(l.text)
			if k == "" {
				kept = append(kept, l)
				continue
			}
			n++
			if l.page > 0 && !drop[p] && n <= headerLines && earlier[k] {
				note(k, l.page)
				continue
			}
			if !drop[p] {
				kept = append(kept, l)
			}
		}
		for _, l := range page {
			earlier[lineKey(l.text)] = true
		}
		seen = map[string]bool{}
		for st := range idx {
			var words []string
			for e := st; e < len(idx) && e-st < maxHeaderRun; e++ {
				words = append(words, strings.Fields(lineKey(page[idx[e]].text))...)
				k := strings.Join(words, " ")
				seen[k] = true
			}
		}
		i = j
	}
	for _, k := range order {
		s.headers = append(s.headers, Header{name, k, hdr[k]})
	}
	return kept
}

func lastRune(s string) rune {
	r := []rune(s)
	return r[len(r)-1]
}
