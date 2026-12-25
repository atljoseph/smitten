package extract

import (
	"context"
	"path/filepath"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/site"
	"smitten/internal/version"
)

// Website brings a website in, or goes on with it, and returns the one HTML file its pages are
// in; website.json, the list of the pages, sits beside it. What came in goes to stderr.
func Website(c cli.IO, cmd, start string, add, skip []string, layers ...*settings.Layer) (string, error) {
	dir, err := site.Folder(session.TmpParent(c), start)
	if err != nil {
		return "", err
	}
	o := site.Defaults
	o.Start, o.Add, o.Skip, o.Agent = start, add, skip, "smitten/"+version.String()
	if r := settings.Merge(layers...).Web.Robots; r != nil {
		o.Robots = *r
	}
	n := 0
	o.Log = func(format string, a ...any) {
		if n++; n%25 == 0 {
			c.Errf("%s: "+format, append([]any{cmd}, a...)...)
		}
	}
	file, l, err := site.Fetch(context.Background(), dir, o)
	if l != nil {
		report(c, cmd, l, filepath.Join(dir, site.ListFile))
	}
	return file, err
}

// shown is how many pages of each kind the report names; the list has them all.
const shown = 10

func report(c cli.IO, cmd string, l *site.List, list string) {
	by := map[string][]string{}
	for _, p := range l.Pages {
		by[p.Status] = append(by[p.Status], strings.TrimSpace(p.URL+" ("+p.Reason+")"))
	}
	c.Errf("%s: %d pages in, %d failed, %d skipped, %d undecided, %d links in the text to pages not brought in; the list is %s",
		cmd, len(by[site.In]), len(by[site.Failed]), len(by[site.Skipped]), len(by[site.Undecided]), len(l.Gaps), list)
	for _, k := range []struct {
		name string
		rows []string
	}{{"failed", by[site.Failed]}, {"skipped", by[site.Skipped]}, {"undecided", by[site.Undecided]}} {
		for i, r := range k.rows {
			if i == shown {
				c.Errf("%s: %s: %d more in the list", cmd, k.name, len(k.rows)-shown)
				break
			}
			c.Errf("%s: %s: %s", cmd, k.name, r)
		}
	}
}
