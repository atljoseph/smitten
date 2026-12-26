package settings

import (
	"os"
	"path/filepath"
)

// ExportDir is the folder of a doc's finished files, for all its versions: <out>/<doc>.
func ExportDir(out, doc string) string { return filepath.Join(out, doc) }

// ExportName is the name of a version's files in that folder, without the ending:
// <doc>-<version>. A program that opens one shows that name, so it says what the file is.
func ExportName(doc, version string) string { return doc + "-" + version }

// ExportFolder is a folder beside a version's files: <doc>-<version>-png or -svg for the pages, and
// <doc>-<version>-assets for the pictures.
func ExportFolder(dir, name, what string) string { return filepath.Join(dir, name+"-"+what) }

// HasExports says whether the doc's folder holds a file or a folder of the version.
func HasExports(dir, doc, version string) bool {
	name := ExportName(doc, version)
	for _, f := range FormatOrder {
		for _, p := range []string{filepath.Join(dir, name+"."+f), ExportFolder(dir, name, f)} {
			if _, err := os.Stat(p); err == nil {
				return true
			}
		}
	}
	return false
}
