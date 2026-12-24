package rules

import (
	"fmt"
	"regexp"
	"strings"
)

// UnsafeCode is the error rule for what an author file may not do.
var UnsafeCode = register("unsafe-code", Error, "An author file reads a file, loads a package or calls image() itself instead of using pic()")

var (
	// A Typst string literal; its content is blanked so a word inside text never matches.
	stringLit = regexp.MustCompile(`"(?:\\.|[^"\\])*"`)
	// A call to a function that reads files or runs code. An identifier may hold - and _, and a
	// method call such as a.read() starts with a dot, so none of those may come before the name.
	unsafeCall = regexp.MustCompile(`(?:^|[^\w.\-])(image|read|json|yaml|csv|toml|xml|cbor|plugin)\(`)
	// An import, as a markup command or inside a code block.
	unsafeImport = regexp.MustCompile(`#\s*import\b|(?:^|[^\w.\-])import\s+"`)
	// An include inside a code block; the #include line is checked by the assembler.
	unsafeInclude = regexp.MustCompile(`(?:^|[^\w.\-#])include\s+"`)
)

// CheckUnsafe gives unsafe-code for one author file: a call to image, read, json, yaml, csv,
// toml, xml, cbor or plugin, and any import. docsmith adds the lib import itself, and an
// @preview package would download over the network. It is a second wall: Pandoc's --sandbox
// and Typst's --root are the boundary. file is the name findings use.
func CheckUnsafe(text, file string) []Finding {
	var out []Finding
	for i, line := range strings.Split(text, "\n") {
		code := stringLit.ReplaceAllString(line, `""`)
		if k := strings.Index(code, "//"); k >= 0 {
			code = code[:k]
		}
		var what string
		if m := unsafeCall.FindStringSubmatch(code); m != nil {
			what = m[1] + "()"
		} else if unsafeImport.MatchString(code) {
			what = "import"
		} else if unsafeInclude.MatchString(code) {
			what = "include in code"
		} else {
			continue
		}
		out = append(out, Finding{UnsafeCode, file, fmt.Sprintf("line %d uses %s; author files use pic() for images and may not read files or import", i+1, what)})
	}
	return out
}
