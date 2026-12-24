package compare

import (
	"strings"
	"testing"
)

// A table that runs on repeats its header on the next page; the PDF wraps the header cells
// over several lines, here five on page 1 and two on page 2, below other text.
func TestWrappedHeaderOnTheNextPageIsListedNotLost(t *testing.T) {
	a := pagesOf(
		[]string{"Precision Bits per", "weight", "Memory per billion", "parameters", "Quality", "Q6 6 about 0.8 GB Very close"},
		[]string{"What lowering precision does", "A model remembers nothing between turns.", "Precision Bits per weight Memory per billion", "parameters Quality", "Q5 5 about 0.7 GB Close"},
	)
	b := "Precision Bits per weight Memory per billion parameters Quality\nQ6 6 about 0.8 GB Very close\n" +
		"What lowering precision does\nA model remembers nothing between turns.\nQ5 5 about 0.7 GB Close"
	r := Compare("a.pdf", a, "b.pdf", b)
	if r.LostWords != 0 || r.Flag {
		t.Fatalf("repeated header counted as loss: %+v", r.Lost)
	}
	if len(r.RepeatedHeaders) != 1 || r.RepeatedHeaders[0].Side != "a" || len(r.RepeatedHeaders[0].Pages) != 1 || r.RepeatedHeaders[0].Pages[0] != 2 ||
		r.RepeatedHeaders[0].Line != "Precision Bits per weight Memory per billion parameters Quality" {
		t.Errorf("repeatedHeaders %+v", r.RepeatedHeaders)
	}
}

// The same page, with a real sentence dropped from B next to the repeated header: the header is
// not a loss, the sentence still is, exactly its words.
func TestRealSentenceBesideARepeatedHeaderIsStillLost(t *testing.T) {
	a := pagesOf(
		[]string{"Precision Bits per", "weight", "Q6 6 about 0.8 GB Very close"},
		[]string{"Never share your password with anyone.", "Precision Bits per weight", "Q5 5 about 0.7 GB Close"},
	)
	b := "Precision Bits per weight\nQ6 6 about 0.8 GB Very close\nQ5 5 about 0.7 GB Close"
	r := Compare("a.pdf", a, "b.pdf", b)
	got := strings.Join(lostWords(r), " ")
	if r.LostWords != 6 || !r.Flag || !strings.Contains(got, "password") || strings.Contains(got, "Precision") {
		t.Fatalf("lost %d %q", r.LostWords, got)
	}
}

// B only adds words when it repeats a header, so B's lines are never dropped: dropping them
// invents loss (here A holds the sentence twice, far apart, and B holds it at two page tops).
func TestRepeatedLinesOfBAreKept(t *testing.T) {
	a := pagesOf(
		[]string{"Open the door slowly."},
		[]string{"First line.", "Second line."},
		[]string{"Third line.", "Fourth line.", "Fifth line.", "Sixth line.", "Open the door slowly."},
	)
	b := pagesOf(
		[]string{"Open the door slowly."},
		[]string{"Open the door slowly.", "First line.", "Second line."},
		[]string{"Third line.", "Fourth line.", "Fifth line.", "Sixth line."},
	)
	if r := Compare("a.pdf", a, "b.pdf", b); r.LostWords != 0 || len(r.RepeatedHeaders) != 0 {
		t.Fatalf("%+v %+v", r.Lost, r.RepeatedHeaders)
	}
}

// A long number at a line start is a word, not a list number: wrapping the line there must not
// lose it. A list number has one or two digits.
func TestLongNumberAtALineStartIsAWord(t *testing.T) {
	a := "submit the Information form (No. 34405) listing AI"
	b := "submit the Information form (No.\n34405) listing AI"
	if r := Compare("a", a, "b", b); r.LostWords != 0 || r.A.Words != r.B.Words {
		t.Fatalf("%+v", r)
	}
	if r := Compare("a", "1. one\n12. two", "b", "one two"); r.LostWords != 0 || r.A.Words != 2 {
		t.Errorf("list numbers are not words: %+v", r)
	}
}

// Two hyphens in one word, broken at different places, give the same letters with other spaces.
func TestSameLettersWithOtherSpacesIsNotLoss(t *testing.T) {
	a := "The behind-\nthe-scenes briefing"
	b := "The behind-the-\nscenes briefing"
	if r := Compare("a", a, "b", b); r.LostWords != 0 || r.Flag {
		t.Fatalf("%+v", r.Lost)
	}
	if r := Compare("a", "The behind the scenes briefing", "b", "The behind scenes briefing"); r.LostWords != 1 {
		t.Errorf("a dropped word is still a loss: %+v", r.Lost)
	}
}
