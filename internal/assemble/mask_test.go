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
		"// #" + box("no") + "\n/* #" + box("no") + " */\n#" + box("yes"):       {box("yes")},
		"`#" + box("no") + "`\n```typ\n#" + box("no") + "\n```\n#" + box("yes"): {box("yes")},
		"#" + box(`a \] b`) + " c ] #" + box("d :) (e"):                         {box(`a \] b`), box("d :) (e")},
		"6\" #" + box(`say "hi`) + "\n\n#" + box("`]` // ]\n"):                  {box(`say "hi`), box("`]` // ]\n")},
		`#box[#pic("a.png", caption: [a :)]) #place(top)[b]]`:                   {`box[#pic("a.png", caption: [a :)]) #place(top)[b]]`},
		"#box[#pic(\"a.png\")\n  // over it\n  /* two */ #place(top)[b]]":       {"box[#pic(\"a.png\")\n  // over it\n  /* two */ #place(top)[b]]"},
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
