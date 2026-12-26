package export

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/assetmeta"
	"smitten/internal/cli"
	"smitten/internal/intake"
	"smitten/internal/pool"
	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// exitErr stops a command with an exit code. Code 2 is "could not run"; code 1 is "the
// content has errors", and then findings holds the error lines to print.
type exitErr struct {
	code     int
	msg      string
	findings []rules.Finding
}

func (e *exitErr) Error() string { return e.msg }

func could(format string, a ...any) *exitErr {
	return &exitErr{code: 2, msg: fmt.Sprintf(format, a...)}
}

type options struct {
	workspace, config, format, out string
	preview                        bool
	allVersions                    bool // every version of the doc, not the current one
	watch                          bool // keep running and rerun the export when the doc's files change
	markBreaks                     bool // html only, set inside the program: draw each page break as a labeled divider
	live                           bool // the preview command: it makes the format asked for whatever formats the doc lists
}

// session is what every doc of one run shares.
type session struct {
	c       cli.IO
	o       options
	builtIn *settings.Layer
	user    *settings.Layer
	userFs  []rules.Finding
	ws      string
	home    tools.Home

	warnedEpoch bool
	quiet       bool    // exportDoc prints no file path: the watch prints one line per rebuild
	last        rebuilt // what the newest exportDoc ran
}

// rebuilt names one export: the doc, its version and the formats it made.
type rebuilt struct {
	doc, version string
	formats      []string
}

func newSession(c cli.IO, o options) (*session, *exitErr) {
	s := &session{c: c, o: o, home: tools.Home{Env: c.Env, Executable: c.Executable}}
	cfg, err := settings.UserConfigPath(o.config, c.HomeDir, c.WorkDir, c.ConfigDir)
	if err != nil {
		return nil, could("cannot find the user's config folder: %v", err)
	}
	s.home.Fonts = tools.UserFonts(cfg)
	var fs []rules.Finding
	s.builtIn, fs = settings.LoadBuiltIn()
	if rules.HasErrors(fs) {
		return nil, &exitErr{code: 1, findings: fs, msg: "the built-in.smit.json has errors"}
	}
	s.user, s.userFs = settings.LoadUser(cfg)
	cwd := c.WorkDir
	if cwd == "" {
		return nil, could("cannot read the current folder")
	}
	s.ws, err = settings.FindWorkspace(o.workspace, s.user, cwd, c.HomeDir)
	if err != nil {
		return nil, could("%v", err)
	}
	return s, nil
}

// tmpParent is the operating system's temp folder, read from the run's own environment.
func (s *session) tmpParent() string {
	for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
		if v := s.c.Getenv(k); v != "" {
			return v
		}
	}
	return s.c.TempDir
}

// job is one doc version made ready: settings resolved, programs and theme found, rules that
// read only files and settings passed.
type job struct {
	s        *session
	res      *settings.Resolved
	formats  []string
	pandoc   string
	typst    string
	themeDir string
	fontDirs []string
	work     string
	drawn    map[string][]drawing // the drawings of words on a picture, by ending; see drawings
}

func (j *job) close() {
	if j.work != "" {
		os.RemoveAll(j.work)
	}
}

