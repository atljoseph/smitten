package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	examplesPage = "examples/README.md"
	pageHeight   = 600                   // pixels
	pageFrame    = "rgb(5, 23, 50, 22%)" // a thin gray line on a white page, next to nothing on a dark one
)

var (
	exportLink = regexp.MustCompile(`(?:(examples|guides)/)?exports/([\w-]+)/([\w-]+)-(v\d+)\.(\w+)`)
	shownPage  = regexp.MustCompile(`<a href="([^"]+\.pdf)"><img src="(covers/[^"]+\.png)"`)
)

// sharePicture makes art/smitten.png from the drawing, at the size GitHub shows for a shared link.
func sharePicture() error {
	page := `#set page(width: 1280pt, height: 640pt, margin: 0pt); #image("art/smitten.svg", width: 100%)`
	_, err := run(page, "typst", "compile", "--ppi", "72", "-", "art/smitten.png")
	return err
}

// examplesSite makes examples/index.html, the web page of examples/README.md.
func examplesSite() error {
	_, err := run("", "pandoc", examplesPage, "-s", "--metadata", "pagetitle=smitten examples", "-H", "examples/head.html", "-o", "examples/index.html")
	return err
}

// pages makes a picture of page 1 of each PDF that examples/README.md shows. It first moves the
// links in that README and in the guide to the current version of each doc.
func pages() error {
	version, err := current("guides", "smitten-guide")
	if err != nil {
		return err
	}
	files, err := filepath.Glob("guides/smitten-guide/" + version + "/sections/*.typ")
	if err != nil {
		return err
	}
	for _, f := range append([]string{examplesPage}, files...) {
		if err := relink(f); err != nil {
			return err
		}
	}
	b, err := os.ReadFile(examplesPage)
	if err != nil {
		return err
	}
	shown := shownPage.FindAllStringSubmatch(string(b), -1)
	if len(shown) == 0 {
		return fmt.Errorf("%s shows no PDF", examplesPage)
	}
	for _, s := range shown {
		m := exportLink.FindStringSubmatch(s[1])
		if m == nil {
			return fmt.Errorf("%s: %s is no export", examplesPage, s[1])
		}
		out := "examples/" + s[2]
		page := fmt.Sprintf(`#set page(width: auto, height: auto, margin: 0pt)
#let page1 = image("/%s", page: 1, height: %dpt)
#context {
  let size = measure(page1)
  page1
  place(top + left, dx: 0.5pt, dy: 0.5pt, rect(width: size.width - 1pt, height: size.height - 1pt, stroke: 1pt + %s))
}`, exportPath(m, m[4]), pageHeight, pageFrame)
		if _, err := run(page, "typst", "compile", "--root", ".", "--ppi", "72", "-", out); err != nil {
			return err
		}
		fmt.Println(out)
	}
	return nil
}

// exportPath is the file a link to an export names, for one version, from the repo root.
func exportPath(m []string, version string) string {
	return fmt.Sprintf("%s/exports/%s/%s-%s.%s", linkWorkspace(m), m[2], m[3], version, m[5])
}

// linkWorkspace is the workspace of a link. A link in examples/README.md to its own exports names none.
func linkWorkspace(m []string) string {
	if m[1] == "" {
		return "examples"
	}
	return m[1]
}

// relink moves each link to an export in one file to the doc's current version. A linked file
// that version does not have yet is exported.
func relink(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var failed error
	text := exportLink.ReplaceAllStringFunc(string(b), func(link string) string {
		m := exportLink.FindStringSubmatch(link)
		if failed != nil || m[2] != m[3] {
			return link
		}
		version, err := current(linkWorkspace(m), m[2])
		if err != nil {
			failed = err
			return link
		}
		file := exportPath(m, version)
		if _, err := os.Stat(file); err != nil {
			if _, failed = export(linkWorkspace(m), m[2], m[5]); failed != nil {
				return link
			}
			fmt.Println(file)
		}
		return strings.TrimSuffix(link, m[4]+"."+m[5]) + version + "." + m[5]
	})
	if failed != nil || text == string(b) {
		return failed
	}
	fmt.Println(path)
	return os.WriteFile(path, []byte(text), 0o644)
}
