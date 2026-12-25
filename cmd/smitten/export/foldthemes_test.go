package export

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	lp "github.com/ledongthuc/pdf"

	"smitten/internal/testutil"
	"smitten/internal/typsttemplates"
)

// openExport exports a doc to pdf and opens it.
func openExport(t *testing.T, ws string) *lp.Reader {
	t.Helper()
	file, r := exportThemed(t, ws)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	f, pr, err := lp.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return pr
}

func wantPages(t *testing.T, r *lp.Reader, pages int, w, h float64) {
	t.Helper()
	if r.NumPage() != pages {
		t.Fatalf("%d pages, want %d", r.NumPage(), pages)
	}
	for n := 1; n <= pages; n++ {
		if gw, gh := pageBox(t, r, n); gw < w-1 || gw > w+1 || gh < h-1 || gh > h+1 {
			t.Errorf("page %d is %.1f x %.1f pt, want %.0f x %.0f", n, gw, gh, w, h)
		}
	}
}

// strip is the text of a page between two x positions, in the order the file draws it.
func strip(r *lp.Reader, n int, from, to float64) string {
	var b strings.Builder
	for _, tx := range r.Page(n).Content().Text {
		if tx.X >= from && tx.X < to {
			b.WriteString(tx.S)
		}
	}
	return strings.ReplaceAll(b.String(), "\ufffd", "") // the mark the reader gives a glyph with no letter
}

func parts(words ...string) string { return strings.Join(words, "\n\n#pagebreak()\n\n") + "\n" }

// marks is n parts, each with one word that names it.
func marks(n int) string {
	var w []string
	for i := 1; i <= n; i++ {
		w = append(w, fmt.Sprintf("PART%02d", i))
	}
	return parts(w...)
}

// The brochure's six panels, written in the order they are read, land in the order the folds need:
// outside is inside flap | back | front cover, inside is left | middle | right. The panel that folds
// in is the narrow one: at the left of the outside and, behind it, at the right of the inside.
func TestBrochureThemePutsPanelsInFoldingOrder(t *testing.T) {
	testutil.RequireTools(t)
	pr := openExport(t, themedDoc(t, "smit-brochure", `{"pdf":{}}`, parts("FRONTMARK", "FLAPMARK", "LEFTMARK", "MIDDLEMARK", "RIGHTMARK", "BACKMARK")))
	wantPages(t, pr, 2, 792, 612)
	for _, c := range []struct {
		page     int
		from, to float64
		want     string
	}{
		{1, 0, 261, "FLAPMARK"}, {1, 261, 526.5, "BACKMARK"}, {1, 526.5, 792, "FRONTMARK"},
		{2, 0, 265.5, "LEFTMARK"}, {2, 265.5, 531, "MIDDLEMARK"}, {2, 531, 792, "RIGHTMARK"},
	} {
		if got := strings.TrimSpace(strip(pr, c.page, c.from, c.to)); got != c.want {
			t.Errorf("page %d, x %.1f to %.1f holds %q, want %q", c.page, c.from, c.to, got, c.want)
		}
	}
}

// A slide is 16:9, and each #pagebreak() starts the next one.
func TestSlidesThemeIsOneWidePagePerSlide(t *testing.T) {
	testutil.RequireTools(t)
	pr := openExport(t, themedDoc(t, "smit-slides", `{"pdf":{}}`, marks(3)))
	wantPages(t, pr, 3, 960, 540)
	for n := 1; n <= 3; n++ {
		markX(t, pr, n, fmt.Sprintf("PART%02d", n))
	}
}

// Each sheet of the booklet holds the four pages that end up together when the stack is folded, and
// blank pages before the back cover fill the last sheet.
func TestBookletThemePutsPagesInFoldingOrder(t *testing.T) {
	testutil.RequireTools(t)
	for written, sides := range map[int][][2]int{
		4: {{4, 1}, {2, 3}},
		8: {{8, 1}, {2, 7}, {6, 3}, {4, 5}},
		5: {{5, 1}, {2, 0}, {0, 3}, {4, 0}}, // 0: a blank page
	} {
		t.Run(fmt.Sprint(written, " parts"), func(t *testing.T) {
			pr := openExport(t, themedDoc(t, "smit-booklet", `{"pdf":{}}`, marks(written)))
			wantPages(t, pr, len(sides), 792, 612)
			mark := regexp.MustCompile(`PART\d\d`)
			for i, side := range sides {
				for half, part := range side {
					want := ""
					if part > 0 {
						want = fmt.Sprintf("PART%02d", part)
					}
					got := strip(pr, i+1, float64(half)*396, float64(half+1)*396)
					if m := mark.FindString(got); m != want || (want == "" && strings.TrimSpace(got) != "") {
						t.Errorf("side %d, half %d holds %q, want %q", i+1, half+1, got, want)
					}
				}
			}
		})
	}
}

