// Package weights is the roles weights command.
package weights

import (
	"encoding/json"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/pool"
)

// Flags is the flag table.
var Flags = []cli.Flag{{Name: "json", Type: "bool", Default: "false", Text: "print a compact JSON array of {weight, means, models}, models being an object of agent tool to model"}}

// Run prints the weights of a reviewer: what each means and the model it maps to.
func Run(args []string, c cli.IO) int {
	fs := cli.NewFlagSet("roles weights", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil || len(pos) > 0 {
		c.Errf("roles weights: takes only --json")
		return 2
	}
	if fs.Lookup("json").Value.String() == "true" {
		type row struct {
			Weight string            `json:"weight"`
			Means  string            `json:"means"`
			Models map[string]string `json:"models"`
		}
		rows := make([]row, 0, len(pool.Weights))
		for _, w := range pool.Weights {
			r := row{w.Weight, w.Means, map[string]string{}}
			for _, m := range w.Models {
				r.Models[m.Tool] = m.Model
			}
			rows = append(rows, r)
		}
		b, _ := json.Marshal(rows)
		c.Outf("%s", b)
		return 0
	}
	t := cli.Table{Head: []string{"WEIGHT", "MODEL", "WHAT IT IS"}, Cut: true}
	for _, w := range pool.Weights {
		var ms []string
		for _, m := range w.Models {
			ms = append(ms, m.Tool+": "+m.Model)
		}
		t.Rows = append(t.Rows, []string{w.Weight, strings.Join(ms, ", "), w.Means})
	}
	c.Table(t)
	c.Outf("")
	c.Outf("A reviewer sets its weight in the \"weight\" field of its file; left out, it is the reviewerWeightDefault setting, else standard.")
	return 0
}
