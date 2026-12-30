package export

import (
	"path/filepath"
	"regexp"
	"strconv"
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

// The slides theme looks the same in PowerPoint as in the PDF: a font every computer has, since one that is
// missing is swapped for a wider one and the text runs off the slide, and a title box of one line right over
// the text, since not every program puts the title at the foot of a taller box.
func TestSlidesPowerPointLooksLikeThePDF(t *testing.T) {
	parts := zipText(t, "../../../internal/themes/smit-slides/reference.pptx")
	fonts := regexp.MustCompile(`<a:latin typeface="([^"]*)"`).FindAllStringSubmatch(parts["ppt/theme/theme1.xml"], -1)
	if len(fonts) == 0 {
		t.Error("the theme names no font")
	}
	for _, f := range fonts {
		if f[1] != "Times New Roman" {
			t.Errorf("the font is %q", f[1])
		}
	}
	const point = 12700
	box := func(kind string) (top, height int) {
		m := regexp.MustCompile(`(?s)<p:ph type="` + kind + `".*?<a:off x="\d+" y="(\d+)"/><a:ext cx="\d+" cy="(\d+)"/>`).FindStringSubmatch(parts["ppt/slideMasters/slideMaster1.xml"])
		if m == nil {
			t.Fatalf("the master has no %s box", kind)
		}
		top, _ = strconv.Atoi(m[1])
		height, _ = strconv.Atoi(m[2])
		return top, height
	}
	titleTop, titleHeight := box("title")
	textTop, _ := box("body")
	if titleHeight > 48*point {
		t.Errorf("the title box is %d points high, more than one line of 40", titleHeight/point)
	}
	if gap := textTop - titleTop - titleHeight; gap < 0 || gap > 12*point {
		t.Errorf("the text starts %d points under the title box", gap/point)
	}
}