// Inside text longer than a page runs on to the next one with no word lost, doubled or out of order,
// also when a setting wraps the whole body.
func TestBookletThemeRunsLongTextOn(t *testing.T) {
	testutil.RequireTools(t)
	const words = 1500
	var b strings.Builder
	for i := 1; i <= words; i++ {
		fmt.Fprintf(&b, "n%04d ", i)
		if i%90 == 0 {
			b.WriteString("\n\n")
		}
	}
	body := parts("COVERMARK", b.String(), "BACKMARK")
	for name, body := range map[string]string{"plain": body, "wrapped": "#set text(size: 12pt)\n" + body} {
		t.Run(name, func(t *testing.T) {
			pr := openExport(t, themedDoc(t, "smit-booklet", `{"pdf":{}}`, body))
			total := pr.NumPage() * 2
			if total < 8 || total%4 != 0 {
				t.Fatalf("%d booklet pages, want 8 or more and a multiple of 4", total)
			}
			var read strings.Builder
			for p := 1; p <= total; p++ {
				// Page p is on side p, or on the side that mirrors it in the second half.
				side := p
				if p > total/2 {
					side = total + 1 - p
				}
				half := float64(p % 2) // odd pages are on the right
				read.WriteString(strip(pr, side, half*396, (half+1)*396))
			}
			got := regexp.MustCompile(`n\d{4}`).FindAllString(read.String(), -1)
			if len(got) != words {
				t.Fatalf("%d words, want %d", len(got), words)
			}
			for i, w := range got {
				if w != fmt.Sprintf("n%04d", i+1) {
					t.Fatalf("word %d is %s", i+1, w)
				}
			}
		})
	}
}

// What a fold or a slide cannot hold stops the export with a message that names it, never cut-off text.
func TestFoldAndSlideThemesNameWhatDoesNotFit(t *testing.T) {
	testutil.RequireTools(t)
	for name, c := range map[string]struct{ theme, body, want string }{
		"brochure of five panels":   {"smit-brochure", marks(5), "found 5"},
		"brochure panel too tall":   {"smit-brochure", parts("a", "b", "c", "#v(9in)", "e", "f"), "inside middle panel is"},
		"slide left empty":          {"smit-slides", parts("a", "", "c"), "slide 2 is empty"},
		"brochure panel left empty": {"smit-brochure", parts("a", "b", "", "d", "e", "f"), "inside left panel is empty"},
		"slide too full":            {"smit-slides", parts("a", "#lorem(400)", "c"), "slide 2 is"},
		"booklet of two parts":      {"smit-booklet", marks(2), "found 2"},
		"booklet cover too tall":    {"smit-booklet", parts("#v(9in)", "b", "c"), "front cover is"},
		"booklet item over a page":  {"smit-booklet", parts("a", "#block(height: 9in)[b]", "c"), "starts with something taller than a page"},
	} {
		_, r := exportThemed(t, themedDoc(t, c.theme, `{"pdf":{}}`, c.body))
		if r.code == 0 || !strings.Contains(r.errOut, c.want) {
			t.Errorf("%s: exit %d, stderr %q, want a failure holding %q", name, r.code, r.errOut, c.want)
		}
	}
}

