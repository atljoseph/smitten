package search

import (
	"slices"
	"strings"
	"testing"
)

// The words come out as a reader sees them: no markup, each cell, item, string and comment on its own.
func TestTypstWords(t *testing.T) {
	for src, want := range map[string][]string{
		"Under-cooked *kidney* beans\ncan make you #strong[ill].":                {"Under-cooked kidney beans can make you ill."},
		"Start with #link(<weeknight-chili>)[Weeknight chili]. It teaches":       {"Start with Weeknight chili. It teaches"},
		"#pic(\"pot.png\", caption: \"A pot of chili\")":                         {"pot.png", "A pot of chili"},
		"- Ground beef\n- Kidney beans\n\nServe.":                                {"Ground beef", "Kidney beans", "Serve."},
		"#table(columns: 2, [Beef chuck], [Kidney\nbeans])":                      {"Beef chuck", "Kidney beans"},
		"adding 's.#footnote[Rule 1.] Follow this":                               {"adding 's. Follow this", "Rule 1."},
		"Gel is \\$40. See https://example.org/a_b now // to check":              {"Gel is $40. See https://example.org/a_b now", "to check"},
		"#set text(size: 9pt)\n#show heading: it => [#it.body tonight]\nChili":   {"tonight", "Chili"},
		"#if true [Yes] else [No] and more":                                      {"Yes", "No", "and more"},
		"Run `smitten vet` first:\n```sh\nsmitten vet chili-book\nls\n```\nDone": {"Run smitten vet first: Done", "smitten vet chili-book", "ls"},
		"an odd ] and #align(center)[never closed":                               {"an odd ] and never closed"},
		"“Omit needless words”~now":                                              {`"Omit needless words" now`},
	} {
		var got []string
		for _, p := range typstWords(src) {
			got = append(got, p.text)
			if len(p.at) != len(p.text) || !slices.IsSorted(p.at) {
				t.Errorf("%q: the places of %q are wrong: %v", src, p.text, p.at)
			}
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%q:\n got %q\nwant %q", src, got, want)
		}
	}
}

func TestHeadings(t *testing.T) {
	for name, ps := range map[string][]passage{
		"typst":    typstWords("= Book\n== Recipes\nHot.\n=== *Weeknight* chili <weeknight>\nBeans.\n== Tips\n#grid([Rice.])"),
		"markdown": markdownWords("# Book\n## Recipes\nHot.\n### **Weeknight** chili\nBeans.\n## Tips\n\nRice."),
	} {
		got := map[string]string{}
		for _, p := range ps {
			got[p.text] = strings.Join(p.heads, " > ")
		}
		for text, want := range map[string]string{"Hot.": "Book > Recipes", "Beans.": "Book > Recipes > Weeknight chili", "Rice.": "Book > Tips"} {
			if got[text] != want {
				t.Errorf("%s: %q is under %q, want %q", name, text, got[text], want)
			}
		}
	}
}
