package export

import (
	"archive/zip"
	"io"
	"os"
	"regexp"
	"strings"
)

var (
	slideName  = regexp.MustCompile(`^ppt/slides/slide\d+\.xml$`)
	slideFrame = regexp.MustCompile(`(?s)<p:graphicFrame>.*?</p:graphicFrame>`)
	slidePlace = regexp.MustCompile(`<p:ph\b[^>]*?/>`)
)

// freeTables takes a table out of its placeholder when something else on the slide is in the same one.
// Pandoc puts a table and the text under it both in the body of the slide, and a program that shows one
// thing for each placeholder leaves the table out. The table has a place and a size of its own.
func freeTables(slide string) string {
	uses := map[string]int{}
	for _, ph := range slidePlace.FindAllString(slide, -1) {
		uses[ph]++
	}
	return slideFrame.ReplaceAllStringFunc(slide, func(frame string) string {
		ph := slidePlace.FindString(frame)
		if uses[ph] < 2 {
			return frame
		}
		uses[ph]--
		return strings.Replace(frame, ph, "", 1)
	})
}

// fixSlides runs freeTables on each slide of the pptx. The other parts are copied as they are.
func fixSlides(file string) error {
	in, err := zip.OpenReader(file)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := file + ".new"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer os.Remove(tmp) // gone already when all went well
	defer f.Close()
	out := zip.NewWriter(f)
	for _, part := range in.File {
		if !slideName.MatchString(part.Name) {
			if err := out.Copy(part); err != nil {
				return err
			}
			continue
		}
		r, err := part.Open()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			return err
		}
		w, err := out.CreateHeader(&zip.FileHeader{Name: part.Name, Method: part.Method, Modified: part.Modified})
		if err != nil {
			return err
		}
		if _, err := io.WriteString(w, freeTables(string(b))); err != nil {
			return err
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	in.Close() // Windows replaces no open file
	return os.Rename(tmp, file)
}
