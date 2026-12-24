package rules

import (
	"fmt"
	"regexp"
	"strconv"
)

// SectionFileOrder is the warning for section files whose number prefixes do not rise in include order.
var SectionFileOrder = register("section-file-order", Warning, "Section files with a number prefix (010-cover.typ) are included in an order their numbers do not follow")

var sectionNumber = regexp.MustCompile(`^(\d+)-`)

// CheckSectionFileOrder gives section-file-order for the section files a manuscript includes, given
// their names in include order: the number prefixes must strictly increase. A name without a prefix
// is ignored. Each file out of order is compared with the numbered file before it. file is the
// name findings use.
func CheckSectionFileOrder(names []string, file string) []Finding {
	var out []Finding
	prev, prevName := -1, ""
	for _, name := range names {
		m := sectionNumber.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		if prevName != "" && n <= prev {
			out = append(out, Finding{SectionFileOrder, file, fmt.Sprintf("section files are out of reading order: %s comes after %s", name, prevName)})
		}
		prev, prevName = n, name
	}
	return out
}
