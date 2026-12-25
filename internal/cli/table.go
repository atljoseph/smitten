package cli

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Table is what every list command prints: rows under column headings.
type Table struct {
	Head []string
	Rows [][]string
	// Cut says the last column is free text, which may be cut to fit the terminal. A name, a path or a
	// link is never cut: people paste those into the next command.
	Cut bool
}

// gap is the space between two columns, and leastText the narrowest a cut column gets: with less room
// than that it goes on a line of its own under its row.
const gap, leastText = "  ", 20

// Table prints t with its columns lined up. A column that is empty in every row is left out. Text is cut
// only when stdout is a terminal, so a pipe, a file or an agent reads all of it.
func (c IO) Table(t Table) {
	if len(t.Rows) == 0 {
		return
	}
	var cols []int
	for i := range t.Head {
		for _, r := range t.Rows {
			if r[i] != "" {
				cols = append(cols, i)
				break
			}
		}
	}
	rows := [][]string{}
	for _, r := range append([][]string{t.Head}, t.Rows...) {
		row := make([]string, len(cols))
		for i, col := range cols {
			row[i] = strings.Join(strings.Fields(r[col]), " ")
		}
		rows = append(rows, row)
	}
	last := len(cols) - 1
	cut := t.Cut && c.Width > 0 && last > 0 && cols[last] == len(t.Head)-1
	wide := make([]int, len(cols))
	before := 0 // where the last column starts
	for i := range cols {
		for _, r := range rows {
			wide[i] = max(wide[i], utf8.RuneCountInString(r[i]))
		}
		if i < last {
			before += wide[i] + len(gap)
		}
	}
	under := cut && c.Width-before < leastText
	for n, r := range rows {
		var b strings.Builder
		for i, s := range r {
			if i == last {
				switch {
				case under && n == 0:
					s = ""
				case under:
					s = "\n    " + shorten(s, c.Width-4)
				case cut:
					s = shorten(s, c.Width-before)
				}
				b.WriteString(s)
				continue
			}
			b.WriteString(s + strings.Repeat(" ", wide[i]-utf8.RuneCountInString(s)) + gap)
		}
		lines := strings.Split(b.String(), "\n")
		for _, l := range lines {
			if l = strings.TrimRight(l, " "); l != "" {
				c.Outf("%s", l)
			}
		}
	}
}

// shorten cuts s to n characters, the last of them an ellipsis.
func shorten(s string, n int) string {
	if utf8.RuneCountInString(s) <= n || n < 1 {
		return s
	}
	return strings.TrimRight(string([]rune(s)[:n-1]), " ") + "…"
}

// Several is a list of names in one cell: all of them, or in a terminal the first and how many more.
func (c IO) Several(names []string) string {
	if c.Width > 0 && len(names) > 1 {
		return names[0] + " and " + strconv.Itoa(len(names)-1) + " more"
	}
	return strings.Join(names, ", ")
}
