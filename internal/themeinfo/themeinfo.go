// Package themeinfo reads what a theme's template.typ names: the fonts it sets and the colors it
// takes from the settings, and finds where Typst gets a font from.
package themeinfo

import (
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"smitten/internal/tools"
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

// Face is one font file Typst found: its family, style and weight. File is "" for a font Typst
// carries inside itself.
type Face struct {
	Family, File, Style string
	Weight              int
}

var (
	faceFile  = regexp.MustCompile(`^\s*[├└]\s(.+)$`)
	faceStyle = regexp.MustCompile(`Style: (\w+), Weight: (\d+)`)
)

// parseFaces reads what typst fonts --variants prints: a family on a line of its own, then for each
// face a line with its file and one with its style.
func parseFaces(out string) []Face {
	var faces []Face
	family := ""
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimRight(l, "\r")
		if m := faceFile.FindStringSubmatch(l); m != nil {
			f := Face{Family: family, File: m[1]}
			if f.File == "(Embedded)" {
				f.File = ""
			}
			faces = append(faces, f)
		} else if m := faceStyle.FindStringSubmatch(l); m != nil && len(faces) > 0 {
			f := &faces[len(faces)-1]
			f.Style = strings.ToLower(m[1])
			f.Weight, _ = strconv.Atoi(m[2])
		} else if strings.TrimSpace(l) != "" {
			family = strings.TrimSpace(l)
		}
	}
	return faces
}

// The places Where names.
const (
	InWorkspace = "the workspace's fonts folder"
	InSmitten   = "your smitten fonts folder"
	InTypst     = "built into Typst"
	InComputer  = "this computer"
	NotFound    = "not found"
)

// Finder says where Typst gets a font from.
type Finder struct {
	dirs   []string
	ws     string
	faces  []Face // of the font folders and of Typst itself, in the order Typst takes them
	where  map[string]string
	system func() map[string]string // the families of this computer by lower-case name, read when first asked for
}

// NewFinder asks Typst for the fonts of the workspace ws ("" for none), of the user's fonts folder and its own.
// Without Typst every answer is "unknown".
func NewFinder(h tools.Home, ws string) *Finder {
	typst, _ := h.FindProgram("typst")
	if typst == "" {
		return &Finder{}
	}
	f := &Finder{dirs: h.FontDirs(ws), ws: ws}
	out, _, err := tools.Run(typst, append([]string{"fonts", "--ignore-system-fonts", "--variants"}, tools.FontArgs(f.dirs)...), "", h.Env, nil)
	if err != nil {
		return &Finder{}
	}
	all := parseFaces(string(out))
	rank := func(x Face) int {
		if x.File == "" {
			return len(f.dirs)
		}
		for i, d := range f.dirs {
			if strings.HasPrefix(x.File, d+string(filepath.Separator)) {
				return i
			}
		}
		return len(f.dirs)
	}
	sort.SliceStable(all, func(i, j int) bool { return rank(all[i]) < rank(all[j]) })
	f.faces, f.where = all, map[string]string{}
	own := 0
	if len(f.dirs) > 0 && ws != "" && filepath.Base(f.dirs[0]) == tools.WorkspaceFonts && sameDir(filepath.Dir(f.dirs[0]), ws) {
		own = 1
	}
	for _, x := range all {
		n := strings.ToLower(x.Family)
		if f.where[n] != "" {
			continue
		}
		switch r := rank(x); {
		case r < own:
			f.where[n] = InWorkspace
		case r < len(f.dirs):
			f.where[n] = InSmitten
		default:
			f.where[n] = InTypst
		}
	}
	f.system = sync.OnceValue(func() map[string]string {
		m := map[string]string{}
		out, _, err := tools.Run(typst, []string{"fonts"}, "", h.Env, nil)
		if err != nil {
			return m
		}
		for _, l := range strings.Split(string(out), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				m[strings.ToLower(l)] = l
			}
		}
		return m
	})
	return f
}

func sameDir(a, b string) bool {
	b, err := filepath.Abs(b)
	return err == nil && filepath.Clean(a) == b
}

// OK says whether Typst could be asked.
func (f *Finder) OK() bool { return f.where != nil }

// Where names the place of a font: one of the constants above.
func (f *Finder) Where(name string) string {
	n := strings.ToLower(name)
	switch {
	case !f.OK():
		return "unknown (typst was not found)"
	case f.where[n] != "":
		return f.where[n]
	case f.system()[n] != "":
		return InComputer
	}
	return NotFound
}

// Families lists the fonts of the workspace, of the user's fonts folder and of Typst, sorted. place limits the list to one of the constants; "" is all.
func (f *Finder) Families(place string) []string {
	seen := map[string]bool{}
	for _, x := range f.faces {
		if strings.HasSuffix(x.Family, " Math") { // for formulas, not for text
			continue
		}
		if place == "" || f.where[strings.ToLower(x.Family)] == place {
			seen[x.Family] = true
		}
	}
	return sorted(seen)
}

// Computer lists the fonts only this computer has, sorted: not the workspace's, the user's fonts folder's or Typst's.
func (f *Finder) Computer() []string {
	seen := map[string]bool{}
	if f.OK() {
		for n, name := range f.system() {
			if f.where[n] == "" {
				seen[name] = true
			}
		}
	}
	return sorted(seen)
}

// Files are the font files of a family, one for each style and weight, the workspace's before
// the user's. It is empty for a font of Typst or of this computer.
func (f *Finder) Files(name string) []Face {
	var out []Face
	seen := map[string]bool{}
	for _, x := range f.faces {
		k := x.Style + strconv.Itoa(x.Weight)
		if x.File != "" && strings.EqualFold(x.Family, name) && !seen[k] {
			seen[k] = true
			out = append(out, x)
		}
	}
	return out
}
