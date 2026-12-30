package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"smitten/internal/rules"
)

// SmittenAlias is the reserved name of the built-in assets alias.
const SmittenAlias = "smitten"

// Reserved reports whether an alias name is kept for the folders smitten puts in the stage
// folder of a PDF run: sections, and any name that starts with an underscore.
func Reserved(name string) bool { return name == "sections" || strings.HasPrefix(name, "_") }

// AliasDecl is one declared alias, with its folder made absolute.
type AliasDecl struct {
	Name  string
	Dir   string // absolute, cleaned
	File  string // label of the file that declared it
	Level Level
}

// Aliases lists the declared aliases from the most local level outward: the manuscript's,
// the doc's, the workspace's, the user's, then the built-in `smitten` alias when an assets
// folder was found. Within one level the declared order is kept. The same name at more than
// one level is fine only when each declaration is the same folder, else alias-clash.
// Layers are given most local first and may be nil.
func Aliases(home, assetsDir string, layers ...*Layer) ([]AliasDecl, []rules.Finding) {
	levels := []Level{Manuscript, Doc, Workspace, User}
	var out []AliasDecl
	var fs []rules.Finding
	first := map[string]AliasDecl{}
	add := func(d AliasDecl) {
		if prev, ok := first[d.Name]; ok {
			if prev.Dir != d.Dir {
				fs = append(fs, rules.Finding{Rule: rules.AliasClash, File: d.File,
					Message: fmt.Sprintf("alias %q is %s here and %s in %s", d.Name, d.Dir, prev.Dir, prev.File)})
			}
		} else {
			first[d.Name] = d
		}
		out = append(out, d)
	}
	for i, l := range layers {
		if l == nil || i >= len(levels) {
			continue
		}
		for _, a := range l.Assets {
			add(AliasDecl{Name: a.Alias, Dir: AbsFrom(home, l.Dir, a.Path), File: l.Label, Level: levels[i]})
		}
	}
	if assetsDir != "" {
		dir := filepath.Clean(assetsDir)
		if a, err := filepath.Abs(dir); err == nil {
			dir = a
		}
		add(AliasDecl{Name: SmittenAlias, Dir: dir, File: "built-in", Level: BuiltIn})
	}
	return out, fs
}

// pictureExt are the kinds of file an export can place.
var pictureExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true}

// IsPicture reports whether an export takes a file of this name as a picture. FindImage, which vet asks,
// and assemble.ImageFiles, which fills an export, both ask here, so what vet passes is there to place.
func IsPicture(name string) bool {
	return !strings.HasPrefix(name, ".") && pictureExt[strings.ToLower(filepath.Ext(name))]
}

// found is the answer for a file that is there.
func found(p string) (string, rules.ImageStatus) {
	if !IsPicture(filepath.Base(p)) {
		return "", rules.ImageNotPicture
	}
	return p, rules.ImageOK
}

// FindImage resolves an image source through the aliases. A path starting with an alias name
// goes straight to that alias; a bare file name is searched alias by alias in order. The file
// name must match in letter case on every system.
func FindImage(src string, aliases []AliasDecl) (string, rules.ImageStatus) {
	lower := lowerPrefix(src)
	switch {
	case lower == "http://" || lower == "https://":
		return "", rules.ImageWeb
	case filepath.IsAbs(src) || (len(src) > 0 && (src[0] == '/' || src[0] == '\\')) || (len(src) > 1 && src[1] == ':'):
		return "", rules.ImageAbsolute
	case len(src) > 0 && (src[0] == '.' || strayPart(src)):
		return "", rules.ImageDotPath
	}
	for i := 0; i < len(src); i++ {
		if src[i] == '/' {
			head, rest := src[:i], src[i+1:]
			for _, a := range aliases {
				if a.Name == head {
					if p, ok := ExactPath(a.Dir, rest); ok {
						return found(p)
					}
					return "", rules.ImageNotFound
				}
			}
			return "", rules.ImageNotAlias
		}
	}
	for _, a := range aliases {
		if p, ok := ExactPath(a.Dir, src); ok {
			return found(p)
		}
	}
	return "", rules.ImageNotFound
}

// strayPart reports whether a path has an empty, . or .. part. The lib of a page knows each picture as
// <alias>/<file> and nothing else, so a path that only leads there would pass vet and show no picture.
func strayPart(src string) bool {
	return slices.ContainsFunc(splitSlash(src), func(p string) bool { return p == "" || p == "." || p == ".." })
}

func lowerPrefix(s string) string {
	for _, p := range []string{"http://", "https://"} {
		if len(s) >= len(p) && equalFold(s[:len(p)], p) {
			return p
		}
	}
	return ""
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if 'A' <= x && x <= 'Z' {
			x += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

// ExactPath finds rel (forward slashes) under base, matching every name's letter case
// exactly, so a manuscript that works on macOS or Windows works on Linux.
func ExactPath(base, rel string) (string, bool) {
	cur := base
	parts := splitSlash(rel)
	if len(parts) == 0 {
		return "", false
	}
	for i, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			cur = filepath.Dir(cur)
			continue
		}
		ents, err := os.ReadDir(cur)
		if err != nil {
			return "", false
		}
		found := false
		for _, e := range ents {
			if e.Name() == part {
				cur = filepath.Join(cur, part)
				found = true
				if i < len(parts)-1 && !e.IsDir() {
					return "", false
				}
				break
			}
		}
		if !found {
			return "", false
		}
	}
	st, err := os.Stat(cur)
	if err != nil || st.IsDir() {
		return "", false
	}
	return cur, true
}

func splitSlash(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == '/' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return out
}

// ImageAlias names the alias that holds an image source: the one a path starts with, or the
// first alias that holds a bare file name. It gives "" when the image does not resolve.
func ImageAlias(src string, aliases []AliasDecl) string {
	if _, st := FindImage(src, aliases); st != rules.ImageOK {
		return ""
	}
	for i := 0; i < len(src); i++ {
		if src[i] == '/' {
			return src[:i]
		}
	}
	for _, a := range aliases {
		if _, ok := ExactPath(a.Dir, src); ok {
			return a.Name
		}
	}
	return ""
}
