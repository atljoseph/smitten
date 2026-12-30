package main

import (
	"os"
	"path/filepath"

	_ "smitten/cmd/smitten" // registers its commands for commands.md
	"smitten/internal/reference"
)

// referencePages writes guides/reference/, the reference pages, from what the code of smitten registers.
func referencePages() error {
	pages, err := reference.Pages("internal/themes")
	if err != nil {
		return err
	}
	if pages["reviewers.md"], err = reviewersPage("examples", "guides"); err != nil {
		return err
	}
	for name, text := range pages {
		if err := os.WriteFile(filepath.Join("guides/reference", name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return nil
}
