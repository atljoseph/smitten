package export

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"smitten/internal/pdf"
	"smitten/internal/settings"
	"smitten/internal/testutil"
)

func TestBookletPagesPutsEachMarkOnItsCover(t *testing.T) {
	outside := map[string]int{coverFront: 1, coverBack: -1}
	all := map[string]int{coverFront: 1, innerFront: 2, innerBack: -2, coverBack: -1}
	facing := map[string]int{coverFront: 1, innerFront: 2, oppositeBack: -3, innerBack: -2, coverBack: -1}
	for _, c := range []struct {
		n     int
		marks map[string]int // from the end when under 0
		want  []int
	}{
		{4, nil, []int{1, 2, 3, 4}},
		{5, nil, []int{1, 2, 3, 4, 5, 0, 0, 0}},
		{4, outside, []int{1, 0, 2, 3, 0, 0, 0, 4}},
		{5, outside, []int{1, 0, 2, 3, 4, 0, 0, 5}},
		{6, outside, []int{1, 0, 2, 3, 4, 5, 0, 6}},
		{2, outside, []int{1, 0, 0, 2}},
		{4, all, []int{1, 2, 3, 4}},
		{5, all, []int{1, 2, 3, 0, 0, 0, 4, 5}},
		{6, all, []int{1, 2, 3, 4, 0, 0, 5, 6}},
		{7, all, []int{1, 2, 3, 4, 5, 0, 6, 7}},
		{8, all, []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{5, map[string]int{coverFront: 1}, []int{1, 0, 2, 3, 4, 5, 0, 0}},
		{5, map[string]int{coverBack: -1}, []int{1, 2, 3, 4, 0, 0, 0, 5}},
		{4, map[string]int{coverFront: 3, innerFront: 1}, []int{3, 1, 2, 4}},
		{6, facing, []int{1, 2, 3, 0, 0, 4, 5, 6}},
		{7, facing, []int{1, 2, 3, 4, 0, 5, 6, 7}},
		{8, facing, []int{1, 2, 3, 4, 5, 6, 7, 8}},
		{5, map[string]int{coverBack: -1, oppositeBack: -2}, []int{1, 2, 3, 0, 0, 4, 0, 5}},
		{6, map[string]int{coverFront: 1, innerFront: 2, oppositeFront: 5}, []int{1, 2, 5, 3, 4, 6, 0, 0}},
	} {
		marks := map[string]int{}
		for m, p := range c.marks {
			if p < 0 {
				p += c.n + 1
			}
			marks[m] = p
		}
		if got := bookletPages(c.n, marks); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%d pages, marks %v: %v, want %v", c.n, marks, got, c.want)
		}
	}
}

func TestWhitePagesAreNamed(t *testing.T) {
	for want, order := range map[string][]int{
		"": {1, 2, 3, 4},
		"1 white page added: page 3 of the booklet":            {1, 2, 0, 3},
		"3 white pages added: pages 2, 3 and 4 of the booklet": {1, 0, 0, 0},
	} {
		if got := whitePages(order); got != want {
			t.Errorf("%v: %q, want %q", order, got, want)
		}
	}
}

// Folding the printed stack must give the pages back in order: each sheet is a leaf of the front half
// and a leaf of the back half.
// The pairs show the booklet's pages as the open book does, white ones too, and the covers first.
func TestBookletPairsReadInOrder(t *testing.T) {
	for _, c := range []struct {
		pages []int
		want  [][2]int
	}{
		{[]int{1, 2, 3, 4}, [][2]int{{4, 1}, {2, 3}}},
		{[]int{1, 2, 3, 0, 0, 4, 5, 6}, [][2]int{{6, 1}, {2, 3}, {0, 0}, {4, 5}}},
		{nil, nil},
	} {
		if got := bookletPairs(c.pages); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: %v, want %v", c.pages, got, c.want)
		}
	}
}

