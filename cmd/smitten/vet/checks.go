package vet

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/assetmeta"
	"smitten/internal/names"
	"smitten/internal/pdf"
	"smitten/internal/pool"
	"smitten/internal/proofread"
	"smitten/internal/qr"
	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/starters"
)

// vetter holds what the checks share.
type vetter struct {
	res        *settings.Resolved
	ws         string
	p          *assemble.Prepared
	themes     string
	home       string
	env        []string
	noFeedback bool
	only       string
	disp       string // the disposition of every reader this run; "" leaves it to the files and the settings
	typst      string // full path; empty when Typst is missing or too old
	typstMsg   string // why typst is empty
	fontDirs   []string
	work       string          // an existing temporary folder
	fatal      string          // set when a check needs a program that is missing
	extra      []rules.Finding // findings raised while composing prompts

	matches   []match
	reviewers map[string]*pool.Reviewer
	dirs      settings.Dirs
	revNames  map[string]bool   // every role name whose type is reviewer, loaded or not
	roleTypes map[string]string // every role name, the type its file says; empty when it does not read
}

// label names a file the way findings do: relative to the version folder, forward slashes.
func (v *vetter) label(abs string) string {
	rel, err := filepath.Rel(v.res.VersionDir, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return filepath.ToSlash(rel)
}

func (v *vetter) hasReviewerFile(name string) bool { return v.revNames[v.rev(name)] }

// rev is the key of a role name in roleTypes, revNames and reviewers: the name itself when a file
// or a built-in has it, else what an old built-in name (fact-check) stands for.
func (v *vetter) rev(name string) string {
	if _, ok := v.roleTypes[name]; ok {
		return name
	}
	return names.Current(names.KindRoles, name)
}

// theme gives unknown-theme (the folder is missing, or lacks the file for a format the doc
// exports) and, for a workspace theme, unsafe-code in its template.typ.
func (v *vetter) theme() []rules.Finding {
	_, _, fs := settings.CheckTheme(v.ws, v.themes, v.res.Settings.Theme, v.res.Settings.FormatNames())
	return fs
}

// themeDir is the folder of the theme the version uses.
func (v *vetter) themeDir() string {
	dir, _ := settings.ThemeDir(v.ws, v.themes, v.res.Settings.Theme)
	return dir
}

// checkPool checks the doc's and the workspace's roles — reviewers, proofreaders and iterators alike, one folder
// (known fields, the type each file says, reviewer names that exist, references) and the names the
// manuscript uses. A name is a file in the doc or the workspace, or a built-in; the closest one
// wins. A manuscript name whose role's type does not fit its use is an error.
func (v *vetter) checkPool() []rules.Finding {
	var out []rules.Finding
	v.reviewers = map[string]*pool.Reviewer{}
	v.revNames = map[string]bool{}
	v.roleTypes = map[string]string{}
	labels := map[string]string{} // the label of each reviewer file
	// each role, the closest file: the doc's, the workspace's, then the built-in
	for _, n := range pool.Names(v.ws, v.res.Doc, starters.Roles) {
		it, err := pool.Read(v.ws, v.res.Doc, starters.Roles, n)
		label := it.Label(v.label)
		if err != nil {
			out = append(out, rules.Finding{Rule: rules.BadJSON, File: label, Message: err.Error()})
			v.roleTypes[n] = ""
			continue
		}
		data := it.Data
		m, fs := pool.ParseMeta(data, label)
		out = append(out, fs...)
		v.roleTypes[n] = m.Type
		switch m.Type {
		case pool.TypeReviewer:
			v.revNames[n] = true
			r, fs := pool.ParseReviewer(data, label, n)
			out = append(out, fs...)
			if r == nil {
				continue
			}
			v.reviewers[n] = r
			labels[n] = label
			out = append(out, pool.CheckReferences(v.ws, r, label)...)
		case pool.TypeProofreader:
			_, fs := proofread.Parse(data, label, n)
			out = append(out, fs...)
		case pool.TypeIterator:
			_, fs := pool.ParseIterator(data, label, n)
			out = append(out, fs...)
		}
	}
	for _, n := range sortedKeys(v.reviewers) {
		if v.reviewers[n].Composite() {
			_, fs := pool.Expand(n, v.lookup)
			for _, f := range fs {
				f.File = labels[n]
				out = append(out, f)
			}
		}
	}
	ms := v.res.Layers.Manuscript
	for _, r := range ms.Reviewers {
		k := v.rev(r)
		if t, ok := v.roleTypes[k]; ok {
			if pool.ValidType(t) && t != pool.TypeReviewer {
				out = append(out, rules.Finding{Rule: rules.UnknownReviewer, File: "manuscript.smit.json", Message: fmt.Sprintf("the manuscript names the reviewer %q, which is a %s role, not a reviewer", r, t)})
			}
			continue
		}
		out = append(out, rules.Finding{Rule: rules.UnknownReviewer, File: "manuscript.smit.json", Message: fmt.Sprintf("the manuscript names the reviewer %q, which is neither a file in the doc's %s/ or the workspace's %s/ nor a built-in reviewer", r, settings.DocRoles, v.dirs.Roles)})
	}
	for _, kind := range sortedKeys(ms.Proofreaders) {
		n := ms.Proofreaders[kind]
		if !proofread.ValidKind(kind) {
			out = append(out, rules.Finding{Rule: rules.BadOption, File: "manuscript.smit.json", Message: fmt.Sprintf("proofreaders names %q, which is not a kind of run; use %s", kind, strings.Join(proofread.Kinds, ", "))})
			continue
		}
		k := v.rev(n)
		if t, ok := v.roleTypes[k]; ok {
			if pool.ValidType(t) && t != pool.TypeProofreader {
				out = append(out, rules.Finding{Rule: rules.BadOption, File: "manuscript.smit.json", Message: fmt.Sprintf("proofreaders names %q for %s, which is a %s role, not a proofreader", n, kind, t)})
			}
			continue
		}
		out = append(out, rules.Finding{Rule: rules.BadOption, File: "manuscript.smit.json", Message: fmt.Sprintf("proofreaders names %q for %s, which is neither a file in the doc's %s/ or the workspace's %s/ nor a built-in proofreader", n, kind, settings.DocRoles, v.dirs.Roles)})
	}
	return append(out, v.checkIterator()...)
}

// checkIterator checks the iterator the settings name: an iterator role in the doc or the
// workspace, or a built-in. The finding names the file of the level that sets it.
func (v *vetter) checkIterator() []rules.Finding {
	n := v.res.Settings.Iterator
	if n == "" {
		return nil
	}
	file := ""
	for _, l := range []*settings.Layer{v.res.Layers.Workspace, v.res.Layers.Doc, v.res.Layers.Manuscript} {
		if l != nil && l.Iterator != nil {
			file = l.Label
		}
	}
	t, ok := v.roleTypes[n]
	switch {
	case !ok:
		return []rules.Finding{{Rule: rules.BadOption, File: file, Message: fmt.Sprintf("iterator names %q, which is neither a file in the doc's %s/ or the workspace's %s/ nor a built-in iterator", n, settings.DocRoles, v.dirs.Roles)}}
	case pool.ValidType(t) && t != pool.TypeIterator:
		return []rules.Finding{{Rule: rules.BadOption, File: file, Message: fmt.Sprintf("iterator names %q, which is a %s role, not an iterator", n, t)}}
	}
	return nil
}

// checkGlyphs gives missing-glyph: Typst compiles the same stage with its PDF/A check on, and
// every character no font can draw is a warning naming the file, line and character. A document
// Typst cannot compile in this check is a typst-error that says so, never a silent pass.
func (v *vetter) checkGlyphs() []rules.Finding {
	themeDir := v.themeDir()
	if v.typst == "" || v.p.Doc == nil {
		return nil
	}
	if _, err := os.Stat(filepath.Join(themeDir, "template.typ")); err != nil {
		return nil
	}
	l := v.res.Layers
	conf := map[string]any{"title": l.Manuscript.Title, "version": v.res.Version}
	paper, file := pdfPaper(l.Manuscript, l.Doc, l.Workspace, l.User, l.BuiltIn)
	if paper != "" {
		conf["paper"] = paper
	}
	out, err := assemble.MissingGlyphs(v.typst, v.env, v.fontDirs, v.glyphDir(), v.res, v.p.Files, themeDir, conf)
	if err != nil && paper != "" && strings.Contains(err.Error(), `expected "a0"`) { // Typst answers a paper it does not know with every name it does
		return []rules.Finding{{Rule: rules.BadOption, File: file,
			Message: fmt.Sprintf("formats.pdf.papersize is %q, which is not a paper Typst has; write one it has, such as us-letter, us-digest, a4 or a5", paper)}}
	}
	if err != nil {
		return []rules.Finding{{Rule: rules.TypstError, File: assemble.Manuscript, Message: "the glyph check could not compile the document: " + err.Error()}}
	}
	return out
}

func (v *vetter) glyphDir() string { return filepath.Join(v.work, "stage-glyphs") }

// pdfPaper is the papersize of the pdf and the file that sets it. The layers come most local first, and the
// first that names the pdf sets all its options. Both are "" when it sets no papersize.
func pdfPaper(layers ...*settings.Layer) (paper, file string) {
	for _, l := range layers {
		if l == nil {
			continue
		}
		if options, ok := l.Formats["pdf"]; ok {
			if paper, _ = options["papersize"].(string); paper != "" {
				file = l.Label
			}
			return paper, file
		}
	}
	return "", ""
}

// checkPaper gives unused-papersize: the version or its doc sets a papersize, and no page of the PDF the
// glyph check made is that size, on its side or not. A papersize the workspace sets is for all its docs, so
// one doc with a page of its own is no mistake.
func (v *vetter) checkPaper() []rules.Finding {
	paper, file := pdfPaper(v.res.Layers.Manuscript, v.res.Layers.Doc)
	want, known := settings.Sheets[paper]
	if !known {
		return nil
	}
	d, err := pdf.Open(filepath.Join(v.glyphDir(), assemble.GlyphPDF))
	if err != nil { // no PDF: the glyph check has said why, or Typst is missing
		return nil
	}
	defer d.Close()
	sizes := d.Sizes()
	if len(sizes) == 0 {
		return nil
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1 }
	for _, s := range sizes {
		if near(s[0], want[0]) && near(s[1], want[1]) || near(s[0], want[1]) && near(s[1], want[0]) {
			return nil
		}
	}
	return []rules.Finding{{Rule: rules.UnusedPapersize, File: file,
		Message: fmt.Sprintf("formats.pdf.papersize is %q, and no page is that size: page 1 is %.4g by %.4g inches. #set page in the doc or the theme %s sets the page, and that wins. Take the papersize out, or change the size there",
			paper, sizes[0][0]/72, sizes[0][1]/72, v.res.Settings.Theme)}}
}

var imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true, ".bmp": true, ".tif": true, ".tiff": true}

