package export

import (
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/pdf"
	"smitten/internal/tools"
)

// fold puts the pages of the PDF file in the stage folder side by side, in the pairs that pair makes of
// the booklet's pages: bookletSides for the sheets to print and fold, bookletPairs for the open book.
// dest and format are as layOut takes them.
func (j *job) fold(stage, file, dest, format string, pair func([]int) [][2]int) error {
	width, height, pages, err := bookPages(filepath.Join(stage, file))
	if err != nil {
		return err
	}
	covers, err := j.coverMarks(stage)
	if err != nil {
		return err
	}
	order := bookletPages(pages, covers)
	var sheets []sheet
	for _, side := range pair(order) {
		s := sheet{Width: 2 * width, Height: height, Pages: []placed{}}
		for i, page := range side {
			if page > 0 {
				s.Pages = append(s.Pages, placed{Page: page, box: box{X: float64(i) * width, Width: width, Height: height}})
			}
		}
		sheets = append(sheets, s)
	}
	if err := j.layOut(stage, file, dest, format, sheets); err != nil {
		return err
	}
	if white := whitePages(order); white != "" && !j.s.quiet {
		j.s.c.Errf("%s: %s", format, white)
	}
	return nil
}

// bookletArgs tells the lib that the pages are for a booklet, so the cover marks are left in it.
var bookletArgs = []string{"--input", assemble.BookletInput + "=true"}

// The marks an author can put on a page, as the lib writes them.
const (
	coverFront    = "cover front"
	innerFront    = "inner-cover front"
	oppositeFront = "inner-cover-opposite front"
	oppositeBack  = "inner-cover-opposite back"
	innerBack     = "inner-cover back"
	coverBack     = "cover back"
)

// coverMark is one mark and the page it is on, counted from 1.
type coverMark struct {
	Mark string `json:"mark"`
	Page int    `json:"page"`
}

// call is the mark as the author writes it.
func (m coverMark) call() string {
	name, side, _ := strings.Cut(m.Mark, " ")
	return fmt.Sprintf("#%s(%q)", name, side)
}

// coverMarks asks Typst which pages of the stage folder the author marked, as the page of each mark.
func (j *job) coverMarks(stage string) (map[string]int, error) {
	args := append([]string{"query", "--root", "."}, tools.FontArgs(j.fontDirs)...)
	args = append(append(args, bookletArgs...), "_main.typ", assemble.CoverMark, "--field", "value")
	out, stderr, err := tools.Run(j.typst, args, stage, j.s.c.Env, nil)
	if err != nil {
		return nil, fmt.Errorf("typst failed: %v\n%s", err, stderr)
	}
	var marks []coverMark
	if err := json.Unmarshal(out, &marks); err != nil {
		return nil, fmt.Errorf("cannot read the cover marks: %w", err)
	}
	return checkMarks(marks)
}

// checkMarks is the page of each mark. A book has one of each, a page is one thing, and the inside of a
// cover and the page opposite it need the cover.
func checkMarks(marks []coverMark) (map[string]int, error) {
	pages, on := map[string]int{}, map[int]coverMark{}
	for _, m := range marks {
		if first, twice := pages[m.Mark]; twice {
			return nil, fmt.Errorf("%s is on page %d and on page %d, and a book has one", m.call(), first, m.Page)
		}
		if other, taken := on[m.Page]; taken {
			return nil, fmt.Errorf("page %d has two marks, %s and %s", m.Page, other.call(), m.call())
		}
		pages[m.Mark], on[m.Page] = m.Page, m
	}
	for _, need := range [][2]string{{innerFront, coverFront}, {oppositeFront, coverFront}, {oppositeBack, coverBack}, {innerBack, coverBack}} {
		mark, outer := need[0], need[1]
		if pages[mark] > 0 && pages[outer] == 0 {
			return nil, fmt.Errorf("page %d has %s, and no page has %s", pages[mark], coverMark{Mark: mark}.call(), coverMark{Mark: outer}.call())
		}
	}
	return pages, nil
}

