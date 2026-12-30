package settings

import (
	"fmt"
	"os"
	"path/filepath"
)

// ExportDir is the folder of a doc's finished files, for all its versions: <out>/<doc>.
func ExportDir(out, doc string) string { return filepath.Join(out, doc) }

// ExportName is the name of a version's files in that folder, without the ending:
// <doc>-<version>. A program that opens one shows that name, so it says what the file is.
func ExportName(doc, version string) string { return doc + "-" + version }

// ExportFile is the one file of a format: <doc>-<version>.<format>. A booklet is a PDF beside the
// pdf, so it is <doc>-<version>-booklet.pdf or -booklet-seq.pdf. A format of PageFiles has an ExportFolder instead.
func ExportFile(dir, name, format string) string {
	if BookletPages(format) {
		return filepath.Join(dir, PageName(name, format)+".pdf")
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

// ExportFolder is a folder beside a version's files: <doc>-<version>-png, -svg, -png-booklet or
// -png-booklet-seq for the pages, and <doc>-<version>-assets for the pictures.
func ExportFolder(dir, name, what string) string { return filepath.Join(dir, name+"-"+what) }

// PageName is the name of a format's file without the ending, and without -<page> when it has one for each:
// <doc>-<version>, or <doc>-<version>-booklet or -booklet-seq for a booklet.
func PageName(name, format string) string {
	if l := layout(format); l != "" {
		return name + "-" + l
	}
	return name
}

// PerImageMin and PerImageMax are how many pages export --per-image can put on one picture.
const (
	PerImageMin = 2
	PerImageMax = 9
)

// PerImage is the name of a png's folder or of its pictures when each holds n pages, so they never mix
// with the single pages: <doc>-<version>-png-4-per-image. With n 0 the name stays.
func PerImage(name string, n int) string {
	if n == 0 {
		return name
	}
	return fmt.Sprintf("%s-%d-per-image", name, n)
}

// HasExports says whether the doc's folder holds a file or a folder of the version.
func HasExports(dir, doc, version string) bool {
	name := ExportName(doc, version)
	for sheet := range Sheets {
		if _, err := os.Stat(ExportFile(dir, PDFName(name, sheet), "pdf")); err == nil {
			return true
		}
	}
	for _, f := range FormatOrder {
		places := []string{ExportFile(dir, name, f), ExportFolder(dir, name, f)}
		if PageFiles(f) == "png" {
			for n := PerImageMin; n <= PerImageMax; n++ {
				places = append(places, ExportFolder(dir, name, PerImage(f, n)))
			}
		}
		for _, p := range places {
			if _, err := os.Stat(p); err == nil {
				return true
			}
		}
	}
	return false
}
