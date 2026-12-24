package rules

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// ColorLiteral is the warning for a colour written in a section instead of owned by the theme.
	ColorLiteral = register("color-literal", Warning, "A section writes a colour (rgb, luma, cmyk or color.*) instead of using the theme's colors or #swatch")
	// UnknownSwatch is the error for a swatch name colors.named does not define.
	UnknownSwatch = register("unknown-swatch", Error, "A section calls swatch() with a name that colors.named (in manuscript.smith.json or work.smith.json) does not define")
)

var (
	colorCall  = regexp.MustCompile(`(?:^|[^\w.\-])((?:rgb|luma|cmyk)|color\.[\w\-]+)\(`)
	swatchCall = regexp.MustCompile(`(?:^|[^\w.\-])swatch\(\s*"((?:\\.|[^"\\])*)"`)
)

// SwatchNames lists the name of each swatch("name") call in one author file's text, in order,
// with the same reading CheckColors gives unknown-swatch from.
func SwatchNames(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		for _, m := range swatchCall.FindAllStringSubmatch(line, -1) {
			out = append(out, m[1])
		}
	}
	return out
}

// CheckColors gives, for one author file, color-literal (a warning) for each line that calls rgb(,
// luma(, cmyk( or color.*( and unknown-swatch (an error) for each swatch("name") whose name is not in
// named (colors.named). Text inside a string and after // is not read as a colour call; a swatch whose
// name is not a plain string cannot be checked here and panics at export. file is the name findings use.
func CheckColors(text, file string, named map[string]string) []Finding {
	var out []Finding
	for i, line := range strings.Split(text, "\n") {
		for _, m := range swatchCall.FindAllStringSubmatch(line, -1) {
			if _, ok := named[m[1]]; !ok {
				out = append(out, Finding{UnknownSwatch, file, fmt.Sprintf("line %d: swatch(%q) is not a name in colors.named of manuscript.smith.json or work.smith.json", i+1, m[1])})
			}
		}
		code := stringLit.ReplaceAllString(line, `""`)
		if k := strings.Index(code, "//"); k >= 0 {
			code = code[:k]
		}
		if m := colorCall.FindStringSubmatch(code); m != nil {
			out = append(out, Finding{ColorLiteral, file, fmt.Sprintf("line %d: %s( writes a colour in the section; set tableRule, note or codeFill in colors for tables, the To-do note and code, or name it in colors.named and write swatch(\"name\")", i+1, m[1])})
		}
	}
	return out
}
