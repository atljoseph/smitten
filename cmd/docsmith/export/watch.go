package export

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"docsmith/internal/settings"
)

// pollEvery is how often the watcher looks at the doc's files.
const pollEvery = time.Second

// watcher reruns the export of one doc when the doc's files change.
type watcher struct {
	s            *session
	doc, version string
	print        string // fingerprint of the files the newest export read
}

func (s *session) newWatcher(doc, version string) *watcher {
	w := &watcher{s: s, doc: doc, version: version}
	w.print = w.fingerprint()
	return w
}

// fingerprint names the state of every file an export reads: the doc's folder, the workspace
// settings and the user's settings file.
func (w *watcher) fingerprint() string {
	var b strings.Builder
	add := func(path string) {
		st, err := os.Stat(path)
		if err != nil {
			fmt.Fprintf(&b, "%s missing\n", path)
			return
		}
		fmt.Fprintf(&b, "%s %d %d\n", path, st.Size(), st.ModTime().UnixNano())
	}
	s := w.s
	add(filepath.Join(s.ws, "work.smith.json"))
	if cfg, err := settings.UserConfigPath(s.o.config, s.c.HomeDir, s.c.WorkDir, s.c.ConfigDir); err == nil {
		add(cfg)
	}
	filepath.WalkDir(settings.DocDir(s.ws, w.doc), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			add(path)
		}
		return nil
	})
	return b.String()
}

// poll reruns the export when the files changed since the last one, prints one line, and
// reports whether it reran. A failed export prints its error and the watch goes on: the files
// of the last good export stay, since a format is renamed into place only when it worked.
func (w *watcher) poll() bool {
	fp := w.fingerprint()
	if fp == w.print {
		return false
	}
	w.print = fp
	s := w.s
	s.quiet = true
	code := s.exportDoc(w.doc, w.version)
	if code == 0 {
		s.c.Outf("rebuilt %s %s: %s", s.last.doc, s.last.version, strings.Join(s.last.formats, ", "))
	} else {
		s.c.Errf("rebuild of %s failed (exit %d); the last good files stay", w.doc, code)
	}
	return true
}

// run polls until ctx ends.
func (w *watcher) run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			w.poll()
		}
	}
}
