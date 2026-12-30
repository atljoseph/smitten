// Package export is the export command. Typst makes pdf, png and svg from a stage folder;
// Pandoc makes the other formats from the JSON of the sandboxed vet read.
package export

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/rules"
	sess "smitten/internal/session"
	"smitten/internal/settings"
)

// Flags is the export flag table. main's command table holds it, and Run builds its FlagSet
// from it, so the flags the docs list are the flags the command takes.
var Flags = []cli.Flag{
	{Name: "workspace", Type: "string", Default: "", Text: "workspace name or folder"},
	{Name: "config", Type: "string", Default: "", Text: "path of the user's user.smit.json"},
	{Name: "format", Type: "string", Default: "", Text: "one format: " + settings.FormatChoice() + ". png and svg write one file per page, in a folder of their own, <doc>-<version>-png/ or <doc>-<version>-svg/. pdf-booklet is the doc as a small book to print and fold, <doc>-<version>-booklet.pdf: half-size pages, two on each side of a sheet. pdf-booklet-seq is that book lying open, <doc>-<version>-booklet-seq.pdf: the same pages, two side by side in reading order, to look at and not to fold. png-booklet and png-booklet-seq are the sheets of those two as pictures, one file for each side, in <doc>-<version>-png-booklet/ and <doc>-<version>-png-booklet-seq/. The formats after svg keep text, headings, lists, tables, links, images, alt text and captions; page layout (#grid, #align, #place, page size) is lost or flattened; html keeps the page header and footer as bars. epub is an e-book, md is GitHub Markdown, adoc is AsciiDoc and txt is plain text, with the alt text in place of each picture. md and adoc link to their pictures, which go in one folder beside them, <doc>-<version>-assets/. html is one file with its pictures inside; with \"folder\": true in formats.html it links to that same folder"},
	{Name: "sheet", Type: "string", Default: "", Text: "for the pdf: the paper it comes out on, " + settings.SheetChoice() + ". The page takes the shape of the sheet, by growing in width or height, and is then made as large as the sheet. It makes the pdf alone, as <doc>-<version>-<sheet>.pdf, and leaves the other files as they are; formats.pdf.sheet does the same at every export"},
	{Name: "ppi", Type: "string", Default: "", Text: "for png, png-booklet and png-booklet-seq: how many pixels to an inch of the page, 36 to 600; " + strconv.Itoa(pagePPI) + " if omitted. With no --format it makes the png alone, in the same folder as any png export"},
	{Name: "per-image", Type: "string", Default: "", Text: "for png, png-booklet and png-booklet-seq: how many pages go on each picture, " + strconv.Itoa(settings.PerImageMin) + " to " + strconv.Itoa(settings.PerImageMax) + ", to look over a doc fast. Each page has its number above it, the one in the name of its own file. A picture is at most 10 inches wide, 1440 pixels; --ppi 288 doubles that. They go in a folder of their own, <doc>-<version>-png-4-per-image/, and the other files stay as they are. With no --format it means png"},
	{Name: "out", Type: "string", Default: "", Text: "output folder; the workspace outDir setting (exports/ if unset) if omitted"},
	{Name: "preview", Type: "bool", Default: "false", Text: "export to the temp folder and open the result"},
	{Name: "all-versions", Type: "bool", Default: "false", Text: "export every version of the doc (or of every doc with no <doc>), each to its own files, <doc>/<doc>-<version>.<format>; a version that fails does not stop the rest; cannot be used with a <version>, --watch or --preview"},
	{Name: "watch", Type: "bool", Default: "false", Text: "after the export, keep running: poll the doc's files once a second and rerun the export on each change; needs one doc, prints one line per rebuild, keeps the last good files when a rebuild fails, and runs until Ctrl+C"},
}

// Run is the command. It returns the exit code and never calls os.Exit.
func Run(args []string, c cli.IO) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx, args, c)
}