// job resolves a doc and checks everything that can stop the run before a program starts, in the
// order the plan sets: programs first (so a machine with neither gets the missing-program
// message even when SMITTEN_HOME holds no themes), then the themes folder, then the rules.
func (s *session) job(doc, version string, wantFormat string) (*job, *exitErr) {
	// A missing assets folder is deliberate: settings.Resolve takes an empty assetsDir.
	assetsDir, _ := s.home.FindItem("assets")
	res, err := settings.Resolve(s.ws, doc, version, s.builtIn, s.user, s.userFs, assetsDir, s.c.HomeDir)
	if err != nil {
		return nil, could("%v", err)
	}
	if res.Version == "" {
		fs := append([]rules.Finding{}, res.Findings...)
		rules.Sort(fs)
		return nil, &exitErr{code: 1, findings: fs, msg: "the doc has errors"}
	}
	j := &job{s: s, res: res}
	var extra []rules.Finding
	all := res.Settings.FormatNames()
	switch {
	case wantFormat != "":
		found := false
		for _, f := range all {
			// png is made from the same source as pdf, so a doc that exports pdf can be asked for png pages
			if f == wantFormat || (wantFormat == "png" && f == "pdf") {
				found = true
			}
		}
		if !found {
			extra = append(extra, rules.Finding{Rule: rules.BadOption, File: "manuscript.smit.json",
				Message: fmt.Sprintf("this doc does not export %s; it exports: %s", wantFormat, strings.Join(all, ", "))})
		} else {
			j.formats = []string{wantFormat}
		}
		if s.o.live { // the preview command makes the format asked for whatever the doc lists
			j.formats, extra = []string{wantFormat}, nil
		}
	default:
		j.formats = all
		if len(all) == 0 {
			extra = append(extra, rules.Finding{Rule: rules.BadOption, File: "manuscript.smit.json",
				Message: "this doc exports no format: formats is empty at every level"})
		}
	}
	// the rules that read only files and settings, for what this version uses
	label := func(abs string) string {
		rel, err := filepath.Rel(res.VersionDir, abs)
		if err != nil {
			return filepath.ToSlash(abs)
		}
		return filepath.ToSlash(rel)
	}
	ms := res.Layers.Manuscript
	extra = append(extra, pool.CheckUsed(s.ws, res.Doc, label, ms.Reviewers)...)
	_, ifs := intake.Load(filepath.Join(res.VersionDir, intake.File), intake.File)
	extra = append(extra, ifs...)
	_, afs := assetmeta.Load(filepath.Join(res.VersionDir, "assets", assetmeta.File), "assets/"+assetmeta.File)
	extra = append(extra, afs...)
	// programs
	for _, f := range j.formats {
		if typstFormat(f) {
			if j.typst == "" {
				ti := tools.Inspect(s.home, "typst")
				if msg := ti.Problem(); msg != "" {
					return nil, could("%s", msg)
				}
				j.typst = ti.Path
			}
		} else if j.pandoc == "" {
			pi := tools.Inspect(s.home, "pandoc")
			if msg := pi.Problem(); msg != "" {
				return nil, could("%s", msg)
			}
			j.pandoc = pi.Path
		}
	}
	// themes
	themes, looked := s.home.FindItem("themes")
	if themes == "" {
		return nil, could("the themes folder was not found. Looked in: %s. Set SMITTEN_HOME to a folder that holds themes/, fonts/ and assets/, or use a dev build.", strings.Join(looked, "; "))
	}
	var themeFindings []rules.Finding
	j.themeDir, _, themeFindings = settings.CheckTheme(s.ws, themes, res.Settings.Theme, j.formats)
	extra = append(extra, themeFindings...)
	j.fontDirs = s.home.FontDirs(s.ws)
	j.themeDir = absPath(j.themeDir)
	j.pandoc, j.typst = absPath(j.pandoc), absPath(j.typst)
	findings := append(append([]rules.Finding{}, res.Findings...), extra...)
	if rules.HasErrors(findings) {
		rules.Sort(findings)
		return nil, &exitErr{code: 1, findings: findings, msg: "the doc has errors"}
	}
	return j, nil
}

// typstFormat reports whether Typst makes the format; Pandoc makes the others.
func typstFormat(f string) bool { return f == "pdf" || f == "png" || f == "svg" }

// needsPandoc reports whether any format of the job is written by Pandoc.
func (j *job) needsPandoc() bool {
	for _, f := range j.formats {
		if !typstFormat(f) {
			return true
		}
	}
	return false
}

// prepare makes the work folder and scans the manuscript; the sandboxed Pandoc read runs only
// when a format is written by Pandoc.
func (j *job) prepare() (*assemble.Prepared, *exitErr) {
	work, err := os.MkdirTemp(j.s.tmpParent(), "smitten-work-")
	if err != nil {
		return nil, could("cannot make a temporary folder: %v", err)
	}
	j.work = work
	p := assemble.Scan(j.res)
	if j.needsPandoc() && !rules.HasErrors(p.Findings) {
		var err error
		if p, err = assemble.Prepare(assemble.Input{Res: j.res, Pandoc: j.pandoc, Env: j.s.c.Env, Work: work, MarkOutline: true}); err != nil {
			return nil, could("%v", err)
		}
	}
	// the assets.smit.json beside each image this manuscript uses, besides its own assets/
	seen := map[string]bool{filepath.Join(j.res.VersionDir, "assets"): true}
	for _, im := range p.Images {
		if im.Status != rules.ImageOK {
			continue
		}
		dir := filepath.Dir(im.Abs)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		rel, rerr := filepath.Rel(j.res.VersionDir, dir)
		if rerr != nil {
			rel = dir
		}
		_, fs := assetmeta.Load(filepath.Join(dir, assetmeta.File), filepath.ToSlash(filepath.Join(rel, assetmeta.File)))
		p.Findings = append(p.Findings, fs...)
	}
	if rules.HasErrors(p.Findings) {
		rules.Sort(p.Findings)
		return nil, &exitErr{code: 1, findings: p.Findings, msg: "the doc has errors"}
	}
	return p, nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// absPath makes p absolute so Pandoc, which runs from the work folder, finds it.
func absPath(p string) string {
	if p == "" {
		return ""
	}
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}
