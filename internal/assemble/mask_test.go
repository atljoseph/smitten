package assemble

import (
	"strings"
	"testing"
)

func TestMaskText(t *testing.T) {
	for src, want := range map[string]string{
		// a quote mark is a string in code and a quote mark in text
		`6" wide #pic("a)b") say "hi (x`: `6" wide #pic("~~~") say "hi ~x`,
		`#f("a\"b", [say "x)], 1)`:       `#f("~~~~", [say "x~], 1)`,
		`#let a = "x[" // c[` + "\n[ \"": `#let a = "~~"      ` + "\n[ \"",
		`#let a =` + "\n  \"[\"\n\"[":    `#let a =` + "\n  \"~\"\n\"[",
		`#set text(1pt); "(`:             `#set text(1pt); "~`,
		`[#set x; "] "(`:                 `[#set x; "] "~`,
		`[#let x = 1] "(`:                `[#let x = 1] "~`,
		`#if a ["] else {"["} "(`:        `#if a ["] else {"~"} "~`,
		`#for x in y ["] "( #g("(")`:     `#for x in y ["] "~ #g("~")`,
		`#a.b("(").c["](")"): (`:         `#a.b("~").c["]("~"): ~`,
		`#"(" (`:                         `#"~" ~`,
		`#{ let s = "}"; [}] } "(`:       `#{ let s = "~"; [~] } "~`,
		// comments, code samples, escapes, addresses
		"a /* [ /* ] */ ( */ b":        "a                   b",
		"// #pic(\n#pic(":              "        \n#pic(",
		"`#pic(` b":                    "~~~~~~~ b",
		"``#pic(":                      "~~#pic(",
		"```typ\n`#pic(\n``` [":        "~~~~~~\n~~~~~~\n~~~ [",
		"#raw(`(`)":                    "#raw(~~~)",
		`\] \\] \u{5d} \é]`:            `~~ ~~] ~~~~~~ ~~~]`,
		"https://a.org/x_(y)//z) [":    "~~~~~~~~~~~~~~~~~~~~~~~ [",
		"[https://a.org/a] // c":       "[~~~~~~~~~~~~~~~]     ",
		`$ [0, 1) "$" \$ #f("$") $ "(`: `$ ~0, 1~ "~" ~~ #f("~") $ "~`,
		"\"unclosed #f(\"":             "\"unclosed #f(\"",
	} {
		if got := maskText(src); got != want {
			t.Errorf("%q\n got %q\nwant %q", src, got, want)
		}
	}
}

// Only a box that is drawn counts, and its ] is the one that ends it.
func TestWordBoxesAreTheOnesDrawn(t *testing.T) {
	box := func(words string) string { return `box(width: 2in)[#pic("a.png") #place(top)[` + words + `]]` }
	for src, want := range map[string][]string{
		"// #" + box("no") + "\n/* #" + box("no") + " */\n#" + box("yes"):                                {box("yes")},
		"`#" + box("no") + "`\n```typ\n#" + box("no") + "\n```\n#" + box("yes"):                          {box("yes")},
		"#" + box(`a \] b`) + " c ] #" + box("d :) (e"):                                                  {box(`a \] b`), box("d :) (e")},
		"6\" #" + box(`say "hi`) + "\n\n#" + box("`]` // ]\n"):                                           {box(`say "hi`), box("`]` // ]\n")},
		`#box[#pic("a.png", caption: [a :)]) #place(top)[b]]`:                                            {`box[#pic("a.png", caption: [a :)]) #place(top)[b]]`},
		"#page(fill: red)[\n#pic(\"a.png\")\n#place(top)[b]\n]":                                          {"page(fill: red)[\n#pic(\"a.png\")\n#place(top)[b]\n]"},
		"#page[#place(top, pic(\"a.png\"))\n#set text(red)\n#let f(b) = {\n  place(top, b)\n}\n#f[b]\n]": {"page[#place(top, pic(\"a.png\"))\n#set text(red)\n#let f(b) = {\n  place(top, b)\n}\n#f[b]\n]"},
		// a box on such a page is a part of it; on a page with more than that, it is drawn alone
		`#page[#pic("a.png") #place(top)[#` + box("in") + `]]`: {`page[#pic("a.png") #place(top)[#` + box("in") + `]]`},
		"#page[text #" + box("in") + "]":                       {box("in")},
		"#page[#pic(\"a.png\") #place(top)[b]\ntext]":          nil,
		"#page[= Head\n#pic(\"a.png\") #place(top)[b]]":        nil,
		"#page[#pic(\"a.png\") #show: f\n#place(top)[b]]":      nil, // it takes in the end mark
		"#page[#pic(\"a.png\") #place(top, line())]":           nil,
		"#page[#place(top)[b] #pic(\"a.png\")]":                nil,
		// the doc may show one in code many times or never
		"#let f(t) = [\n#page[#pic(\"a.png\") #place(top)[#t]]\n]\n#" + box("in"): {box("in")},
		"#for t in (1, 2) [#page[#pic(\"a.png\") #place(top)[b]]]\n#" + box("in"): {box("in")},
		"#if a [x] else [#page[#pic(\"a.png\") #place(top)[b]]]\n#" + box("in"):   {box("in")},
		"#let f = [a ( b; c]\n#page[#pic(\"a.png\") #place(top)[b]]":              {"page[#pic(\"a.png\") #place(top)[b]]"},
		"#let f(b) = f(b)\n#page[#pic(\"a.png\") #f[b]]":                          nil,
		"#box[#pic(\"a.png\")\n  // over it\n  /* two */ #place(top)[b]]":         {"box[#pic(\"a.png\")\n  // over it\n  /* two */ #place(top)[b]]"},
	} {
		var got []string
		for _, w := range wordBoxes(src) {
			got = append(got, src[w.start:w.end+1])
		}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%s\n got %q\nwant %q", src, got, want)
		}
	}
}

func TestOutlineCallIsTheOneThatRuns(t *testing.T) {
	src := "`#outline()` // #outline(\n```\n#outline(depth: 9)\n```\n#outline(title: \"In (this\", depth: 2)\n"
	start, args, end, ok := OutlineCall(src)
	if !ok || src[start:args] != "#outline(" || src[args:end] != "title: \"In (this\", depth: 2)" {
		t.Errorf("%d %d %d %v", start, args, end, ok)
	}
	if _, _, _, ok := OutlineCall("the code `#outline()`\n"); ok {
		t.Error("a code sample is taken for the contents")
	}
}