// run is Run with the context that ends --watch.
func run(ctx context.Context, args []string, c cli.IO) int {
	fs := cli.NewFlagSet("export", Flags)
	pos, err := cli.Parse(fs, args)
	if err != nil {
		c.Errf("export: %v", err)
		return 2
	}
	str := func(n string) string { return fs.Lookup(n).Value.String() }
	o := options{workspace: str("workspace"), config: str("config"), format: str("format"), sheet: str("sheet"), ppi: pagePPI, out: str("out"), preview: str("preview") == "true", watch: str("watch") == "true", allVersions: str("all-versions") == "true"}
	if len(pos) > 2 {
		c.Errf("export: too many arguments; use export [<doc> [<version>]]")
		return 2
	}
	var doc, version string
	if len(pos) > 0 {
		doc = pos[0]
	}
	if len(pos) > 1 {
		version = pos[1]
	}
	if len(pos) == 2 && doc == "" {
		c.Errf("export: a version needs a doc")
		return 2
	}
	if o.format != "" && !settings.ValidFormat(o.format) {
		c.Errf("export: --format must be %s, not %q%s", settings.FormatChoice(), o.format, settings.WhyNoFormat(o.format))
		return 2
	}
	if o.sheet != "" {
		if _, ok := settings.Sheets[o.sheet]; !ok {
			c.Errf("export: --sheet must be %s, not %q", settings.SheetChoice(), o.sheet)
			return 2
		}
		if o.format == "" {
			o.format = "pdf"
		}
		if o.format != "pdf" {
			c.Errf("export: --sheet is for the pdf, not %s", o.format)
			return 2
		}
	}
	if v := str("ppi"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 36 || n > 600 {
			c.Errf("export: --ppi must be a whole number from 36 to 600, not %q", v)
			return 2
		}
		if o.format == "" {
			o.format = "png"
		}
		if settings.PageFiles(o.format) != "png" {
			c.Errf("export: --ppi is for png, %s and %s, not %s", settings.PNGBooklet, settings.PNGBookletSeq, o.format)
			return 2
		}
		o.ppi = n
	}
	if v := str("per-image"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < settings.PerImageMin || n > settings.PerImageMax {
			c.Errf("export: --per-image must be a whole number from %d to %d, not %q", settings.PerImageMin, settings.PerImageMax, v)
			return 2
		}
		if o.format == "" {
			o.format = "png"
		}
		if settings.PageFiles(o.format) != "png" {
			c.Errf("export: --per-image is for png, %s and %s, not %s", settings.PNGBooklet, settings.PNGBookletSeq, o.format)
			return 2
		}
		o.perImage = n
	}
	if o.allVersions {
		switch {
		case version != "":
			c.Errf("export: --all-versions and a <version> can't be used together")
			return 2
		case o.watch:
			c.Errf("export: --watch follows one version; drop --all-versions")
			return 2
		case o.preview:
			c.Errf("export: --preview follows one version; drop --all-versions")
			return 2
		}
	}
	if o.preview && doc == "" {
		c.Errf("export: --preview needs a <doc>")
		return 2
	}
	if o.watch && doc == "" {
		c.Errf("export: --watch needs one <doc>")
		return 2
	}
	s, e := newSession(c, o)
	if e != nil {
		return fail(c, e)
	}
	docs := []string{doc}
	if doc == "" {
		docs = settings.ListDocs(s.ws)
		if len(docs) == 0 {
			c.Errf("export: the workspace %s has no doc, so nothing was written", s.ws)
			return 1
		}
	}
	var w *watcher
	if o.watch {
		w = s.newWatcher(doc, version) // fingerprinted before the export, so a save during it reruns
	}
	failed := false
	for _, d := range docs {
		versions := []string{version}
		if o.allVersions {
			if versions = settings.ListVersions(settings.DocDir(s.ws, d)); len(versions) == 0 {
				c.Errf("export: the doc %s has no version, so nothing was written", d)
				failed = true
			}
		}
		for _, v := range versions {
			if code := s.exportDoc(d, v); code == 2 {
				return 2
			} else if code != 0 {
				failed = true
			}
		}
	}
	if w != nil {
		w.run(ctx, pollEvery)
		return 0
	}
	if failed {
		return 1
	}
	return 0
}

