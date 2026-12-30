// Package gallery is what the gallery commands share: a temp folder, sample docs exported from
// workspaces in it, and one PDF that shows the results.
package gallery

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"smitten/cmd/smitten/export"
	"smitten/internal/cli"
	"smitten/internal/pdf"
	"smitten/internal/session"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// Flags is the flag table of a gallery that can show a workspace's own things too.
func Flags(what string) []cli.Flag {
	return []cli.Flag{
		{Name: "workspace", Type: "string", Default: "", Text: "show this workspace's own " + what + " first: a registered name or a folder"},
		{Name: "out", Type: "string", Default: "", Text: session.GalleryOut},
		{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	}
}

// Start reads the flags in fs, those of Flags and any the gallery adds. Its workspace is "" without --workspace, and dest is where the PDF goes.
// A code that is not 0 ends the command, which has said why.
func Start(cmd, file string, fs *flag.FlagSet, args []string, c cli.IO) (s *session.Session, ws, dest string, code int) {
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("%s: %v", cmd, err)
		return nil, "", "", 2
	}
	if len(pos) > 0 {
		c.Errf("%s: takes no arguments, got %q", cmd, pos)
		return nil, "", "", 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	s, err = session.Open(c, session.Options{Workspace: str("workspace"), Config: str("config"), NeedWorkspace: str("workspace") != ""})
	if err != nil {
		return nil, "", "", session.Fail(c, err)
	}
	if str("workspace") != "" {
		ws = s.Workspace
	}
	dest, code = session.GalleryFile(c, cmd, str("out"), file)
	return s, ws, dest, code
}

// Maker makes files in a temp folder of its own, Dir, which Close removes.
type Maker struct {
	Dir   string
	c     cli.IO
	typst string
}

// Open finds Typst and makes the folder.
func Open(c cli.IO) (*Maker, error) {
	ti := tools.Inspect(tools.Home{Env: c.Env, Executable: c.Executable, Temp: c.TempDir}, "typst")
	if msg := ti.Problem(); msg != "" {
		return nil, errors.New(msg)
	}
	typst, err := filepath.Abs(ti.Path)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(session.TmpParent(c), "smitten-work-")
	if err != nil {
		return nil, err
	}
	m := &Maker{Dir: dir, c: c, typst: typst}
	if err := Write(dir, map[string][]byte{config: []byte("{}\n")}); err != nil {
		m.Close()
		return nil, err
	}
	return m, nil
}

// config is the settings file every sample is exported with, in Dir. The user's own is not read, so it
// cannot change a sample.
const config = "user.smit.json"

// Fonts lets the samples use the fonts of these folders: it copies them to where the fonts of config are.
func (m *Maker) Fonts(dirs []string) error {
	for i, d := range dirs {
		if err := os.CopyFS(filepath.Join(tools.UserFonts(filepath.Join(m.Dir, config)), strconv.Itoa(i)), os.DirFS(d)); err != nil {
			return err
		}
	}
	return nil
}

// Close removes the folder.
func (m *Maker) Close() { os.RemoveAll(m.Dir) }

// Compile runs Typst on a file.
func (m *Maker) Compile(in, out string, args ...string) error {
	_, se, err := tools.Run(m.typst, append(append([]string{"compile"}, args...), in, out), filepath.Dir(in), m.c.Env, nil)
	if err != nil {
		return fmt.Errorf("Typst failed: %v\n%s", err, strings.TrimSpace(string(se)))
	}
	return nil
}

// Page compiles the gallery's own page, which reads data as data.json, and writes the PDF to dest.
func (m *Maker) Page(page string, data any, dest string, args ...string) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	in, out := filepath.Join(m.Dir, "gallery.typ"), filepath.Join(m.Dir, "gallery.pdf")
	if err := Write(m.Dir, map[string][]byte{"data.json": b, "gallery.typ": []byte(page)}); err != nil {
		return err
	}
	if err := m.Compile(in, out, args...); err != nil {
		return err
	}
	if b, err = os.ReadFile(out); err != nil {
		return err
	}
	return os.WriteFile(dest, b, 0o644)
}