func TestBookletSidesFoldBackIntoOrder(t *testing.T) {
	for _, n := range []int{4, 8, 20} {
		sides := bookletSides(bookletPages(n, nil))
		var front, back []int
		for i := 0; i < len(sides); i += 2 {
			front = append(front, sides[i][1], sides[i+1][0])
			back = append([]int{sides[i+1][1], sides[i][0]}, back...)
		}
		for i, p := range append(front, back...) {
			if p != i+1 {
				t.Fatalf("%d pages: the folded book reads %v", n, append(front, back...))
			}
		}
	}
}

// smallDoc is a doc of its own with the given settings and one word on each page.
func smallDoc(t *testing.T, ws, manuscript string, words ...string) {
	t.Helper()
	dir := filepath.Join(ws, "documents", "small")
	writeFile(t, filepath.Join(dir, "doc.smit.json"), `{"current":"v1"}`)
	writeFile(t, filepath.Join(dir, "v1", "manuscript.smit.json"), manuscript)
	writeFile(t, filepath.Join(dir, "v1", "manuscript.typ"), strings.Join(words, "\n\n#pagebreak()\n"))
}

// A letter doc comes out as half-letter pages on letter sheets, in folding order, and the pdf beside it
// stays as it was.
func TestBookletPutsTwoSmallPagesOnASheet(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	smallDoc(t, ws, `{"title":"Small","page":{"header":false,"footer":false},"formats":{"pdf":{"papersize":"us-letter"},"pdf-booklet":{},"html":false}}`,
		"Front", "Two", "Three", "Four", "Back")
	if r := call(t, env, cfg, "small", "--workspace", ws, "--out", out); r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
	}
	name := settings.ExportName("small", "v1")
	d, err := pdf.Open(settings.ExportFile(filepath.Join(out, "small"), name, settings.PDFBooklet))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	want := [][2]float64{{792, 612}, {792, 612}, {792, 612}, {792, 612}}
	if got := d.Sizes(); !reflect.DeepEqual(got, want) {
		t.Errorf("the sheets are %v, want %v", got, want)
	}
	if sizes := pageSizes(t, settings.ExportFile(filepath.Join(out, "small"), name, "pdf")); len(sizes) != 5 || sizes[0] != [2]float64{612, 792} {
		t.Errorf("the pdf is not 5 letter pages: %v", sizes)
	}
}

// With no mark and no setting at all, a doc that exports pdf can still be asked for a booklet.
func TestBookletNeedsNoSetting(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	smallDoc(t, ws, `{"title":"Small","formats":{"pdf":{"papersize":"a4"}}}`, "One")
	r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", settings.PDFBooklet)
	if r.code != 0 {
		t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
	}
	file := filepath.Join(out, "small", "small-v1-booklet.pdf")
	if strings.TrimSpace(r.out) != file {
		t.Errorf("printed %q, want %s", r.out, file)
	}
	if s := pageSizes(t, file); len(s) != 2 || s[0][0] < 838 || s[0][0] > 842 || s[0][1] < 594 || s[0][1] > 596 { // two a5 pages
		t.Errorf("want 2 sides of a4: %v", s)
	}
}

// Two pages share a side, so a wide page or a page of another size stops the booklet with its number,
// and leaves no file.
func TestBookletRefusesPagesThatDoNotFold(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for name, c := range map[string]struct{ settings, page, want string }{
		"wide":  {`{"title":"Small","formats":{"pdf":{}}}`, "#landscape[Wide]", "page 2 is 8.5 by 5.5 inches, and a booklet needs pages taller than wide"},
		"mixed": {`{"title":"Small","formats":{"pdf":{}}}`, "#page(width: 4in, height: 6in)[Small]", "page 2 is 4 by 6 inches and page 1 is 5.5 by 8.5 inches"},
	} {
		ws, out := copySample(t), t.TempDir()
		smallDoc(t, ws, c.settings, "One")
		writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"), "One\n\n"+c.page+"\n")
		r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", settings.PDFBooklet)
		if r.code != 1 || !strings.Contains(r.errOut, c.want) {
			t.Errorf("%s: exit %d, stderr %q", name, r.code, r.errOut)
		}
		if ents, _ := os.ReadDir(filepath.Join(out, "small")); len(ents) != 0 {
			t.Errorf("%s: left %v", name, ents)
		}
	}
}

