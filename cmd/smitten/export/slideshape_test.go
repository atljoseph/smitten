package export

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// A PowerPoint table holds no picture, so a grid of them goes on slides of two columns: every picture
// is in the file with its label and its alt text, and a slide that carries on repeats the title.
func TestSlidesKeepThePicturesOfAGrid(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	pic := func(alt string) string { return `pic("logos/pot.png", height: 1in, alt: "` + alt + `", caption: none)` }
	ws := themedDoc(t, "smit-slides", `{"pptx":{}},"assets":[{"alias":"logos","path":"../../../shared/logos"}]`, "= T\n\nopening\n\n#pagebreak()\n\n= Pictures\n\n#grid(columns: 3,\n  "+
		pic("alt one")+", "+pic("alt two")+", "+pic("alt three")+",\n  [label one], [label two], [label three],\n)\n\nclosing\n\n#pagebreak()\n\nno heading here\n")
	out := t.TempDir()
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "pptx", "--out", out); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	z := zipText(t, filepath.Join(out, "chili-book", "chili-book-v1.pptx"))
	slide := func(n string) string { return z["ppt/slides/slide"+n+".xml"] }
	for _, c := range []struct {
		n    string
		pics int
		want []string
	}{
		{"1", 0, []string{">T<", "opening"}},
		{"2", 2, []string{">Pictures<", "alt one", "alt two", "label ", "one", "two"}},
		{"3", 1, []string{">Pictures<", "alt three", "three"}},
		{"4", 0, []string{">Pictures<", "closing"}},
		{"5", 0, []string{"no heading here"}},
	} {
		s := slide(c.n)
		if got := strings.Count(s, "<p:pic>"); got != c.pics {
			t.Errorf("slide %s holds %d pictures, want %d", c.n, got, c.pics)
		}
		for _, w := range c.want {
			if !strings.Contains(s, w) {
				t.Errorf("slide %s lacks %q", c.n, w)
			}
		}
		if strings.Contains(s, "stage-pptx") {
			t.Errorf("slide %s names the temp folder", c.n)
		}
	}
	if slide("6") != "" {
		t.Error("there is a sixth slide")
	}
	if strings.Contains(slide("5"), ">Pictures<") {
		t.Error("a slide after a page break has the title of the one before")
	}
}

