package review

import (
	_ "embed"
	"strings"
)

// The dispositions of a reviewer: the temper it reads in. Fair is a reader as its file makes it.
const (
	Easy  = "easy"
	Fair  = "fair"
	Hard  = "hard"
	Roast = "roast"
)

var (
	//go:embed dispositions/easy.md
	easy string
	//go:embed dispositions/hard.md
	hard string
	//go:embed dispositions/roast.md
	roast string
)

// Disposition is one row of the table: what the reader does, and the words the prompt gets for it.
type Disposition struct {
	Name, Means, words string
}

// Dispositions is the one table of dispositions, gentle to blunt. A change to the words needs the eval
// in eval-prompts/EVAL-REVIEWER-DISPOSITION.md: no Go test can say how a model reads them. Fair has none, so a prompt
// with no disposition is a fair one.
var Dispositions = []Disposition{
	{Easy, "Reports only what would stop the reader, send them wrong or hurt someone. No polish.", easy},
	{Fair, "Reads as its file says, with nothing added. What a reviewer gets when nothing is set.", ""},
	{Hard, "Expects something to be wrong, goes through it more than once, and says so when it is not sure. More comments, and more small ones.", hard},
	{Roast, "A friend back from the future, who loves the writer. A few big true things no one else would say, and no small ones.", roast},
}

// DispositionNames is every name in Dispositions.
func DispositionNames() []string {
	var out []string
	for _, d := range Dispositions {
		out = append(out, d.Name)
	}
	return out
}

// ValidDisposition reports whether name is a disposition.
func ValidDisposition(name string) bool {
	for _, d := range Dispositions {
		if d.Name == name {
			return true
		}
	}
	return false
}

// DispositionChoice is every name as prose, for a message: easy, fair, hard or roast.
func DispositionChoice() string {
	n := DispositionNames()
	return strings.Join(n[:len(n)-1], ", ") + " or " + n[len(n)-1]
}

// DispositionBlock is the block of the prompt for a disposition, with a blank line after it; "" for fair.
func DispositionBlock(name string) string {
	for _, d := range Dispositions {
		if d.Name == name && d.words != "" {
			return "## Disposition: " + name + "\n" + strings.TrimRight(d.words, "\n") + "\n\n"
		}
	}
	return ""
}
