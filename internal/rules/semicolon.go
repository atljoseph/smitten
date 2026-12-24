package rules

import (
	"fmt"
	"strings"
)

// SwallowedSemicolon is the error rule for a ; that Typst eats after a call in markup.
var SwallowedSemicolon = register("typst-swallowed-semicolon", Error, "A ; follows a #call(...) in markup, and Typst swallows it instead of printing it")

// CheckSwallowedSemicolon gives typst-swallowed-semicolon for one author file: a ; right after
// #name(...), #name[...] or #name(...)[...] in markup. Typst ends the call with it and prints
// nothing, so `#link("u")[text]; more` reads "text more". file is the name findings use.
func CheckSwallowedSemicolon(text, file string) []Finding {
	var out []Finding
	for i := 0; i < len(text); i++ {
		switch {
		case strings.HasPrefix(text[i:], "//"):
			for i < len(text) && text[i] != '\n' {
				i++
			}
		case strings.HasPrefix(text[i:], "/*"):
			if end := strings.Index(text[i+2:], "*/"); end >= 0 {
				i += end + 3
			} else {
				i = len(text)
			}
		case text[i] == '\\':
			i++
		case text[i] == '#':
			j := i + 1
			for j < len(text) && (isIdent(text[j]) || (text[j] == '.' && j+1 < len(text) && isIdent(text[j+1]))) {
				j++
			}
			if j == i+1 || j >= len(text) || (text[j] != '(' && text[j] != '[') {
				continue
			}
			end := j
			for end < len(text) && (text[end] == '(' || text[end] == '[') {
				end = skipGroup(text, end)
			}
			if end < len(text) && text[end] == ';' {
				out = append(out, Finding{SwallowedSemicolon, file, fmt.Sprintf("line %d: Typst swallows the ; after #%s(...); write \\; to print it", 1+strings.Count(text[:end], "\n"), text[i+1:j])})
			}
			i = j - 1
		}
	}
	return out
}

func isIdent(b byte) bool {
	return b == '_' || b == '-' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// skipGroup returns the index just after the ( or [ group that starts at i, or len(text) when
// it never closes. Inside ( ) is code (also { }), where strings may hold brackets; inside [ ] is markup,
// where a backslash escapes the next character.
func skipGroup(text string, i int) int {
	open := text[i]
	closer := map[byte]byte{'(': ')', '[': ']', '{': '}'}[open]
	for i++; i < len(text); i++ {
		c := text[i]
		switch {
		case open != '[' && c == '"':
			for i++; i < len(text) && text[i] != '"'; i++ {
				if text[i] == '\\' {
					i++
				}
			}
		case open == '[' && c == '\\':
			i++
		case c == '(' && open != '[' || c == '[' || c == '{' && open != '[':
			i = skipGroup(text, i) - 1
		case c == closer:
			return i + 1
		}
	}
	return len(text)
}
