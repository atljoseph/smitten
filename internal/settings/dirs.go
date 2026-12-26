package settings

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"smitten/internal/rules"
)

// Dirs are the workspace's folders, as slash paths relative to the workspace. Out is the
// workspace's own outDir only when it is a relative path inside the workspace.
type Dirs struct {
	Src string
	Out string
	// Roles is the folder of the workspace's own role files: reviewers, proofreaders and
	// iterators in one folder. Each file's type says which it is.
	Roles string
	// Themes is the folder of the workspace's own themes.
	Themes   string
	Feedback string
	// Fonts is the folder of the workspace's own font files.
	Fonts string
}

// DefaultDirs are the folder names a workspace uses when work.smit.json names none.
// Feedback is always "feedback" and Fonts "fonts": no key renames them.
var DefaultDirs = Dirs{Src: "documents", Out: "exports", Roles: "roles", Themes: "themes", Feedback: "feedback", Fonts: "fonts"}

// dirKeys lists the folders in the order findings report them: the workspace keys that name
// one, then feedback and fonts, which are fixed and have no key.
var dirKeys = []string{"srcDir", "outDir", "rolesDir", "themesDir", "feedback", "fonts"}

// All returns the folders in dirKeys order.
func (d Dirs) All() []string {
	return []string{d.Src, d.Out, d.Roles, d.Themes, d.Feedback, d.Fonts}
}

// Of returns the folder that holds the items of a kind ("roles" or "themes").
func (d Dirs) Of(kind string) string {
	switch kind {
	case "roles":
		return d.Roles
	case "themes":
		return d.Themes
	}
	return ""
}

// LoadDirs reads work.smit.json and returns its folders. A missing file, or a key that
// is not a good path (Read reports that), leaves the default in place.
func LoadDirs(ws string) Dirs {
	d := DefaultDirs
	l, _ := Read(filepath.Join(ws, "work.smit.json"), Workspace, "work.smit.json")
	for _, x := range []struct {
		dst *string
		v   *string
	}{{&d.Src, l.SrcDir}, {&d.Out, l.OutDir}, {&d.Roles, l.RolesDir}, {&d.Themes, l.ThemesDir}} {
		if x.v != nil && (dirProblem(*x.v) == "" || x.dst == &d.Src && isTop(*x.v)) {
			*x.dst = path.Clean(filepath.ToSlash(*x.v))
		}
	}
	return d
}

// Join returns the absolute path of a folder name (one of the Dirs fields) in the workspace.
func Join(ws, dir string) string { return filepath.Join(ws, filepath.FromSlash(dir)) }

// SrcDir is the folder that holds the workspace's docs.
func SrcDir(ws string) string { return Join(ws, LoadDirs(ws).Src) }

// DocDir is the folder of one doc.
func DocDir(ws, doc string) string { return filepath.Join(SrcDir(ws), doc) }

// DocRoles is the folder of a doc's own role files, beside doc.smit.json. No key renames it.
const DocRoles = "roles"

// DocRolesDir is the folder of one doc's own role files, shared by all its versions.
func DocRolesDir(ws, doc string) string { return filepath.Join(DocDir(ws, doc), DocRoles) }

// StrayDocs lists the folders at the top of the workspace that hold a doc.smit.json but sit
// outside srcDir, so no command lists them. With srcDir "." they are the docs, so none is stray.
func StrayDocs(ws string) []string {
	if LoadDirs(ws).Src == "." {
		return nil
	}
	return listMarked(ws, "doc.smit.json")
}

// isTop says whether a folder setting names the workspace folder itself. Only srcDir may: a doc
// is known by its doc.smit.json, so docs can sit beside exports/ and the other folders.
func isTop(v string) bool { return v != "" && path.Clean(filepath.ToSlash(v)) == "." }

// dirProblem says why a folder setting is not a path inside the workspace, or "".
func dirProblem(v string) string {
	switch {
	case v == "":
		return "is empty"
	case isTop(v):
		return "is the workspace folder itself"
	case !filepath.IsLocal(filepath.FromSlash(v)):
		return "must be a relative path that stays inside the workspace"
	}
	return ""
}

// checkDirs is the workspace-level check of the folder keys: each a relative path inside
// the workspace (outDir alone may point elsewhere, srcDir alone may be ".") and no two naming the same folder.
func checkDirs(l *Layer, label string) []rules.Finding {
	var fs []rules.Finding
	bad := func(format string, a ...any) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf(format, a...)})
	}
	set := []*string{l.SrcDir, l.OutDir, l.RolesDir, l.ThemesDir, nil, nil}
	seen := map[string]string{}
	for i, key := range dirKeys {
		val := DefaultDirs.All()[i]
		if set[i] != nil {
			val = *set[i]
			if key == "srcDir" && isTop(val) {
				continue
			}
			if p := dirProblem(val); p != "" {
				if key == "outDir" && p != "is empty" && p != "is the workspace folder itself" {
					continue // outDir may be an absolute path or sit in the user's home
				}
				bad("%s %q %s", key, val, p)
				continue
			}
		}
		norm := strings.ToLower(path.Clean(filepath.ToSlash(val)))
		if other, ok := seen[norm]; ok {
			bad("%s and %s both name the folder %q; each must be a different folder", other, key, val)
		}
		seen[norm] = key
	}
	return fs
}