type assetEntry = assetmeta.Entry

// entries reads one assets.smit.json. A file that is missing reads as empty.
func (v *vetter) entries(dir string, cache map[string]map[string]assetEntry, out *[]rules.Finding) map[string]assetEntry {
	if m, ok := cache[dir]; ok {
		return m
	}
	path := filepath.Join(dir, assetmeta.File)
	m, fs := assetmeta.Load(path, v.label(path))
	*out = append(*out, fs...)
	cache[dir] = m
	return m
}

// checkFiles gives the file and image checks: dead-file, dead-image, unused-alias,
// missing-asset-entry and open-todo.
func (v *vetter) checkFiles() []rules.Finding {
	var out []rules.Finding
	// open-todo reads every .typ file the manuscript includes
	seen := map[string]bool{}
	for _, f := range v.p.Files {
		if seen[f] {
			continue
		}
		seen[f] = true
		text, err := assemble.ReadText(f)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "TODO:") {
				out = append(out, rules.Finding{Rule: rules.OpenTodo, File: v.label(f), Message: fmt.Sprintf("line %d starts with TODO: and still needs filling in", i+1)})
			}
		}
	}
	if v.p.Doc == nil {
		return out // assembling or reading failed; the checks below would only add false alarms
	}
	// dead-file: files in sections/ that no include names
	secDir := filepath.Join(v.res.VersionDir, "sections")
	_ = filepath.WalkDir(secDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if filepath.Ext(d.Name()) != ".typ" || strings.HasPrefix(d.Name(), ".") || seen[path] {
			return nil
		}
		out = append(out, rules.Finding{Rule: rules.DeadFile, File: v.label(path), Message: "no include names this file"})
		return nil
	})
	// images
	used := map[string]bool{}    // absolute image paths the manuscript uses
	aliases := map[string]bool{} // alias names used
	for _, im := range v.p.Images {
		if im.Status != rules.ImageOK {
			continue
		}
		used[im.Abs] = true
		if a := settings.ImageAlias(im.Src, v.res.Aliases); a != "" {
			aliases[a] = true
		}
	}
	cache := map[string]map[string]assetEntry{}
	own := filepath.Join(v.res.VersionDir, "assets")
	ents := v.entries(own, cache, &out)
	files := map[string]bool{}
	list, _ := os.ReadDir(own)
	sameBytes := map[[sha256.Size]byte][]string{} // the image files of assets/ by the hash of their bytes
	for _, e := range list {
		if e.IsDir() || !imageExt[strings.ToLower(filepath.Ext(e.Name()))] {
			continue
		}
		files[e.Name()] = true
		path := filepath.Join(own, e.Name())
		if b, err := os.ReadFile(path); err == nil {
			h := sha256.Sum256(b)
			sameBytes[h] = append(sameBytes[h], v.label(path))
		}
		if !used[path] {
			out = append(out, rules.Finding{Rule: rules.DeadImage, File: v.label(path), Message: "nothing references this image"})
		}
		if _, ok := ents[e.Name()]; !ok {
			out = append(out, rules.Finding{Rule: rules.MissingAssetEntry, File: v.label(path), Message: "this image has no entry in assets.smit.json"})
		}
	}
	for _, k := range sortedKeys(ents) {
		if !files[k] {
			out = append(out, rules.Finding{Rule: rules.MissingAssetEntry, File: v.label(filepath.Join(own, "assets.smit.json")), Message: fmt.Sprintf("the entry %q has no image in this folder", k)})
		}
	}
	var groups [][]string
	for _, names := range sameBytes {
		if len(names) > 1 {
			sort.Strings(names)
			groups = append(groups, names)
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i][0] < groups[j][0] })
	for _, names := range groups {
		msg := names[0] + " and " + names[1] + " are the same picture: keep one"
		if len(names) > 2 {
			msg = strings.Join(names[1:len(names)-1], ", ") + " and " + names[len(names)-1] + " are the same picture as " + names[0] + ": keep one"
		}
		out = append(out, rules.Finding{Rule: rules.DuplicateAsset, File: names[0], Message: msg})
	}
	var usedList []string
	for p := range used {
		usedList = append(usedList, p)
	}
	sort.Strings(usedList)
	for _, p := range usedList {
		if u := qrOf(p); u != "" {
			out = append(out, rules.Finding{Rule: rules.QRAsPicture, File: v.label(p),
				Message: fmt.Sprintf("%s is a QR code for %s: write #pic(\"qr:%s\") so every export draws it from the link", v.label(p), u, u)})
		}
	}
	for _, p := range usedList {
		dir := filepath.Dir(p)
		if dir == own {
			continue
		}
		if _, ok := v.entries(dir, cache, &out)[filepath.Base(p)]; !ok {
			out = append(out, rules.Finding{Rule: rules.MissingAssetEntry, File: v.label(p), Message: "this image has no entry in the assets.smit.json beside it"})
		}
	}
	// unused-alias: aliases this manuscript or its doc declares that nothing uses
	for _, a := range v.res.Aliases {
		if (a.Level == settings.Manuscript || a.Level == settings.Doc) && a.Name != "local" && !aliases[a.Name] {
			out = append(out, rules.Finding{Rule: rules.UnusedAlias, File: a.File, Message: fmt.Sprintf("no image uses the alias %q", a.Name)})
		}
	}
	return out
}

