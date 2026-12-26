package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"smitten/internal/testutil"
)

// README.md and the set-up page are what guides/smitten-guide gives.
// smitten reads the guide in a program of its own, where go test cannot see it: it would show an old
// result after a change. So the test reads each file of the guide too.
func TestGuideFilesAreCurrent(t *testing.T) {
	testutil.RequireTools(t)
	t.Setenv("SOURCE_DATE_EPOCH", "") // guideTexts sets it; this puts it back
	t.Chdir(testutil.Root())
	sources := []string{"guides/work.smit.json"}
	for _, dir := range pictureFolders {
		sources = append(sources, dir+"/assets.smit.json") // the alt text
	}
	err := filepath.WalkDir(filepath.Join("guides", guideDoc), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			sources = append(sources, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range sources {
		if _, err := os.ReadFile(p); err != nil {
			t.Fatal(err)
		}
	}
	files, err := guideTexts()
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		if got, err := os.ReadFile(name); err != nil || string(got) != want {
			t.Errorf("%s is not what the guide gives: change guides/smitten-guide, then run go generate", name)
		}
	}
}
