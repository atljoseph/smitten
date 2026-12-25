package extract

import (
	"context"
	"fmt"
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
func Website(c cli.IO, cmd, start string, pick Pick, layers ...*settings.Layer) (string, error) {
	dir, o, err := siteOptions(c, start, pick, layers)
	if err != nil {
		return "", err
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

// Pick says which pages of a website to bring in.
type Pick struct {
	Add, Skip []string
	Max       int // 0 is the starting limit
}

func siteOptions(c cli.IO, start string, pick Pick, layers []*settings.Layer) (string, site.Options, error) {
	o := site.Defaults
	o.Start, o.Add, o.Skip, o.Agent = start, pick.Add, pick.Skip, "smitten/"+version.String()
	if pick.Max > 0 {
		o.MaxPages = pick.Max
	}
	if r := settings.Merge(layers...).Web.Robots; r != nil {
		o.Robots = *r
	}
	dir, err := site.Folder(session.TmpParent(c), start)
	return dir, o, err
}

// Look prints the links of the start page, or of the pages in pick.Add, and opens none of them.
func Look(c cli.IO, start string, pick Pick, layers ...*settings.Layer) error {
	dir, o, err := siteOptions(c, start, pick, layers)
	if err != nil {
		return err
	}
	pages, l, err := site.Look(context.Background(), dir, o)
	if err != nil {
		return err
	}
	listed := false
	for i, p := range pages {
		if i > 0 {
			c.Outf("")
		}
		c.Outf("== %s  %s", oneLine(p.Title), p.URL)
		if p.File != "" {
			c.Outf("saved: %s", p.File)
		}
		if p.Status != site.In {
			c.Outf("%s: %s", p.Status, p.Reason)
		}
		if len(p.Links) == 0 {
			c.Outf("no links; a script may draw them")
			continue
		}
		listed = true
		for _, k := range p.Links {
			what := k.Status
			switch {
			case k.Other:
				what = "other site"
			case what == "" || what == site.Skipped && k.Reason != "--skip" && !strings.HasPrefix(k.Reason, "robots"):
				what = "not in"
			}
			c.Outf("%-10s  %s%s  %s", what, strings.Repeat("  ", k.Level), oneLine(k.Text), k.URL)
		}
	}
	if !listed {
		return fmt.Errorf("no links to show")
	}
	c.Outf("\nlist of pages: %s", filepath.Join(dir, site.ListFile))
	if l.Picked {
		c.Errf("extract: only pages named with --add come in; when all are in, run it without --look")
	}
	return nil
}

// oneLine is the words of a page or link, cut when they are a whole paragraph.
func oneLine(s string) string {
	if s = strings.Join(strings.Fields(s), " "); s == "" {
		return "(no words)"
	}
	if r := []rune(s); len(r) > 100 {
		return string(r[:100]) + "..."
	}
	return s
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