func fail(c cli.IO, e *exitErr) int {
	if e.msg != "" && (e.code == 2 || len(e.findings) == 0) {
		c.Errf("%s", e.msg)
	}
	for _, f := range e.findings {
		if f.Severity() == rules.Error {
			fmt.Fprintln(c.Stderr, f.Line())
		}
	}
	return e.code
}

// exportDoc exports one doc and returns 0, 1 or 2. Output is written under a temporary name
// in its final folder and renamed into place only when it worked.
func (s *session) exportDoc(doc, version string) int {
	want := s.o.format
	if s.o.preview && want == "" {
		want = "pdf"
	}
	j, e := s.job(doc, version, want)
	if e != nil {
		if s.o.preview && want == "pdf" && e.code == 1 && s.o.format == "" {
			// the doc does not export a PDF: preview the first format it does export
			if first := s.firstFormat(doc, version); first != "" {
				j, e = s.job(doc, version, first)
			}
		}
		if e != nil {
			return fail(s.c, e)
		}
	}
	defer j.close()
	s.last = rebuilt{doc: j.res.Doc, version: j.res.Version, formats: j.formats}
	p, e := j.prepare()
	if e != nil {
		return fail(s.c, e)
	}
	j.noteFont()
	for _, f := range p.Findings { // said here too: the file it makes looks finished
		if f.Rule == rules.EmptyDoc {
			s.c.Errf("%s", f.Line())
		}
	}
	out := s.o.out
	if out == "" && s.o.preview {
		out = filepath.Join(s.tmpParent(), sess.PreviewDir)
	}
	if out == "" {
		out = settings.AbsFrom(s.c.HomeDir, s.ws, j.res.Settings.OutDir)
	}
	out = settings.AbsFrom(s.c.HomeDir, s.c.WorkDir, out) // a relative --out is read from the working folder
	if !(s.o.preview && s.o.out == "") {
		if msg := settings.OutDirProblem(s.ws, out); msg != "" {
			return fail(s.c, &exitErr{code: 1, findings: []rules.Finding{{Rule: rules.BadOption, File: "manuscript.smit.json", Message: msg}}})
		}
	}
	dir, name := settings.ExportDir(out, j.res.Doc), settings.ExportName(j.res.Doc, j.res.Version)
	_, statErr := os.Stat(dir)
	newDir := statErr != nil
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.c.Errf("cannot make %s: %v", dir, err)
		return 2
	}
	code := 0
	var written []string
	for _, f := range j.formats {
		dest := settings.ExportFile(dir, name, f)
		if f == "pdf" {
			dest = settings.ExportFile(dir, settings.PDFName(name, j.sheet()), f)
		}
		tmp := filepath.Join(dir, fmt.Sprintf(".smit-tmp-%d.%s", randSuffix(), f))
		var files []string
		var pics map[string]string // the pictures the file links to
		var err error
		switch ext := settings.PageFiles(f); {
		case ext != "":
			folder := settings.ExportFolder(dir, name, settings.PerImage(f, s.o.perImage))
			if err = os.MkdirAll(folder, 0o755); err == nil {
				files, err = j.makeTypst(p, f, folder)
			}
			if err == nil && len(files) == 0 {
				err = fmt.Errorf("the %s export wrote no file", f)
			}
			if err == nil {
				err = removeOldPages(folder, settings.PerImage(settings.PageName(name, f), s.o.perImage), ext, len(files))
			}
			if err != nil {
				os.Remove(folder) // fails if not empty
			}
		default: // one file, written under a temporary name and renamed into place
			if settings.TypstFormat(f) {
				_, err = j.makeTypst(p, f, tmp)
			} else {
				pics, err = j.docFormat(p, f, tmp)
			}
			if err == nil {
				if st, serr := os.Stat(tmp); serr != nil || st.Size() == 0 {
					err = fmt.Errorf("the %s export wrote no file", f)
				} else {
					err = os.Rename(tmp, dest)
				}
			}
			files = []string{dest}
			if err == nil && j.linksPictures(f) {
				folder := settings.ExportFolder(dir, name, picturesDir)
				if err = placePictures(folder, filepath.Join(dir, name), pics); err == nil && len(pics) > 0 && !slices.Contains(written, folder) {
					files = append(files, folder)
				}
			}
		}
		if err != nil {
			os.Remove(tmp)
			var ee *exitErr
			if errors.As(err, &ee) {
				fail(s.c, ee)
			} else {
				s.c.Errf("export %s: %v", f, err)
			}
			code = 1
			continue
		}
		for _, w := range files {
			written = append(written, w)
			if !s.quiet {
				s.c.Outf("%s", w)
			}
		}
	}
	if len(written) == 0 && newDir {
		os.Remove(dir) // fails if not empty; a failed run leaves no export-shaped folder
	}
	if s.o.preview && len(written) > 0 {
		s.open(j.formats[0], written[0])
	}
	return code
}