// Write writes files under dir, by their slash paths, with the folders they need.
func Write(dir string, files map[string][]byte) error {
	for name, b := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Doc is a sample: what goes in manuscript.typ and manuscript.smit.json, in work.smit.json, and other
// files of the workspace by their paths.
type Doc struct {
	Text     string
	Settings map[string]any
	Work     map[string]any
	Files    map[string][]byte
}

// Export makes the doc in the workspace folder ws, which can hold files already, and exports it. It gives
// the files in page order.
func (m *Maker) Export(ws string, d Doc, format string) ([]string, error) {
	const doc = "documents/example/"
	files := map[string][]byte{doc + "doc.smit.json": []byte(`{"current": "v1"}`), doc + "v1/manuscript.typ": []byte(d.Text)}
	work := d.Work
	if work == nil {
		work = map[string]any{}
	}
	for name, v := range map[string]any{"work.smit.json": work, doc + "v1/manuscript.smit.json": d.Settings} {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		files[name] = b
	}
	for name, b := range d.Files {
		files[name] = b
	}
	if err := Write(ws, files); err != nil {
		return nil, err
	}
	c := m.c
	var se bytes.Buffer
	c.Stdout, c.Stderr, c.WorkDir = &bytes.Buffer{}, &se, ws
	out := filepath.Join(ws, "out")
	if code := export.Run([]string{"example", "--workspace", ws, "--config", filepath.Join(m.Dir, config), "--format", format, "--out", out}, c); code != 0 {
		return nil, fmt.Errorf("the export stopped: %s", strings.TrimSpace(se.String()))
	}
	out = settings.ExportDir(out, "example")
	if ext := settings.PageFiles(format); ext != "" { // the pages have a folder of their own
		out, format = settings.ExportFolder(out, settings.ExportName("example", "v1"), format), ext
	}
	if settings.BookletPages(format) { // a PDF, with a name of its own
		format = "pdf"
	}
	return Made(out, format)
}

// Made are the files of a format in a folder, in page order.
func Made(dir, format string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*."+format))
	if err == nil && len(files) == 0 {
		err = fmt.Errorf("no %s was made", format)
	}
	slices.SortFunc(files, func(a, b string) int {
		if len(a) != len(b) { // page 10 after page 9
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	})
	return files, err
}

// Picture is a PDF as the gallery's page reads it: its path from Dir and how many pages it has.
type Picture struct {
	File  string
	Pages int
}

// Picture reads a PDF that is in Dir.
func (m *Maker) Picture(file string) (Picture, error) {
	d, err := pdf.Open(file)
	if err != nil {
		return Picture{}, err
	}
	defer d.Close()
	rel, err := filepath.Rel(m.Dir, file)
	return Picture{File: filepath.ToSlash(rel), Pages: d.Pages()}, err
}

// Each runs f for 0 to n-1, a few at a time, and joins the errors.
func Each(n int, f func(i int) error) error {
	errs := make([]error, n)
	slots := make(chan struct{}, min(4, runtime.NumCPU()))
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			errs[i] = f(i)
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}

// Setup starts every gallery page. Its data is in the variable items.
const Setup = `#set page(paper: "us-letter", flipped: true, margin: 0.55in, numbering: "1")
#set text(size: 10pt)
#show heading.where(level: 1): set text(size: 20pt)
#show heading.where(level: 2): set text(size: 14pt)
#let items = json("data.json")
// a new group's heading goes above its first item
#let group(i, name) = if i == 0 or items.at(i - 1).Group != name { heading(level: 2, name) }
#let code(body, lang) = block(width: 100%, fill: luma(245), inset: 8pt, text(size: 8pt, raw(body, lang: lang, block: true)))
// every page of a PDF, each in a frame: two side by side, or three when there are more, none taller than 2.6in
#let pages(file, n) = layout(size => {
  let columns = if n > 2 { 3 } else { 2 }
  let width = (size.width - (columns - 1) * 8pt) / columns
  let shot(p) = {
    let it = image(file, page: p, width: width)
    if measure(it).height > 2.6in { it = image(file, page: p, height: 2.6in) }
    box(stroke: 0.6pt + gray, it)
  }
  grid(columns: columns, gutter: 8pt, ..range(1, n + 1).map(shot))
})
`
