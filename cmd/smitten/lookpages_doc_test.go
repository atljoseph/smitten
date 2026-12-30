package smitten

import (
	"os"
	"strings"
	"testing"

	"smitten/internal/reference"
)

// A booklet needs a multiple of 4 pages. The man text of export says what to do with the white ones, and the export
// skill has the agent ask.
func TestTheBookletPageCountIsExplained(t *testing.T) {
	skill, err := os.ReadFile("../../skills/export.md")
	if err != nil {
		t.Fatal(err)
	}
	for where, text := range map[string]string{"export man": reference.ExportMan(), "the export skill": string(skill)} {
		for _, want := range []string{"4, 8, 12 or 16", "white pages", "`#page(header: none, footer: none)[]`"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s has no %q", where, want)
			}
		}
	}
}

// The measured times of --per-image, with their date and the computer, are in the man text of export and in its
// section of commands.md.
func TestPerImageTimesAreInTheReference(t *testing.T) {
	page, err := os.ReadFile("../../guides/reference/commands.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(string(page), "\n### export\n")
	section, _, _ = strings.Cut(section, "\n### ")
	for where, text := range map[string]string{"commands.md": section, "export man": reference.ExportMan()} {
		for _, want := range []string{"Last tested | 20", "smitten is", "Computer | "} {
			if !strings.Contains(text, want) {
				t.Errorf("%s has no %q", where, want)
			}
		}
	}
}
