package layout

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"docsmith/internal/testutil"
)

// Every item's owning source file still holds its name, so a rename in the code turns this red
// until the page is updated.
func TestLayoutNamesAreInTheCode(t *testing.T) {
	for _, g := range Groups() {
		for _, it := range g.Items {
			b, err := os.ReadFile(filepath.Join(testutil.Root(), it.Owner))
			if err != nil {
				t.Errorf("%s: cannot read the owner %s: %v", it.Name, it.Owner, err)
				continue
			}
			name := strings.TrimSuffix(it.Name, "/")
			name = strings.TrimPrefix(name, "assets/") // the file inside assets/
			name = strings.TrimSuffix(name, "*")
			name = strings.TrimPrefix(name, "<version>")
			if name == "" || strings.ContainsAny(name, "<>") {
				continue
			}
			if !strings.Contains(string(b), name) {
				t.Errorf("%s does not hold the name %q", it.Owner, name)
			}
		}
	}
}

// Every *.smith.json name the code holds (outside this package) is a row of the smith files
// table, so a new settings file turns this red until the page names it.
func TestSmithFilesTableNamesEveryFileTheCodeKnows(t *testing.T) {
	inTable := map[string]bool{}
	for _, f := range SmithFiles() {
		inTable[f.Name] = true
	}
	name := regexp.MustCompile(`[a-z][a-z-]*\.smith\.json`)
	src := testutil.Root()
	found := map[string]bool{}
	for _, top := range []string{"cmd", "internal"} {
		filepath.WalkDir(filepath.Join(src, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.Contains(p, "/internal/layout/") {
				return nil
			}
			b, _ := os.ReadFile(p)
			for _, n := range name.FindAllString(string(b), -1) {
				found[n] = true
			}
			return nil
		})
	}
	if len(found) == 0 {
		t.Fatal("the code names no *.smith.json file; the scan is broken")
	}
	for n := range found {
		if !inTable[n] {
			t.Errorf("the code names %s but the smith files table has no row for it", n)
		}
	}
}
