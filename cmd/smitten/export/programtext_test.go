package export

import (
	"encoding/json"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// A table in a panel of the program stays a table: its rows stand under one another.
func TestProgramThemeKeepsTables(t *testing.T) {
	testutil.RequireTools(t)
	pr := openExport(t, themedDoc(t, "smit-program", `{"pdf":{}}`, parts("#table(columns: 2, [A], [B], [C], [D])", "two", "three", "four")))
	at := map[string][2]float64{}
	for _, c := range pr.Page(1).Content().Text {
		if strings.Contains("ABCD", c.S) {
			at[c.S] = [2]float64{c.X, c.Y}
		}
	}
	if len(at) != 4 || at["A"][1] <= at["C"][1] || at["A"][0] >= at["B"][0] || at["A"][1] != at["B"][1] {
		b, _ := json.Marshal(at)
		t.Errorf("the table is not two rows of two: %s", b)
	}
}
