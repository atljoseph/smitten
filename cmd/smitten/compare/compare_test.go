package compare

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/cli"
	"smitten/internal/testutil"
)

func TestCleanUpCases(t *testing.T) {
	cases := []struct {
		name       string
		a, b       string
		wordsA     int
		wordsB     int
		lost       float64
		passages   int
		firstA     string
		firstB     string
		wantFlag   bool
		wantWhere  string
		wantTrunc  bool
		skipPassge bool
	}{
		{name: "same file", a: "one two three", b: "one two three", wordsA: 3, wordsB: 3},
		{name: "bullets drawn differently", a: "• Soak beans\n• Boil beans", b: "- Soak beans\n1. Boil beans", wordsA: 4, wordsB: 4},
		{name: "list letters and brackets", a: "a) one\n(1) two", b: "b. one\n2) two", wordsA: 2, wordsB: 2},
		{name: "hyphen join at a line end", a: "youth-\nprotection rules", b: "youth-protection rules", wordsA: 2, wordsB: 3, passages: 1, firstA: "youthprotection rules", firstB: "youth protection rules"},
		{name: "ligatures and curly quotes", a: "oﬃce “quoted” it’s", b: "office \"quoted\" it's", wordsA: 3, wordsB: 3},
		{name: "runs of space", a: "a    b", b: "a b", wordsA: 2, wordsB: 2},
		{
			name: "one word lost", a: "alpha beta gamma delta", b: "alpha beta delta", wordsA: 4, wordsB: 3, lost: 25, passages: 1,
			firstA: "alpha beta gamma delta", firstB: "alpha beta delta", wantFlag: true, wantWhere: `"alpha beta gamma"`,
		},
		{
			name: "an insertion is not a loss", a: "alpha beta", b: "alpha NEW beta", wordsA: 2, wordsB: 3, passages: 1,
			firstA: "alpha beta", firstB: "alpha NEW beta",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := Compare("a.txt", c.a, "b.txt", c.b)
			if r.A.Words != c.wordsA || r.B.Words != c.wordsB || r.LostPercent != c.lost || r.Flag != c.wantFlag || len(r.Diffs) != c.passages {
				t.Fatalf("%+v", r)
			}
			if c.passages > 0 {
				d := r.Diffs[0]
				if d.A != c.firstA || d.B != c.firstB || (c.wantWhere != "" && d.Where != c.wantWhere) {
					t.Errorf("passage %+v", d)
				}
			}
		})
	}
}

func TestRepeatedLinesLeftOutOfAPDFOfThreePages(t *testing.T) {
	page := func(n int, body string) string {
		return "<!-- page " + string(rune('0'+n)) + " -->\nGarden Guide\n" + body + "\nPage " + string(rune('0'+n)) + "\n"
	}
	three := page(1, "red") + page(2, "green") + page(3, "blue")
	r := Compare("a.pdf", three, "b.md", "red green blue")
	if r.A.Words != 3 || len(r.Diffs) != 0 {
		t.Errorf("3 pages: %+v", r)
	}
	// a one-page and a two-page file have no furniture (a line must repeat on 3 pages)
	one := page(1, "red")
	if r := Compare("a.pdf", one, "b.md", "red"); r.A.Words != 5 || len(r.Diffs) == 0 || len(r.Furniture) != 0 {
		t.Errorf("1 page: %+v", r)
	}
	// but a line that opens page 2 and repeats page 1 is a repeated header, listed
	two := page(1, "red") + page(2, "green")
	if r := Compare("a.pdf", two, "b.md", "red green"); len(r.Furniture) != 0 || len(r.RepeatedHeaders) != 2 || r.A.Words != 6 {
		t.Errorf("2 pages: %+v", r)
	}
}

