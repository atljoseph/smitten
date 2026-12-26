package main

import (
	"os"
	"path/filepath"
	"testing"

	"smitten/internal/reference"
	"smitten/internal/testutil"
)

// guides/reference/ is what the code gives now.
func TestReferencePagesAreCurrent(t *testing.T) {
	t.Chdir(testutil.Root())
	pages, err := reference.Pages("internal/themes")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range pages {
		if got, err := os.ReadFile(filepath.Join("guides/reference", name)); err != nil || string(got) != want {
			t.Errorf("guides/reference/%s is not what the code gives: run go generate", name)
		}
	}
}
