package settings

import (
	"fmt"
	"path/filepath"
	"strings"
)

// OutDirProblem checks an export folder (--out or outDir) against the folders it must not be,
// or sit inside: the workspace folder itself, the folder that holds the docs (srcDir),
// rolesDir, themesDir, feedback/ and fonts/. Both paths are made absolute and cleaned, and compared without regard to
// letter case, since macOS and Windows treat Docs and docs as one folder. With srcDir "." exports/
// sits beside the docs, so each doc's folder is checked in place of srcDir. It returns "" when
// the folder is fine, else the text of the bad-option message.
func OutDirProblem(ws, out string) string {
	low := func(p string) string { return strings.ToLower(filepath.Clean(p)) }
	o := low(out)
	if o == low(ws) {
		return fmt.Sprintf("the export folder %s is the workspace folder; point it at a folder such as exports/", out)
	}
	banned := map[string]string{}
	dirs := LoadDirs(ws)
	src := []string{dirs.Src}
	if dirs.Src == "." {
		src = ListDocs(ws)
	}
	for _, d := range append(src, dirs.Roles, dirs.Themes, dirs.Feedback, dirs.Fonts) {
		banned[low(Join(ws, d))] = d + "/"
	}
	for p, name := range banned {
		if o == p {
			return fmt.Sprintf("the export folder %s is %s; export would write over source files", out, name)
		}
		if strings.HasPrefix(o, p+string(filepath.Separator)) {
			return fmt.Sprintf("the export folder %s is inside %s; export would write over source files", out, name)
		}
	}
	return ""
}
