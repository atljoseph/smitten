package snippets

import (
	"io/fs"
	"slices"
	"testing"
)

func TestEveryEntryHasAFile(t *testing.T) {
	names, err := fs.Glob(files, "*.typ")
	if err != nil || len(names) != len(All) {
		t.Fatalf("%d files, %d snippets: %v", len(names), len(All), err)
	}
	examples, err := fs.Glob(files, "smitten/*.typ")
	if err != nil || len(examples) != len(Examples) {
		t.Fatalf("%d files, %d examples: %v", len(examples), len(Examples), err)
	}
	last := 0
	for _, s := range All {
		at := slices.Index(Types, s.Type)
		if Text(s.Name) == "" || s.Summary == "" || s.Words == "" || at < last {
			t.Errorf("%s is empty, or its type %q is unknown or out of order", s.Name, s.Type)
		}
		last = at
	}
	for _, x := range Examples {
		if _, both := Get(x.Name); both || ExampleText(x.Name) == "" || (x.Settings == "") != (x.SettingsFile == "") {
			t.Errorf("%s is empty, in both branches, or has settings with no file", x.Name)
		}
	}
}