// whitePages says which pages of the booklet are blank, or "" when none is.
func whitePages(order []int) string {
	var at []string
	for i, p := range order {
		if p == 0 {
			at = append(at, strconv.Itoa(i+1))
		}
	}
	switch len(at) {
	case 0:
		return ""
	case 1:
		return "1 white page added: page " + at[0] + " of the booklet"
	}
	return fmt.Sprintf("%d white pages added: pages %s and %s of the booklet", len(at), strings.Join(at[:len(at)-1], ", "), at[len(at)-1])
}

// bookletPairs is the left and right page of the booklet each time it is opened, in reading order: first
// the back and the front cover, as the book lies face down, then 2 and 3, 4 and 5, to the inside of the back.
func bookletPairs(pages []int) [][2]int {
	if len(pages) == 0 {
		return nil
	}
	out := [][2]int{{pages[len(pages)-1], pages[0]}}
	for i := 1; i+1 < len(pages); i += 2 {
		out = append(out, [2]int{pages[i], pages[i+1]})
	}
	return out
}

// bookPages is the page size of the PDF, in points, and its page count. Every page must be the same
// size and taller than it is wide, or two of them side by side are not one sheet.
func bookPages(file string) (width, height float64, pages int, err error) {
	d, err := pdf.Open(file)
	if err != nil {
		return 0, 0, 0, err
	}
	defer d.Close()
	sizes := d.Sizes()
	if len(sizes) == 0 {
		return 0, 0, 0, fmt.Errorf("the PDF has no page")
	}
	first := sizes[0]
	for i, s := range sizes {
		if s[0] >= s[1] {
			return 0, 0, 0, fmt.Errorf("page %d is %s, and a booklet needs pages taller than wide: two of them share one side of a sheet", i+1, inches(s))
		}
		if math.Abs(s[0]-first[0]) > 0.5 || math.Abs(s[1]-first[1]) > 0.5 {
			return 0, 0, 0, fmt.Errorf("page %d is %s and page 1 is %s; a booklet needs every page the same size", i+1, inches(s), inches(first))
		}
	}
	return first[0], first[1], len(sizes), nil
}

func inches(size [2]float64) string {
	return fmt.Sprintf("%.4g by %.4g inches", size[0]/72, size[1]/72)
}

// bookletPages is the pages of the folded booklet in reading order, 0 for a white one, from the page of each
// cover mark. A folded sheet has 4 pages, so white ones make the count up to a multiple of 4: before the
// inside of a marked back cover and the page marked to face it, else at the end. The inside of a marked
// cover is the page marked for it, and white when there is none.
func bookletPages(n int, marks map[string]int) []int {
	var front, back []int
	if p := marks[coverFront]; p > 0 {
		front = []int{p, marks[innerFront]}
		if facing := marks[oppositeFront]; facing > 0 {
			front = append(front, facing)
		}
	}
	if p := marks[coverBack]; p > 0 {
		back = []int{marks[innerBack], p}
		if facing := marks[oppositeBack]; facing > 0 {
			back = append([]int{facing}, back...)
		}
	}
	out := slices.Clone(front)
	for p := 1; p <= n; p++ {
		if !slices.Contains(front, p) && !slices.Contains(back, p) {
			out = append(out, p)
		}
	}
	for (len(out)+len(back))%4 != 0 {
		out = append(out, 0)
	}
	return append(out, back...)
}

// bookletSides is the left and right page of each side of each sheet, front then back, the outside
// sheet first. The outside of the stack holds the last page and the first, and each side after it is
// one page further in from both ends.
func bookletSides(pages []int) [][2]int {
	var out [][2]int
	for i, k := 0, len(pages)-1; i < k; i, k = i+1, k-1 {
		if i%2 == 0 {
			out = append(out, [2]int{pages[k], pages[i]})
		} else {
			out = append(out, [2]int{pages[i], pages[k]})
		}
	}
	return out
}
