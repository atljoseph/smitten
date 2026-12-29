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

// ExportFile is the one file of a format: <doc>-<version>.<format>. A booklet is a PDF beside the
// pdf, so it is <doc>-<version>-booklet.pdf, and booklet-seq is too. png and svg have an ExportFolder instead.
func ExportFile(dir, name, format string) string {
	if BookletPages(format) {
		return filepath.Join(dir, name+"-"+format+".pdf")
	}
	return filepath.Join(dir, name+"."+format)
}

// PDFName is the name of a version's pdf without the ending. On a sheet it carries the paper:
// <doc>-<version>-us-letter.
func PDFName(name, sheet string) string {
	if sheet == "" {
		return name
	}
	return name + "-" + sheet
}

// ExportFolder is a folder beside a version's files: <doc>-<version>-png or -svg for the pages, and
// <doc>-<version>-assets for the pictures.
func ExportFolder(dir, name, what string) string { return filepath.Join(dir, name+"-"+what) }

// HasExports says whether the doc's folder holds a file or a folder of the version.
func HasExports(dir, doc, version string) bool {
	name := ExportName(doc, version)
	for sheet := range Sheets {
		if _, err := os.Stat(ExportFile(dir, PDFName(name, sheet), "pdf")); err == nil {
			return true
		}
	}
	for _, f := range FormatOrder {
		for _, p := range []string{ExportFile(dir, name, f), ExportFolder(dir, name, f)} {
			if _, err := os.Stat(p); err == nil {
				return true
			}
		}
	}
	return false
}
