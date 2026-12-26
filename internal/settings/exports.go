package settings

import (
	"os"
	"path/filepath"
	"strings"
)

// ExportName is the name of a version's files in the export folder, without the ending:
// <doc>-<version>. A program that opens one shows that name, so it says what the file is.
func ExportName(doc, version string) string { return doc + "-" + version }

// ExportFolder is a folder beside a version's files: <doc>-<version>-png or -svg for the pages, and
// <doc>-<version>-assets for the pictures.
func ExportFolder(out, name, what string) string { return filepath.Join(out, name+"-"+what) }

// HasExports says whether the export folder holds a file or a folder of the version.
func HasExports(out, doc, version string) bool {
	name := ExportName(doc, version)
	for _, f := range FormatOrder {
		for _, p := range []string{filepath.Join(out, name+"."+f), ExportFolder(out, name, f)} {
			if _, err := os.Stat(p); err == nil {
				return true
			}
		}
	}
	return false
}

// SameExportName finds a version of another doc whose files would get the same name, as
// <doc>/<version>, or "". A name and a label may both hold hyphens, so "menu" version "kids-v1" and
// "menu-kids" version "v1" are both menu-kids-v1. Letter case is ignored, as macOS and Windows do.
func SameExportName(ws, doc, version string) string {
	name := strings.ToLower(ExportName(doc, version))
	for _, d := range ListDocs(ws) {
		if d == doc || !strings.HasPrefix(name, strings.ToLower(d)+"-") {
			continue
		}
		for _, v := range ListVersions(DocDir(ws, d)) {
			if strings.ToLower(ExportName(d, v)) == name {
				return d + "/" + v
			}
		}
	}
	return ""
}
