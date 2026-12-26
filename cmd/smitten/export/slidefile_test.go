package export

import (
	"path/filepath"
	"strings"
	"testing"
)

// A table and the text under it are not in one placeholder of the slide: a program that shows one thing
// for each would leave the table out. A table alone on its slide keeps the placeholder.
func TestSlideTableSharesNoPlaceholder(t *testing.T) {
	table := "#table(columns: 2, [*To*], [*Makes*], [print], [PDF])\n\n"
	parts := zipText(t, filepath.Join(exportText(t, "pptx", "= Chili Recipe Book\n\n= Shared\n\n"+table+"under it\n\n= Alone\n\n"+table), "chili-book-v1.pptx"))
	tables := 0
	for name, slide := range parts {
		if !slideName.MatchString(name) || !strings.Contains(slide, "<a:tbl>") {
			continue
		}
		tables++
		seen := map[string]bool{}
		for _, ph := range slidePlace.FindAllString(slide, -1) {
			if seen[ph] {
				t.Errorf("%s: two things are in %s", name, ph)
			}
			seen[ph] = true
		}
		frame := slideFrame.FindString(slide)
		wantAll(t, name, frame, "print", "PDF", "<a:ext cx=")
		if shared := strings.Contains(slide, "under it"); shared == slidePlace.MatchString(frame) {
			t.Errorf("%s: text under the table: %v, but the table is in a placeholder: %v", name, shared, !shared)
		}
	}
	if tables != 2 || parts["[Content_Types].xml"] == "" || parts["ppt/presentation.xml"] == "" {
		t.Errorf("%d tables and %d parts", tables, len(parts))
	}
}