// A grid beside a picture keeps text that is more than paragraphs in a column of its own, and a picture
// column goes row by row; a table with a header row stays a table.
func TestGridColumns(t *testing.T) {
	text := func(s string) any { return map[string]any{"t": "Para", "c": []any{str(s)}} }
	img := func(s string) any {
		return map[string]any{"t": "Plain", "c": []any{map[string]any{"t": "Image", "c": []any{noAttr(), []any{str(s)}, []any{s + ".png", ""}}}}}
	}
	list := map[string]any{"t": "BulletList", "c": []any{[]any{text("item")}}}
	row := func(cells ...[]any) any {
		var cs []any
		for _, c := range cells {
			cs = append(cs, []any{noAttr(), map[string]any{"t": "AlignDefault"}, nil, nil, c})
		}
		return []any{noAttr(), cs}
	}
	table := func(head []any, rows ...any) any {
		return map[string]any{"t": "Table", "c": []any{noAttr(), nil, nil, []any{noAttr(), head}, []any{[]any{noAttr(), nil, nil, rows}}, []any{noAttr(), nil}}}
	}
	describe := func(b any) string {
		var out []string
		for _, col := range gridColumns(asList(asMap(b)["c"])) {
			s := strings.TrimSpace(plainText(col))
			for _, p := range images(col) {
				s += "<" + asList(asList(p["c"])[2])[0].(string) + ">"
			}
			out = append(out, s)
		}
		return strings.Join(out, " | ")
	}
	for _, c := range []struct {
		name string
		b    any
		want string
	}{
		{"labels under", table(nil, row([]any{img("a")}, []any{img("b")}), row([]any{text("x")}, []any{text("y")})), "x<a.png> | y<b.png>"},
		{"row by row", table(nil, row([]any{img("a")}, []any{text("x")}), row([]any{img("b")}, []any{text("y")})), "<a.png> | x | <b.png> | y"},
		{"a list with a picture", table(nil, row([]any{list, img("a")})), "item | <a.png>"},
	} {
		if !isPictureGrid(c.b) {
			t.Errorf("%s: not a picture grid", c.name)
		}
		if got := describe(c.b); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if isPictureGrid(table([]any{row([]any{text("Head")})}, row([]any{img("a")}))) {
		t.Error("a table with a header row must stay a table")
	}
}

// Pandoc keeps a picture only as a paragraph by itself. Wherever the doc has one, the slides show it, with
// its caption under it, its alt text as the description, and the title on every slide it takes.
func TestSlidesKeepEveryPicture(t *testing.T) {
	pic := func(alt string) string { return `#pic("pot.png", alt: "` + alt + `", caption: none)` }
	body := "= Chili Recipe Book\n\n= Words\n\nSome text.\n\n#box(width: 40%)[" + pic("W") + " #place(top)[on it]]\n\nafter\n\n" +
		"= Alone\n\n" + pic("A") + "\n\n= Mixed\n\nLook " + pic("M") + " here.\n\n" +
		"= Several\n\nText.\n\n" + pic("S1") + "\n" + pic("S2") + "\n\nmore\n\n= Align\n\n#align(center)[" + pic("C") + "]\n\n" +
		"= Figure\n\ntext\n\n#pic(\"pot.png\", alt: \"F\", caption: [The cap])\n\n= List\n\n- item " + pic("L") + "\n- two\n\n" +
		"= Link\n\n#link(\"https://example.com/a\")[" + pic("K") + "]\n\n= Code\n\nscan\n\n#qr(\"https://example.com/b\")\n\n" +
		"= Facts\n\n#table(columns: 2, [*To*], [*Makes*], [print], [PDF])\n\n" + pic("T") + "\n\n= Frame\n\n#rect[" + pic("R") + "]\n"
	z := zipText(t, filepath.Join(exportText(t, "pptx", body), "chili-book-v1.pptx"))
	words, alts := regexp.MustCompile(`<a:t(?: [^>]*)?>([^<]*)`), regexp.MustCompile(`descr="([^"\n&]*)`)
	var got []string
	for i := 1; z[fmt.Sprintf("ppt/slides/slide%d.xml", i)] != ""; i++ {
		slide := z[fmt.Sprintf("ppt/slides/slide%d.xml", i)]
		var line []string
		for _, m := range words.FindAllStringSubmatch(slide, -1) {
			line = append(line, strings.TrimSpace(m[1]))
		}
		for _, m := range alts.FindAllStringSubmatch(slide, -1) {
			line = append(line, "<"+m[1]+">")
		}
		if n := strings.Count(slide, "<p:pic>"); n != len(alts.FindAllString(slide, -1)) {
			t.Errorf("slide %d holds %d pictures: %v", i, n, line)
		}
		if strings.Contains(slide, `descr="K`) && !strings.Contains(slide, "hlinkClick") {
			t.Errorf("slide %d: the picture lost its link", i)
		}
		got = append(got, strings.Join(line, "|"))
	}
	want := []string{"Chili Recipe Book", "Words|Some text.|<W on it>", "Words|after", "Alone|<A>", "Mixed|Look here.|<M>",
		"Several|Text.", "Several|<S1>|<S2>", "Several|more", "Align|<C>", "Figure|text|The cap|<F>", "List|item L|two|<L>", "Link|<K>",
		"Code|scan|https://example.com/b|<https://example.com/b>", "Facts|To|Makes|print|PDF", "Facts|<T>", "Frame|<R>"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("slides:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