func TestWherePageAndTruncation(t *testing.T) {
	a := "<!-- page 1 -->\none two three four\n<!-- page 2 -->\nTry the chatbot now please\n"
	b := "one two three four\nTry the robot now please\n"
	r := Compare("a.pdf", a, "b.txt", b)
	if len(r.Diffs) != 1 || r.Diffs[0].Where != `page 1, "one two three"` {
		// the passage holds 8 words of shared text on each side, so it starts on page 1
		t.Fatalf("%+v", r.Diffs)
	}
	// more than 50 passages: 50 listed, truncated true
	var x, y []string
	for i := 0; i < 60; i++ {
		x = append(x, "w"+strings.Repeat("a", i+1)+" "+strings.Repeat("s ", 20))
		y = append(y, "z"+strings.Repeat("b", i+1)+" "+strings.Repeat("s ", 20))
	}
	r = Compare("a.txt", strings.Join(x, ""), "b.txt", strings.Join(y, ""))
	if len(r.Diffs) != 50 || !r.Truncated {
		t.Errorf("%d passages, truncated %v", len(r.Diffs), r.Truncated)
	}
	// two unrelated long files end quickly: diffs empty, truncated, flag true
	long := func(p string) string {
		var sb strings.Builder
		for i := 0; i < 22000; i++ {
			sb.WriteString(p + strings.Repeat("x", i%7) + string(rune('a'+i%26)) + string(rune('a'+(i/26)%26)) + string(rune('a'+(i/676)%26)) + " ")
		}
		return sb.String()
	}
	r = Compare("a.txt", long("p"), "b.txt", long("q"))
	if !r.Truncated || !r.Flag || len(r.Diffs) != 0 || r.A.Words != 22000 {
		t.Errorf("unrelated files: truncated %v flag %v diffs %d words %d", r.Truncated, r.Flag, len(r.Diffs), r.A.Words)
	}
}

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var so, se bytes.Buffer
	c := cli.IO{Stdout: &so, Stderr: &se, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
	code := Run(args, c)
	return code, so.String(), se.String()
}

// A file compared with itself prints an empty diffs; an edited copy prints the changed passage.
func TestCompareCommand(t *testing.T) {
	pdf := filepath.Join(testutil.Root(), "testdata", "extract", "plain.pdf")
	code, so, se := run(t, pdf, pdf)
	if code != 0 {
		t.Fatal(se)
	}
	var r Result
	if err := json.Unmarshal([]byte(so), &r); err != nil {
		t.Fatalf("%v\n%s", err, so)
	}
	if len(r.Diffs) != 0 || r.A.File != "plain.pdf" || r.A.Words == 0 || r.Flag || !strings.Contains(so, `"diffs": []`) {
		t.Errorf("self compare: %s", so)
	}
	edited := filepath.Join(t.TempDir(), "edited.md")
	os.WriteFile(edited, []byte("The pantry\nA short guide with ordinary words. Beans are soaked, then fried until tender.\nSoak the beans\nBoil the beans\n"), 0o644)
	code, so, se = run(t, pdf, edited)
	if code != 0 {
		t.Fatal(se)
	}
	json.Unmarshal([]byte(so), &r)
	if len(r.Diffs) != 1 || !strings.Contains(r.Diffs[0].A, "boiled") || !strings.Contains(r.Diffs[0].B, "fried") {
		t.Errorf("edited copy: %s", so)
	}
}

// Pandoc writes a picture as its description in brackets. The brackets are not part of any word, so a file
// that says the same words has lost none.
func TestAPictureDescriptionIsNotALoss(t *testing.T) {
	testutil.RequireTools(t)
	dir := t.TempDir()
	page, words := filepath.Join(dir, "a.html"), filepath.Join(dir, "b.md")
	os.WriteFile(page, []byte(`<p>Eat well.</p><p><img src="x.png" alt="A pot of chili"></p><p>Call [me] now.</p>`), 0o644)
	os.WriteFile(words, []byte("Eat well.\n\nA pot of chili\n\nCall [me] now.\n"), 0o644)
	code, so, se := run(t, page, words)
	if code != 0 {
		t.Fatal(se)
	}
	var r Result
	if err := json.Unmarshal([]byte(so), &r); err != nil {
		t.Fatalf("%v\n%s", err, so)
	}
	if r.LostWords != 0 || len(r.Diffs) != 0 || r.A.Words != r.B.Words {
		t.Errorf("the same words, but compare says: %s", so)
	}
}

func TestCompareExitCodes(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "a.txt")
	os.WriteFile(good, []byte("x"), 0o644)
	if code, _, se := run(t, good, filepath.Join(dir, "gone.txt")); code != 2 {
		t.Errorf("missing: %d %s", code, se)
	}
	odd := filepath.Join(dir, "a.rtf")
	os.WriteFile(odd, []byte("x"), 0o644)
	if code, _, se := run(t, good, odd); code != 2 || !strings.Contains(se, ".pdf") {
		t.Errorf("type: %d %s", code, se)
	}
	bad := filepath.Join(dir, "bad.pdf")
	os.WriteFile(bad, []byte("not a pdf"), 0o644)
	if code, _, se := run(t, good, bad); code != 1 {
		t.Errorf("corrupt: %d %s", code, se)
	}
	if code, _, _ := run(t, good); code != 2 {
		t.Errorf("one file: %d", code)
	}
}