// The text setting wins over the sizes these themes set, in every part: the parts are taken out of the
// wrapper that carries the setting, and get it back.
func TestFoldAndSlideThemesTakeTheTextSetting(t *testing.T) {
	testutil.RequireTools(t)
	for theme, n := range map[string]int{"smit-program": 4, "smit-brochure": 6, "smit-slides": 3, "smit-booklet": 4} {
		var p []string
		for i := 0; i < n; i++ {
			p = append(p, "= ONEMARK\n\n== TWOMARK\n\n=== THREEMARK\n\nBODYMARK\n\n+ LISTMARK\n+ LISTMARK")
		}
		ws := themedDoc(t, theme, `{"pdf":{}},"text":{"font":"Go","size":"13pt","h1":"31pt","h2":"23pt","h3":"17pt"}`, parts(p...))
		pr := openExport(t, ws)
		got := map[string]int{}
		for page := 1; page <= pr.NumPage(); page++ {
			run, last := "", lp.Text{}
			end := func() {
				if strings.HasSuffix(run, "MARK") {
					got[fmt.Sprintf("%s %.0f %v", run, last.FontSize, strings.Contains(last.Font, "Go"))]++
				}
				run = ""
			}
			for _, tx := range pr.Page(page).Content().Text {
				if tx.FontSize != last.FontSize || tx.Font != last.Font || tx.Y != last.Y {
					end()
				}
				if tx.S != "\ufffd" {
					run += strings.TrimSpace(tx.S)
				}
				last = tx
			}
			end()
		}
		for _, want := range []string{"ONEMARK 31 true", "TWOMARK 23 true", "THREEMARK 17 true", "BODYMARK 13 true", "1.LISTMARK 13 true", "2.LISTMARK 13 true"} {
			if got[want] != n {
				t.Errorf("%s: %q %d times, want %d; found %v", theme, want, got[want], n, got)
			}
		}
	}
}

// Every slide but the first carries its number.
func TestSlidesAreNumberedAfterTheFirst(t *testing.T) {
	testutil.RequireTools(t)
	pr := openExport(t, themedDoc(t, "smit-slides", `{"pdf":{}}`, parts("first", "second", "third")))
	for n, want := range []string{"", "2", "3"} {
		got := ""
		for _, tx := range pr.Page(n + 1).Content().Text {
			if tx.S >= "0" && tx.S <= "9" {
				got += tx.S
			}
		}
		if got != want {
			t.Errorf("slide %d carries the number %q, want %q", n+1, got, want)
		}
	}
}

// The certificate template is one landscape page.
func TestCertificateTemplateIsOneLandscapePage(t *testing.T) {
	testutil.RequireTools(t)
	body, ok := typsttemplates.Get("certificate")
	if !ok {
		t.Fatal("no certificate template")
	}
	wantPages(t, openExport(t, themedDoc(t, "smit-default", `{"pdf":{}}`, body)), 1, 792, 612)
}

// The card-sheet template holds 8 cards on one letter page; its two numbers change how many fit, and
// cards past the last row go on to another page.
func TestCardSheetTemplateCountIsEasyToChange(t *testing.T) {
	testutil.RequireTools(t)
	body, ok := typsttemplates.Get("card-sheet")
	if !ok {
		t.Fatal("no card-sheet template")
	}
	change := func(s, old, new string) string {
		if strings.Count(s, old) != 1 {
			t.Fatalf("the template holds %q %d times, want once", old, strings.Count(s, old))
		}
		return strings.Replace(s, old, new, 1)
	}
	for name, c := range map[string]struct {
		body  string
		pages []int // cards on each page
	}{
		"as it comes":  {body, []int{8}},
		"a ninth card": {change(body, "#sheet(\n", "#sheet(\n  card[\n    == Card title\n    Text\n  ],\n"), []int{8, 1}},
		"three down":   {change(body, "#let down = 4", "#let down = 3"), []int{6, 2}},
		"three across, two down": {change(change(body, "#let across = 2", "#let across = 3"), "#let down = 4", "#let down = 2"),
			[]int{6, 2}},
	} {
		pr := openExport(t, themedDoc(t, "smit-default", `{"pdf":{}}`, c.body))
		if pr.NumPage() != len(c.pages) {
			t.Errorf("%s: %d pages, want %d", name, pr.NumPage(), len(c.pages))
			continue
		}
		for i, want := range c.pages {
			if n := strings.Count(strip(pr, i+1, 0, 612), "Card title"); n != want {
				t.Errorf("%s: %d cards on page %d, want %d", name, n, i+1, want)
			}
		}
	}
}