// qrOf returns the link of the QR code in an image file, or "" when the file is not an image,
// is too big to read, or is not one. A page or a poster with a code on it is a picture. Each file is decoded once: usedList holds each path once.
func qrOf(path string) string {
	const maxBytes, maxPixels = 32 << 20, 50_000_000
	if !imageExt[strings.ToLower(filepath.Ext(path))] {
		return ""
	}
	if st, err := os.Stat(path); err != nil || st.Size() > maxBytes {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	u, _ := qr.DecodeWhole(b, maxPixels)
	return u
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// checkOutDir reports an outDir that is the workspace, srcDir, rolesDir or feedback/, or sits
// inside one of them. --out is checked by export, not here.
func (v *vetter) checkOutDir() []rules.Finding {
	out := settings.AbsFrom(v.home, v.ws, v.res.Settings.OutDir)
	if msg := settings.OutDirProblem(v.ws, out); msg != "" {
		return []rules.Finding{{Rule: rules.BadOption, File: "work.smit.json", Message: "outDir: " + msg}}
	}
	return nil
}

// checkStrayDocs reports a folder with a doc.smit.json at the top of the workspace, outside
// srcDir, where no command lists it.
func (v *vetter) checkStrayDocs() []rules.Finding {
	return strayDocs(v.ws, v.dirs, v.res.VersionDir)
}

// strayDocs is the check behind checkStrayDocs; base is the folder the finding's file is named from.
func strayDocs(ws string, dirs settings.Dirs, base string) []rules.Finding {
	var out []rules.Finding
	for _, d := range settings.StrayDocs(ws) {
		rel, err := filepath.Rel(base, filepath.Join(ws, d, "doc.smit.json"))
		if err != nil {
			rel = filepath.Join(ws, d, "doc.smit.json")
		}
		out = append(out, rules.Finding{Rule: rules.StrayDoc, File: filepath.ToSlash(rel),
			Message: fmt.Sprintf("%s holds a doc.smit.json but sits outside srcDir, so no command lists it; move %s into %s/", d, d, dirs.Src)})
	}
	return out
}
