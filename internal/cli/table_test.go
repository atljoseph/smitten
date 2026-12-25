package cli

import (
	"bytes"
	"testing"
)

func TestTable(t *testing.T) {
	tab := Table{Head: []string{"NAME", "NOTE", "WHAT"}, Cut: true, Rows: [][]string{
		{"a · b", "", "One line\nand another, long enough to be cut in a window"},
		{"longer", "", "Short"},
	}}
	for _, x := range []struct {
		name  string
		width int
		want  string
	}{
		{"a pipe gets all of it, and an empty column is left out", 0, "NAME    WHAT\na · b   One line and another, long enough to be cut in a window\nlonger  Short\n"},
		{"a terminal cuts the text", 40, "NAME    WHAT\na · b   One line and another, long enou…\nlonger  Short\n"},
		{"a narrow one gives the text its own line", 27, "NAME\na · b\n    One line and another,…\nlonger\n    Short\n"},
	} {
		var b bytes.Buffer
		IO{Stdout: &b, Width: x.width}.Table(tab)
		if b.String() != x.want {
			t.Errorf("%s:\n%s\nwant:\n%s", x.name, b.String(), x.want)
		}
	}
	tab.Cut = false
	var b bytes.Buffer
	IO{Stdout: &b, Width: 40}.Table(tab)
	if want := "NAME    WHAT\na · b   One line and another, long enough to be cut in a window\nlonger  Short\n"; b.String() != want {
		t.Errorf("a path or a link is never cut:\n%s", b.String())
	}
}

func TestSeveral(t *testing.T) {
	names := []string{"a/v1", "b/v1", "c/v2"}
	if got := (IO{}).Several(names); got != "a/v1, b/v1, c/v2" {
		t.Error(got)
	}
	if got := (IO{Width: 80}).Several(names); got != "a/v1 and 2 more" {
		t.Error(got)
	}
}
