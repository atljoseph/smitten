package settings

import (
	"fmt"
	"os"
	"path/filepath"

	"smitten/internal/rules"
)

// CheckTheme finds the theme a version uses and gives its findings: unknown-theme when the folder
// is missing or lacks the file a format in formats needs, and, for a theme of the workspace, the
// unsafe-code rules on its template.typ (a workspace theme is Typst the user wrote, so it may no
// more read files or import than an author file may; the built-in themes need neither). dir is
// the theme folder, from is "workspace" or "built-in".
func CheckTheme(ws, builtIn, name string, formats []string) (dir, from string, out []rules.Finding) {
	dir, from = ThemeDir(ws, builtIn, name)
	bad := func(format string, a ...any) {
		out = append(out, rules.Finding{Rule: rules.UnknownTheme, File: "manuscript.smit.json", Message: fmt.Sprintf(format, a...)})
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		bad("the theme %q is not in the themes folder or in the workspace's %s/", name, LoadDirs(ws).Themes)
		return dir, from, out
	}
	needTypst := false
	for _, f := range formats {
		file := ThemeFile(f)
		if file == "" {
			continue // md, adoc and txt take nothing from the theme
		}
		if st, err := os.Stat(filepath.Join(dir, file)); err != nil || st.IsDir() {
			bad("the theme %q has no %s in %s", name, file, dir)
		}
		needTypst = needTypst || file == "template.typ"
	}
	if from == "workspace" && needTypst {
		if b, err := os.ReadFile(filepath.Join(dir, "template.typ")); err == nil {
			out = append(out, rules.CheckUnsafe(string(b), WorkspaceThemeFile(ws, name, "template.typ"))...)
		}
	}
	return dir, from, out
}
