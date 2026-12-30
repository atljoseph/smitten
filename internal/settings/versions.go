package settings

import (
	"strconv"
	"strings"
)

// versionLess orders version folders by number: v1, v1.1, v2, v10. A name that is not v and numbers
// sorts after those that are, by text.
func versionLess(a, b string) bool {
	pa, oka := parts(a)
	pb, okb := parts(b)
	if oka != okb {
		return oka
	}
	if !oka {
		return a < b
	}
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	if len(pa) != len(pb) {
		return len(pa) < len(pb)
	}
	return a < b
}

// parts reads "v1.2" as [1 2]; ok is false for any other name.
func parts(v string) ([]int, bool) {
	rest := strings.TrimPrefix(v, "v")
	if rest == v || rest == "" {
		return nil, false
	}
	var out []int
	for _, p := range strings.Split(rest, ".") {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}
