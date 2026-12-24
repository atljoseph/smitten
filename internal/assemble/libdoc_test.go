package assemble

import (
	"regexp"
	"strings"
	"testing"
)

var letRe = regexp.MustCompile(`(?m)^#let ([A-Za-z][A-Za-z0-9-]*)`)

// Every function the author lib defines, strict or lenient, has a row in LibFuncs, and every
// row names one. The lib's own helpers, which start with docsmith-, are left out.
func TestLibDocsCoverTheLib(t *testing.T) {
	defined := map[string]bool{}
	for _, strict := range []bool{true, false} {
		for _, m := range letRe.FindAllStringSubmatch(Lib(nil, nil, nil, "", "", Captions{}, strict), -1) {
			if !strings.HasPrefix(m[1], "docsmith-") {
				defined[m[1]] = true
			}
		}
	}
	listed := map[string]bool{}
	for _, f := range LibFuncs {
		listed[f.Name] = true
		if !defined[f.Name] {
			t.Errorf("LibFuncs describes %q, which the lib does not define", f.Name)
		}
		if f.Signature == "" || f.Text == "" || f.Pdf == "" || f.Other == "" {
			t.Errorf("LibFuncs row %q has an empty field", f.Name)
		}
	}
	for n := range defined {
		if !listed[n] {
			t.Errorf("the lib defines %q, which LibFuncs does not describe", n)
		}
	}
}
