package assemble

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	headingLine  = regexp.MustCompile(`^=+\s`)
	blockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
)

// onlyHeadings reports a manuscript with nothing in it but headings, comments and blank lines. Any other line
// counts as content, code too: a doc can be all drawing.
func onlyHeadings(text string) bool {
	for _, l := range strings.Split(blockComment.ReplaceAllString(text, ""), "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "//") && !headingLine.MatchString(l) {
			return false
		}
	}
	return true
}

// broughtIn says where the text of an old file waits, when docs new --source brought one in.
func broughtIn(versionDir string) string {
	if files, _ := filepath.Glob(filepath.Join(versionDir, "extracted", "sections", "*.typ")); len(files) > 0 {
		return "; the text of the old file is in extracted/sections/: copy those files to sections/ and add an #include \"sections/<file>.typ\" line for each to manuscript.typ"
	}
	if st, err := os.Stat(filepath.Join(versionDir, "extracted")); err == nil && st.IsDir() {
		return "; the text of the old file is in extracted/, to write into sections/"
	}
	return ""
}
