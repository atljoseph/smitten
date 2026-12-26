package export

import (
	"context"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"smitten/internal/cli"
	sess "smitten/internal/session"
	"smitten/internal/settings"
)

// PreviewFlags is the preview flag table.
var PreviewFlags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "watch", Type: "bool", Default: "false", Text: "after the html is written, keep running: poll the doc's files once a second and rebuild on each change, until Ctrl+C; without it preview writes the html once and ends"},
}

// RunPreview is the preview command, a thin wrapper of export <doc>: it exports html, whatever
// formats the doc lists, into smitten-preview/ of the temp folder; with --watch it keeps
// rebuilding. The reader opens the printed file URL in a browser and reloads after a save. It
// opens no port, injects nothing into the html, and leaves the folder in place on exit.
func RunPreview(args []string, c cli.IO) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runPreview(ctx, args, c)
}

func runPreview(ctx context.Context, args []string, c cli.IO) int {
	fs := cli.NewFlagSet("preview", PreviewFlags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("preview: %v", err)
		return 2
	}
	if len(pos) == 0 || len(pos) > 2 || pos[0] == "" {
		c.Errf("preview: use preview <doc> [<version>]")
		return 2
	}
	doc, version := pos[0], ""
	if len(pos) == 2 {
		version = pos[1]
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	out := filepath.Join(c.TempDir, sess.PreviewDir)
	watch := str("watch") == "true"
	s, e := newSession(c, options{workspace: str("workspace"), config: str("config"), format: "html", out: out, watch: watch, live: true})
	if e != nil {
		return fail(c, e)
	}
	res, err := s.resolve(doc, version)
	if err != nil {
		c.Errf("preview: %v", err)
		return 2
	}
	if themes, _ := s.home.FindItem("themes"); themes != "" {
		if dir, _ := settings.ThemeDir(s.ws, themes, res.Settings.Theme); !slices.Contains(settings.ThemeFormats(dir), "html") {
			c.Errf("preview: the theme %q cannot make html (it has no %s). Run export %s --watch for the formats it makes: %s", res.Settings.Theme, settings.ThemeFile("html"), doc, strings.Join(settings.ThemeFormats(dir), ", "))
			return 2
		}
	}
	var w *watcher
	if watch {
		w = s.newWatcher(doc, version)
	}
	s.quiet = true
	code := s.exportDoc(doc, version)
	if code == 2 || res.Version == "" {
		return code // no version to name: the doc's errors are printed and there is no file to open
	}
	file := filepath.Join(settings.ExportDir(out, res.Doc), settings.ExportName(res.Doc, res.Version)+".html")
	c.Outf("%s", (&url.URL{Scheme: "file", Path: filepath.ToSlash(file)}).String())
	c.Outf("%s", file)
	if !watch {
		return code
	}
	w.run(ctx, pollEvery)
	return 0
}