// removeOldPages deletes the pages after the last one, which a longer export of the same version left in
// its folder. Only a file with the name of a page goes.
func removeOldPages(folder, name, format string, pages int) error {
	ents, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	for _, e := range ents {
		mid, isPage := strings.CutPrefix(e.Name(), name+"-")
		mid, ending := strings.CutSuffix(mid, "."+format)
		n, err := strconv.Atoi(mid)
		if !isPage || !ending || err != nil || mid != strconv.Itoa(n) || n <= pages || e.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(folder, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// placePictures puts the pictures, given as name to file, in the folder that the md, adoc and html
// files of the version share. base is those files without their endings. A picture already there
// goes only when none of them links to it, so making one format never breaks another.
func placePictures(folder, base string, pics map[string]string) error {
	if len(pics) > 0 {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return err
		}
	}
	for name, file := range pics {
		tmp := filepath.Join(folder, fsutil.TmpName(""))
		err := fsutil.CopyFile(file, tmp)
		if err == nil {
			err = os.Rename(tmp, filepath.Join(folder, name))
		}
		if err != nil {
			os.Remove(tmp)
			return err
		}
	}
	var linking []string
	for _, f := range []string{"md", "adoc", "html"} {
		if b, err := os.ReadFile(base + "." + f); err == nil {
			linking = append(linking, string(b))
		}
	}
	ents, _ := os.ReadDir(folder)
	for _, e := range ents {
		if _, now := pics[e.Name()]; now || e.IsDir() {
			continue
		}
		link := filepath.Base(folder) + "/"
		if !slices.ContainsFunc(linking, func(text string) bool {
			return strings.Contains(text, link+e.Name()) || strings.Contains(text, link+url.PathEscape(e.Name()))
		}) {
			if err := os.Remove(filepath.Join(folder, e.Name())); err != nil {
				return err
			}
		}
	}
	os.Remove(folder) // fails if not empty
	return nil
}

func (s *session) resolve(doc, version string) (*settings.Resolved, error) {
	assetsDir, _ := s.home.FindItem("assets")
	return settings.Resolve(s.ws, doc, version, s.builtIn, s.user, s.userFs, assetsDir, s.c.HomeDir)
}

func (s *session) firstFormat(doc, version string) string {
	res, err := s.resolve(doc, version)
	if err != nil {
		return ""
	}
	if n := res.Settings.FormatNames(); len(n) > 0 {
		return n[0]
	}
	return ""
}

// open opens a file as the open command does. If that fails it warns on stderr; the export worked,
// so the exit code stays 0.
func (s *session) open(format, path string) {
	command := openCommand(format, path, s.user, s.c)
	if err := startApp(command, s.c.Env); err != nil {
		s.c.Errf("warning: this did not open the file (%v): %s", err, command)
	}
}
