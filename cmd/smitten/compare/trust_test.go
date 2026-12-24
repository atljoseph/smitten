package compare

import (
	"fmt"
	"strings"
	"testing"
)

// pagesOf builds text with <!-- page N --> markers; each page is its lines.
func pagesOf(pages ...[]string) string {
	var sb strings.Builder
	for i, p := range pages {
		fmt.Fprintf(&sb, "<!-- page %d -->\n%s\n", i+1, strings.Join(p, "\n"))
	}
	return sb.String()
}

func lostWords(r Result) []string {
	var out []string
	for _, l := range r.Lost {
		for i := 0; i < l.Count; i++ {
			out = append(out, l.Word)
		}
	}
	return out
}

func TestFurnitureAcrossFourPagesIsListedNotLost(t *testing.T) {
	a := pagesOf(
		[]string{"Top of the guide", "alpha one", "Page 1 of 4"},
		[]string{"Top of the guide", "beta two", "Page 2 of 4"},
		[]string{"Top of the guide", "gamma three", "Page 3 of 4"},
		[]string{"Top of the guide", "delta four", "Page 4 of 4"},
	)
	r := Compare("a.pdf", a, "b.md", "alpha one beta two gamma three delta four")
	if r.LostWords != 0 || len(r.Lost) != 0 || r.Flag {
		t.Fatalf("furniture counted as loss: %+v", r)
	}
	got := map[string]int{}
	for _, f := range r.Furniture {
		if f.Side != "a" {
			t.Errorf("side %+v", f)
		}
		got[f.Line] = f.Pages
	}
	if got["Top of the guide"] != 4 || got["Page N of N"] != 4 || len(got) != 2 {
		t.Errorf("furniture %+v", r.Furniture)
	}
}

func TestRepeatedHeaderAtPageTopIsListedNotLost(t *testing.T) {
	a := pagesOf(
		[]string{"Name | Size | Use", "fork | big | eat"},
		[]string{"spoon | small | stir"},
		[]string{"Name | Size | Use", "knife | sharp | cut"},
	)
	r := Compare("a.pdf", a, "b.md", "Name | Size | Use\nfork | big | eat\nspoon | small | stir\nknife | sharp | cut")
	if r.LostWords != 0 || len(r.Lost) != 0 {
		t.Fatalf("repeated header counted as loss: %+v", r.Lost)
	}
	if len(r.RepeatedHeaders) != 1 || r.RepeatedHeaders[0].Line != "Name | Size | Use" || r.RepeatedHeaders[0].Side != "a" ||
		len(r.RepeatedHeaders[0].Pages) != 1 || r.RepeatedHeaders[0].Pages[0] != 3 {
		t.Errorf("repeatedHeaders %+v", r.RepeatedHeaders)
	}
}

func TestSameWordsInAnotherOrderLoseNothing(t *testing.T) {
	r := Compare("a.txt", "one two three four five six\nseven eight", "b.txt", "seven eight\nfive six three four one two")
	if r.LostWords != 0 || len(r.Lost) != 0 || r.Flag || r.LostPercent != 0 {
		t.Fatalf("%+v", r)
	}
	if r.Moved == 0 || len(r.Diffs) == 0 {
		t.Errorf("a reorder is counted as moved, not as nothing: moved %d", r.Moved)
	}
}

func TestHyphenatedWordsMatchTheirSplitForm(t *testing.T) {
	for _, c := range [][2]string{
		{"a human-level task", "a human level task"},
		{"a human level task", "a human-level task"},
		{"please sign-\nup today", "please sign up today"},
		{"please sign-\nup today", "please sign-up today"},
		{"please sign-up today", "please sign-\nup today"},
		{"a pro­tection plan", "a protection plan"},
	} {
		if r := Compare("a", c[0], "b", c[1]); r.LostWords != 0 || len(r.Lost) != 0 {
			t.Errorf("%q vs %q: %+v", c[0], c[1], r.Lost)
		}
	}
}

func TestQuotesAndBulletGlyphsAreNotLoss(t *testing.T) {
	r := Compare("a", "• “it’s” fine ▪ ok", "b", "\"it's\" fine ok")
	if r.LostWords != 0 || r.A.Words != 3 {
		t.Errorf("%+v", r)
	}
}

func TestDroppedSemicolonIsOneLoss(t *testing.T) {
	r := Compare("a", "Open the link; the Gemini app opens.", "b", "Open the link the Gemini app opens.")
	if r.LostWords != 1 || len(r.Lost) != 1 || r.Lost[0].Word != "link;" || r.Lost[0].Count != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestDroppedSentenceIsExactlyItsWordsWithItsPage(t *testing.T) {
	a := pagesOf(
		[]string{"Wash your hands before cooking."},
		[]string{"Never share your password with anyone.", "Keep the lid closed."},
	)
	b := pagesOf(
		[]string{"Wash your hands before cooking."},
		[]string{"Keep the lid closed."},
	)
	r := Compare("a.pdf", a, "b.pdf", b)
	want := []string{"Never", "share", "your", "password", "with", "anyone."}
	if r.LostWords != len(want) || !r.Flag {
		t.Fatalf("lostWords %d flag %v: %+v", r.LostWords, r.Flag, r.Lost)
	}
	got := strings.Join(lostWords(r), " ")
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%q not in %q", w, got)
		}
	}
	for _, l := range r.Lost {
		if len(l.Pages) != 1 || l.Pages[0] != 2 {
			t.Errorf("%s pages %v, want [2]", l.Word, l.Pages)
		}
	}
}