// coverDoc is a book with all four covers marked and the given pages between them. Two covers fill the
// page to its edges, one comes after running text with no page break, and one is plain text.
func coverDoc(marks bool, middle ...string) string {
	mark := func(call string) string {
		if !marks {
			return ""
		}
		return call + "\n"
	}
	return mark(`#cover("front")`) + "#page(margin: 0pt)[Outside front]\n\n" +
		mark(`#inner-cover("front")`) + "#page(margin: 0pt)[Inside front]\n\n" +
		strings.Join(middle, "\n\n#pagebreak()\n\n") + "\n\n#pagebreak()\n" +
		mark(`#inner-cover("back")`) + "= Inside back\n\nWords\n\n" +
		mark(`#cover("back")`) + "#page(margin: 0pt)[Outside back]\n"
}

// An empty page the author places is a page of the booklet: it fills the sheet, so no white one is added.
func TestAnEmptyPageFillsTheBooklet(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	smallDoc(t, ws, `{"title":"Small"}`)
	for body, want := range map[string]string{
		"One\n\n#pagebreak()\n\nTwo\n\n#pagebreak()\n\nThree\n":                        "pdf-booklet: 1 white page added: page 4 of the booklet",
		"One\n\n#page(header: none, footer: none)[]\n\nTwo\n\n#pagebreak()\n\nThree\n": "",
	} {
		writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"), body)
		r := call(t, env, cfg, "small", "--workspace", ws, "--out", t.TempDir(), "--format", settings.PDFBooklet)
		if r.code != 0 || strings.TrimSpace(r.errOut) != want {
			t.Errorf("exit %d, stderr %q, want %q", r.code, r.errOut, want)
		}
	}
}

