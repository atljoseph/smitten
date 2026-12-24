// Package themeinfo reads what a theme's template.typ names: the fonts it sets and the colors it
// takes from the settings, and finds where Typst gets a font from.
package themeinfo

import (
	"regexp"
	"sort"
	"strings"

	"docsmith/internal/tools"
)

var (
	commentRe = regexp.MustCompile(`(?m)//.*$`)
	fontRe    = regexp.MustCompile(`font:\s*(\([^)]*\)|"[^"]*")`)
	quotedRe  = regexp.MustCompile(`"([^"]+)"`)
	colorAt   = regexp.MustCompile(`colors\.at\("(\w+)"`)
	colorOr   = regexp.MustCompile(`color-or\("(\w+)",\s*(none|rgb\("(#[0-9a-fA-F]{3,8})"\))`)
)

func stripComments(src string) string { return commentRe.ReplaceAllString(src, "") }

// Fonts returns the font families a template sets with `font:`, sorted and without repeats.
func Fonts(src string) []string {
	seen := map[string]bool{}
	for _, m := range fontRe.FindAllStringSubmatch(stripComments(src), -1) {
		for _, q := range quotedRe.FindAllStringSubmatch(m[1], -1) {
			seen[q[1]] = true
		}
	}
	return sorted(seen)
}

// Color is one color key a theme reads from the settings' colors, and what it uses when the key is
// not set: "none" (the theme draws nothing) or a "#rrggbb" value.
type Color struct {
	Name    string
	Default string
}

// Colors returns the color keys a template reads, sorted by name. The named swatches are not
// listed: the author lib's swatch() reads those, not the theme.
func Colors(src string) []Color {
	src = stripComments(src)
	def := map[string]string{}
	for _, m := range colorAt.FindAllStringSubmatch(src, -1) {
		if _, ok := def[m[1]]; !ok {
			def[m[1]] = "none"
		}
	}
	for _, m := range colorOr.FindAllStringSubmatch(src, -1) {
		if m[3] != "" {
			def[m[1]] = m[3]
		} else {
			def[m[1]] = "none"
		}
	}
	var out []Color
	for n, d := range def {
		out = append(out, Color{n, d})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func sorted(m map[string]bool) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func parseFamilies(b []byte) map[string]bool {
	m := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			m[strings.ToLower(l)] = true
		}
	}
	return m
}

// Finder says where Typst gets a font from.
type Finder struct {
	ok                      bool
	builtIn, folder, system map[string]bool
}

// NewFinder asks Typst for its fonts three ways: its own, with the fonts folder added, and with
// the system's. Without Typst every answer is "unknown".
func NewFinder(h tools.Home, fontsDir string) Finder {
	typst, _ := h.FindProgram("typst")
	if typst == "" {
		return Finder{}
	}
	list := func(args ...string) map[string]bool {
		out, _, err := tools.Run(typst, append([]string{"fonts"}, args...), "", h.Env, nil)
		if err != nil {
			return nil
		}
		return parseFamilies(out)
	}
	f := Finder{ok: true, builtIn: list("--ignore-system-fonts")}
	if f.builtIn == nil {
		return Finder{}
	}
	f.folder = map[string]bool{}
	if fontsDir != "" {
		f.folder = list("--ignore-system-fonts", "--font-path", fontsDir)
	}
	f.system = list()
	return f
}

// Where names the place of a font: built into Typst, the fonts folder, the system, or not found.
func (f Finder) Where(name string) string {
	n := strings.ToLower(name)
	switch {
	case !f.ok:
		return "unknown (typst was not found)"
	case f.builtIn[n]:
		return "built into Typst"
	case f.folder[n]:
		return "the fonts folder"
	case f.system[n]:
		return "the system"
	}
	return "not found"
}
