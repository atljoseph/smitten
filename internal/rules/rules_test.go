package rules

import (
	"encoding/json"
	"strings"
	"testing"
)

func parse(t *testing.T, s string) any {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestCheckLinks(t *testing.T) {
	doc := parse(t, `{"blocks":[
	 {"t":"Header","c":[2,["start-here",[],[]],[{"t":"Str","c":"Start"}]]},
	 {"t":"Para","c":[
	  {"t":"Link","c":[["",[],[]],[],["#start-here",""]]},
	  {"t":"Link","c":[["",[],[]],[],["#nope",""]]},
	  {"t":"Link","c":[["",[],[]],[],["https://example.org",""]]},
	  {"t":"Link","c":[["",[],[]],[],["mailto:a@b.c",""]]},
	  {"t":"Link","c":[["",[],[]],[],["other.md",""]]}
	 ]}]}`)
	got := CheckLinks(doc, "manuscript.typ")
	if len(got) != 2 {
		t.Fatalf("want 2 broken links, got %v", got)
	}
	for _, f := range got {
		if f.Rule != BrokenLink || f.Severity() != Error {
			t.Fatal(f)
		}
	}
}

func TestCheckImages(t *testing.T) {
	got := CheckImages([]ImageRef{
		{Src: "a.png", Status: ImageOK},
		{Src: "https://x/a.png", Status: ImageWeb},
		{Src: "/a.png", Status: ImageAbsolute},
		{Src: "../a.png", Status: ImageDotPath},
		{Src: "zzz/a.png", Status: ImageNotAlias},
		{Src: "gone.png", Status: ImageNotFound},
		{Src: "local/a.tiff", Status: ImageNotPicture},
	})
	want := []string{UndeclaredAsset, UndeclaredAsset, UndeclaredAsset, UndeclaredAsset, BrokenLink, BadOption}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i, f := range got {
		if f.Rule != want[i] {
			t.Errorf("%d: %s", i, f.Rule)
		}
	}
}

func TestRegistryAndLines(t *testing.T) {
	names := map[string]bool{}
	for _, r := range All() {
		names[r.Name] = true
		if (r.Severity != Error && r.Severity != Warning) || r.Summary == "" {
			t.Errorf("%s", r.Name)
		}
	}
	for _, n := range []string{"bad-json", "pandoc-read", "bad-option", "missing-include", "broken-link", "unknown-field", "unknown-theme", "undeclared-asset", "alias-clash"} {
		if !names[n] {
			t.Errorf("rule %s is not registered", n)
		}
	}
	f := Finding{BadOption, "manuscript.smit.json", "x"}
	if !strings.HasPrefix(Lines([]Finding{f}), "error bad-option manuscript.smit.json: x") {
		t.Fatal(Lines([]Finding{f}))
	}
}

func TestCheckUnsafe(t *testing.T) {
	bad := []string{
		`#image("x.png")`,
		`#figure(image("x.png"))`,
		`#read("../secret.txt")`,
		`#let a = json("a.json")`,
		`#yaml("a.yml")`, `#csv("a.csv")`, `#toml("a.toml")`, `#xml("a.xml")`, `#cbor("a.cbor")`,
		`#plugin("a.wasm")`,
		`#import "@preview/cetz:0.2.0"`,
		`#import "/_smitten/lib.typ": pic`,
		`#{ import "x.typ" }`,
		`#{ include "x.typ" }`,
	}
	for _, line := range bad {
		got := CheckUnsafe("a line\n"+line+"\n", "sections/a.typ")
		if len(got) != 1 || got[0].Rule != UnsafeCode || got[0].File != "sections/a.typ" || !strings.Contains(got[0].Message, "line 2") {
			t.Errorf("%s: want one unsafe-code on line 2, got %v", line, got)
		}
	}
	ok := []string{
		`#pic("logos/pot.png", width: 40%)`,
		`The word "image(s)" in a "string" stays fine: #my-image("x")`,
		`We import goods, and the preview of it.`,
		`#box(stroke: 1pt)[a.read()]`,
		`// #read("x") is a comment`,
		`#include "sections/a.typ"`,
	}
	for _, line := range ok {
		if got := CheckUnsafe(line+"\n", "m.typ"); len(got) != 0 {
			t.Errorf("%s: want no finding, got %v", line, got)
		}
	}
}

func TestCheckSwallowedSemicolon(t *testing.T) {
	bad := []string{
		`#link("u")[t]; x`,
		`#link("u"); x`,
		`#emph[t]; x`,
		"#box(\n  width: 1pt,\n)[t]; x",
		`See #strong[#link("u")[t]; here] now`,
		`#a.b("x;y")[t(1)]; z`,
	}
	for _, src := range bad {
		got := CheckSwallowedSemicolon("first\n"+src+"\n", "sections/a.typ")
		if len(got) != 1 || got[0].Rule != SwallowedSemicolon || got[0].File != "sections/a.typ" ||
			!strings.Contains(got[0].Message, `write \; to print it`) {
			t.Errorf("%q: want one finding, got %v", src, got)
		}
	}
	if got := CheckSwallowedSemicolon("a\nb\n#link(\"u\")[t]; x\n", "m"); len(got) != 1 || !strings.Contains(got[0].Message, "line 3") {
		t.Errorf("line number: %v", got)
	}
	ok := []string{
		`#link("u")[t]\; x`,
		`Plain text; more text`,
		`#let x = 1; y`,
		`#{ f(1); g(2) }`,
		`// #link("u")[t]; in a comment`,
		`#link("u")[t] ; x`,
		`\#link("u")[t]; x`,
		`#link("a;b")[t] x`,
	}
	for _, src := range ok {
		if got := CheckSwallowedSemicolon(src+"\n", "m"); len(got) != 0 {
			t.Errorf("%q: want none, got %v", src, got)
		}
	}
}

func TestCheckColors(t *testing.T) {
	named := map[string]string{"planning": "#1757ac"}
	lit := []string{
		`#table(stroke: 0.5pt + rgb("#e2e2e2"), [a])`,
		`#text(fill: luma(90))[a]`,
		`#rect(fill: cmyk(1%, 2%, 3%, 4%))[a]`,
		`#rect(fill: color.hsl(10deg, 50%, 50%))[a]`,
		`#set text(fill: color.mix(red, blue))`,
	}
	for _, src := range lit {
		got := CheckColors("first\n"+src+"\n", "sections/a.typ", named)
		if len(got) != 1 || got[0].Rule != ColorLiteral || got[0].File != "sections/a.typ" || got[0].Severity() != Warning ||
			!strings.Contains(got[0].Message, "line 2") || !strings.Contains(got[0].Message, "swatch") || !strings.Contains(got[0].Message, "tableRule") {
			t.Errorf("%q: want one color-literal warning, got %v", src, got)
		}
	}
	for _, src := range []string{
		`#rect(fill: swatch("planning"))[a]`,
		`A string "rgb(1,2,3)" in text`,
		`// #rect(fill: rgb("#fff"))[a]`,
		`#let xrgb(a) = a`,
		`#a.rgb(1)`,
	} {
		if got := CheckColors(src+"\n", "m", named); len(got) != 0 {
			t.Errorf("%q: want none, got %v", src, got)
		}
	}
	got := CheckColors("a\n#rect(fill: swatch(\"planing\"))[a] #swatch(\"planning\")\n", "sections/a.typ", named)
	if len(got) != 1 || got[0].Rule != UnknownSwatch || got[0].Severity() != Error || !strings.Contains(got[0].Message, `"planing"`) || !strings.Contains(got[0].Message, "line 2") {
		t.Errorf("unknown swatch: %v", got)
	}
	if got := CheckColors("#swatch(\"a\")\n", "m", nil); len(got) != 1 || got[0].Rule != UnknownSwatch {
		t.Errorf("no colors.named at all: %v", got)
	}
}

func TestCheckSectionFileOrder(t *testing.T) {
	got := CheckSectionFileOrder([]string{"01-cover.typ", "00-contents.typ", "02-body.typ"}, "manuscript.typ")
	want := "section files are out of reading order: 00-contents.typ comes after 01-cover.typ"
	if len(got) != 1 || got[0].Rule != SectionFileOrder || got[0].File != "manuscript.typ" || got[0].Severity() != Warning || got[0].Message != want {
		t.Errorf("want one warning %q, got %v", want, got)
	}
	// equal numbers do not strictly increase; each file is compared with the numbered file before it
	if got := CheckSectionFileOrder([]string{"020-a.typ", "020-b.typ", "010-c.typ"}, "m"); len(got) != 2 ||
		!strings.Contains(got[0].Message, "020-b.typ comes after 020-a.typ") || !strings.Contains(got[1].Message, "010-c.typ comes after 020-b.typ") {
		t.Errorf("want two warnings, got %v", got)
	}
	for _, names := range [][]string{
		{"010-a.typ", "020-b.typ", "030-c.typ"},
		{"010-a.typ", "notes.typ", "020-b.typ"},
		{"9-a.typ", "10-b.typ"},
		nil,
	} {
		if got := CheckSectionFileOrder(names, "m"); len(got) != 0 {
			t.Errorf("%v: want no warning, got %v", names, got)
		}
	}
}