// The sequential booklet is the booklet's own pages in reading order, in a file of their own.
func TestBookletSeqShowsTheOpenBook(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	smallDoc(t, ws, `{"title":"Small","page":{"header":false,"footer":false},"formats":{"pdf":{"papersize":"us-letter"}}}`)
	writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"), coverDoc(true, "One", "Two", "Three"))
	r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", settings.PDFBookletSeq)
	if want := "pdf-booklet-seq: 1 white page added: page 6 of the booklet"; r.code != 0 || strings.TrimSpace(r.errOut) != want {
		t.Fatalf("exit %d, stderr %q, want %q", r.code, r.errOut, want)
	}
	d, err := pdf.Open(filepath.Join(out, "small", "small-v1-booklet-seq.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if want := [][2]float64{{792, 612}, {792, 612}, {792, 612}, {792, 612}}; !reflect.DeepEqual(d.Sizes(), want) {
		t.Fatalf("pages %v, want four of letter on its side", d.Sizes())
	}
	for i, want := range [][]string{{"Outside back", "Outside front"}, {"Inside front", "One"}, {"Two", "Three"}, {"Inside back"}} {
		p, err := d.ReadPage(i+1, pdf.Options{})
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(p.Lines, "\n")
		for _, w := range want {
			if !strings.Contains(text, w) {
				t.Errorf("page %d lacks %q: %q", i+1, w, text)
			}
		}
	}
}

// A page more in the middle of the book leaves every marked page on its cover, and the export names the
// white pages.
func TestMarkedCoversStayOnTheCover(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	middle := []string{"One", "Two", "Three", "Four"}
	for n, white := range map[int]string{
		1: "pdf-booklet: 3 white pages added: pages 4, 5 and 6 of the booklet",
		2: "pdf-booklet: 2 white pages added: pages 5 and 6 of the booklet",
		3: "pdf-booklet: 1 white page added: page 6 of the booklet",
		4: "",
	} {
		ws, out := copySample(t), t.TempDir()
		smallDoc(t, ws, `{"title":"Small","page":{"header":false,"footer":false},"formats":{"pdf":{}}}`)
		writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"), coverDoc(true, middle[:n]...))
		r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", settings.PDFBooklet)
		if r.code != 0 || strings.TrimSpace(r.errOut) != white {
			t.Errorf("%d pages between: exit %d, stderr %q, want %q", n, r.code, r.errOut, white)
			continue
		}
		d, err := pdf.Open(filepath.Join(out, "small", "small-v1-booklet.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		for i, want := range [][2]string{{"Outside back", "Outside front"}, {"Inside front", "Inside back"}} {
			p, err := d.ReadPage(i+1, pdf.Options{})
			if err != nil {
				t.Fatal(err)
			}
			text := strings.Join(p.Lines, " ")
			if a, b := strings.Index(text, want[0]), strings.Index(text, want[1]); a < 0 || b < 0 || strings.Contains(text, "One") {
				t.Errorf("%d pages between: side %d reads %q, want %v", n, i+1, text, want)
			}
		}
	}
}

// The marks are for the booklet alone: every other format comes out the same with them and without.
func TestCoverMarksChangeOnlyTheBooklet(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	made := func(marks bool) (sizes [][2]float64, text string) {
		ws, out := copySample(t), t.TempDir()
		smallDoc(t, ws, `{"title":"Small","page":{"header":false,"footer":false},"formats":{"pdf":{},"html":{},"txt":{},"md":{}}}`)
		writeFile(t, filepath.Join(ws, "documents", "small", "v1", "manuscript.typ"), coverDoc(marks, "One", "Two"))
		if r := call(t, env, cfg, "small", "--workspace", ws, "--out", out); r.code != 0 {
			t.Fatalf("exit %d, stderr %q", r.code, r.errOut)
		}
		d, err := pdf.Open(filepath.Join(out, "small", "small-v1.pdf"))
		if err != nil {
			t.Fatal(err)
		}
		defer d.Close()
		for n := 1; n <= d.Pages(); n++ {
			p, err := d.ReadPage(n, pdf.Options{})
			if err != nil {
				t.Fatal(err)
			}
			text += strings.Join(p.Lines, "\n") + "\f"
		}
		for _, f := range []string{"html", "txt", "md"} {
			b, err := os.ReadFile(filepath.Join(out, "small", "small-v1."+f))
			if err != nil {
				t.Fatal(err)
			}
			text += string(b)
		}
		return d.Sizes(), text
	}
	sizes, text := made(true)
	plainSizes, plain := made(false)
	if len(sizes) != 6 || !reflect.DeepEqual(sizes, plainSizes) || text != plain {
		t.Errorf("with marks: %v\n%s\nwithout: %v\n%s", sizes, text, plainSizes, plain)
	}
}

// Marks that cannot be a book stop the booklet, and say which page.
func TestBadCoverMarksStopTheBooklet(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	for text, want := range map[string]string{
		"#cover(\"front\")\nOne\n#pagebreak()\n#cover(\"front\")\nTwo": `#cover("front") is on page 1 and on page 2, and a book has one`,
		"One\n#pagebreak()\n#inner-cover(\"front\")\nTwo":              `page 2 has #inner-cover("front"), and no page has #cover("front")`,
		"#cover(\"front\")\n#inner-cover(\"front\")\nOne":              `page 1 has two marks, #cover("front") and #inner-cover("front")`,
		"One\n#pagebreak()\n#inner-cover-opposite(\"back\")\nTwo":      `page 2 has #inner-cover-opposite("back"), and no page has #cover("back")`,
		"#cover(\"left\")\nOne":                                        `smitten: #cover takes "front" or "back", not "left"`,
	} {
		ws, out := copySample(t), t.TempDir()
		smallDoc(t, ws, `{"title":"Small","formats":{"pdf":{}}}`, text)
		r := call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", settings.PDFBooklet)
		if r.code != 1 || !strings.Contains(r.errOut, want) {
			t.Errorf("%q: exit %d, stderr %q, want %q", text, r.code, r.errOut, want)
		}
	}
}

// The sheets of both booklets come out as pictures, one a sheet, with each page on the side the PDF has
// it: the pages are plain colors, and the test looks at the middle of each half.
func TestBookletSheetsAsPictures(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws, out := copySample(t), t.TempDir()
	names := []string{"red", "green", "blue", "yellow"}
	colors := map[string][3]uint32{"red": {255, 65, 54}, "green": {46, 204, 64}, "blue": {0, 116, 217}, "yellow": {255, 220, 0}, "white": {255, 255, 255}}
	manuscript := func(n int) string {
		var pages []string
		for _, c := range names[:n] {
			pages = append(pages, "#page(margin: 0pt, fill: "+c+")[]")
		}
		return strings.Join(pages, "\n")
	}
	smallDoc(t, ws, `{"title":"Small","page":{"header":false,"footer":false},"formats":{"pdf":{"papersize":"us-letter"}}}`)
	typ := filepath.Join(ws, "documents", "small", "v1", "manuscript.typ")
	for _, c := range []struct {
		format, folder string
		ppi            []string
		size           image.Point
		sheets         [][2]string
	}{
		{settings.PNGBooklet, "small-v1-png-booklet", nil, image.Pt(1584, 1224), [][2]string{{"yellow", "red"}, {"green", "blue"}}},
		{settings.PNGBookletSeq, "small-v1-png-booklet-seq", []string{"--ppi", "72"}, image.Pt(792, 612), [][2]string{{"yellow", "red"}, {"green", "blue"}}},
	} {
		writeFile(t, typ, manuscript(4))
		r := call(t, env, cfg, append([]string{"small", "--workspace", ws, "--out", out, "--format", c.format}, c.ppi...)...)
		base := strings.Replace(c.folder, "-png", "", 1)
		want := filepath.Join(out, "small", c.folder, base+"-1.png") + "\n" + filepath.Join(out, "small", c.folder, base+"-2.png")
		if r.code != 0 || strings.TrimSpace(r.out) != want {
			t.Fatalf("%s: exit %d, stderr %q, printed\n%s\nwant\n%s", c.format, r.code, r.errOut, r.out, want)
		}
		for i, sheet := range c.sheets {
			f, err := os.Open(filepath.Join(out, "small", c.folder, fmt.Sprintf("%s-%d.png", base, i+1)))
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(f)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds().Size() != c.size {
				t.Errorf("%s: sheet %d is %v, want %v", c.format, i+1, img.Bounds().Size(), c.size)
			}
			for side, color := range sheet {
				r, g, b, _ := img.At(c.size.X/4+side*c.size.X/2, c.size.Y/2).RGBA()
				if got := [3]uint32{r >> 8, g >> 8, b >> 8}; got != colors[color] {
					t.Errorf("%s: sheet %d, side %d is %v, want %s", c.format, i+1, side, got, color)
				}
			}
		}
	}
	// a shorter booklet leaves no old sheet behind, and no pdf is made
	writeFile(t, typ, manuscript(4)+"\n"+manuscript(1))
	call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", settings.PNGBooklet)
	writeFile(t, typ, manuscript(4))
	call(t, env, cfg, "small", "--workspace", ws, "--out", out, "--format", settings.PNGBooklet)
	if got, _ := filepath.Glob(filepath.Join(out, "small", "small-v1-png-booklet", "*")); len(got) != 2 {
		t.Errorf("want the 2 sheets of 4 pages: %v", got)
	}
	if got, _ := filepath.Glob(filepath.Join(out, "small", "*.pdf")); len(got) != 0 {
		t.Errorf("a pdf was made too: %v", got)
	}
	if got := exported(filepath.Join(out, "small"), "small-v1", settings.PNGBooklet); filepath.Base(got) != "small-v1-booklet-1.png" {
		t.Errorf("open finds %q", got)
	}
}
