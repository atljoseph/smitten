package main

import (
	"os"
	"testing"

	"smitten/internal/testutil"
)

// README.md and the set-up page are what guides/smitten-guide gives.
func TestGuideFilesAreCurrent(t *testing.T) {
	testutil.RequireTools(t)
	t.Setenv("SOURCE_DATE_EPOCH", "") // guideTexts sets it; this puts it back
	t.Chdir(testutil.Root())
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
