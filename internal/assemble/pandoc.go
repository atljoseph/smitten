package assemble

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

// Manuscript is the entry file of a version.
const Manuscript = "manuscript.typ"

// Input is what Prepare needs.
type Input struct {
	Res    *settings.Resolved
	Pandoc string   // full path
	Env    []string // handed to every program started
	Work   string   // an existing temporary folder
	// MarkOutline replaces the first #outline(...) call by a paragraph of OutlineMark in the read,
	// so the html export can put its contents list exactly there. It also gathers each box with words
	// placed on a picture into a Div of class WordsOnPicture.
	MarkOutline bool
}

// OutlineMark is the text of the paragraph that stands for the author's #outline(...) call in the
// read of an html export.
const OutlineMark = "SMITTENOUTLINEMARK"

var outlineCall = regexp.MustCompile(`#outline\(`)

// OutlineCall finds the first #outline( call of the source: start is where it begins, args where
// its arguments begin, end the index after its closing parenthesis (-1 when it never closes).
// ok is false for a source without the call; one in a comment or a code sample is none.
func OutlineCall(src string) (start, args, end int, ok bool) {
	src = maskText(src)
	loc := outlineCall.FindStringIndex(src)
	if loc == nil {
		return 0, 0, 0, false
	}
	return loc[0], loc[1], closing(src, loc[1]), true
}

// closing is the index after the parenthesis that ends the arguments starting at i, -1 for none.
func closing(src string, i int) int {
	depth := 0
	for ; i < len(src); i++ {
		switch src[i] {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return i + 1
			}
			depth--
		}
	}
	return -1
}

var (
	headingCall = regexp.MustCompile(`(?:^|[^\w.-])heading\(`)
	notOutlined = regexp.MustCompile(`\boutlined:\s*false\b`)
)

// unlistedMark stands at the start of a heading the author keeps out of the contents. It is a
// private-use character, so no text holds it.
const unlistedMark = "\uE0F7"

// anyMark is each mark put in for the read, with the number of a box.
var anyMark = regexp.MustCompile(drawnStart + `\d*|` + drawnEnd + "|" + unlistedMark)

// markUnlisted puts unlistedMark in every heading(..., outlined: false)[...], since Pandoc's Typst
// reader drops the argument. takeUnlisted turns it into a class.
func markUnlisted(src string) string {
	var b strings.Builder
	at := 0
	code := maskText(src)
	for _, loc := range headingCall.FindAllStringIndex(code, -1) {
		end := closing(code, loc[1])
		if end < 0 || end >= len(code) || code[end] != '[' || !notOutlined.MatchString(code[loc[1]:end]) {
			continue
		}
		b.WriteString(src[at:end+1] + unlistedMark)
		at = end + 1
	}
	return b.String() + src[at:]
}

// takeUnlisted gives each marked heading the classes by which Pandoc leaves it out of a contents
// list, and takes any mark that is left out of all text.
func takeUnlisted(doc any) {
	rules.Walk(doc, func(m map[string]any) {
		c, _ := m["c"].([]any)
		if m["t"] != "Header" || len(c) != 3 {
			return
		}
		attr, _ := c[1].([]any)
		inl, _ := c[2].([]any)
		if len(attr) != 3 || len(inl) == 0 {
			return
		}
		first, _ := inl[0].(map[string]any)
		text, _ := first["c"].(string)
		if !strings.HasPrefix(text, unlistedMark) {
			return
		}
		classes, _ := attr[1].([]any)
		attr[1] = append(classes, "unnumbered", "unlisted")
		if text == unlistedMark {
			c[2] = inl[1:]
		}
	})
	var clean func(any) any
	clean = func(v any) any {
		switch t := v.(type) {
		case string:
			return anyMark.ReplaceAllString(t, "")
		case []any:
			for i := range t {
				t[i] = clean(t[i])
			}
		case map[string]any:
			for k := range t {
				t[k] = clean(t[k])
			}
		}
		return v
	}
	clean(doc)
}

// markOutline replaces the first #outline(...) call by a paragraph of its own holding OutlineMark.
func markOutline(src string) string {
	start, _, end, ok := OutlineCall(src)
	if !ok || end < 0 {
		return src
	}
	return src[:start] + "\n\n" + OutlineMark + "\n\n" + src[end:]
}

// Prepared is the shared start of vet and of every export.
type Prepared struct {
	Text     string // the manuscript with every include joined in: what the reviewers read
	Hash     string // sha256 of the flat file Pandoc read (the lib and Text), hex
	Doc      any    // Pandoc JSON as plain maps and lists
	Images   []rules.ImageRef
	Files    []string // the manuscript and every file it includes, absolute
	Findings []rules.Finding
}

// Scan is the part of Prepare that needs no program: it joins the includes (a missing file, a
// loop, a bad include and unsafe code are findings), and resolves the source of every pic()
// call through the aliases (undeclared-asset and broken-link). The PDF and image exports run it
// alone; the result has no Doc and no Hash.
func Scan(r *settings.Resolved) *Prepared {
	label := func(abs string) string {
		rel, err := filepath.Rel(r.VersionDir, abs)
		if err != nil {
			return filepath.ToSlash(abs)
		}
		return filepath.ToSlash(rel)
	}
	p := &Prepared{}
	usedLinks := map[string]bool{}
	p.Text, p.Findings, p.Files = AssembleFiles(filepath.Join(r.VersionDir, Manuscript), label)
	for _, f := range p.Files {
		text, err := ReadText(f)
		if err != nil {
			continue
		}
		_, bad := QRSources(text)
		for _, n := range bad {
			p.Findings = append(p.Findings, rules.Finding{Rule: rules.BadOption, File: label(f),
				Message: fmt.Sprintf("line %d: qr() takes the link as a plain string, qr(\"https://...\") or pic(\"qr:https://...\"); smitten draws the code from the text it can read, so a variable or a computed link cannot be used", n)})
		}
		for _, u := range LinkUses(text) {
			usedLinks[u.Name] = true
			if _, ok := r.Settings.Links[u.Name]; !ok {
				p.Findings = append(p.Findings, rules.Finding{Rule: rules.UnknownLink, File: label(f),
					Message: fmt.Sprintf("line %d: the link %q is not a name in links of manuscript.smit.json", u.Line, u.Name)})
			}
		}
		for _, src := range PicSources(text) {
			abs, st := settings.FindImage(src, r.Aliases)
			p.Images = append(p.Images, rules.ImageRef{Src: src, Abs: abs, Status: st, File: label(f)})
		}
	}
	p.Findings = append(p.Findings, rules.CheckImages(p.Images)...)
	if !rules.HasErrors(p.Findings) && onlyHeadings(p.Text) {
		p.Findings = append(p.Findings, rules.Finding{Rule: rules.EmptyDoc, File: Manuscript, Message: "the doc holds only headings, no text" + broughtIn(r.VersionDir)})
	}
	names := make([]string, 0, len(r.Settings.Links))
	for n := range r.Settings.Links {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if !usedLinks[n] {
			p.Findings = append(p.Findings, rules.Finding{Rule: rules.UnusedLink, File: "manuscript.smit.json",
				Message: fmt.Sprintf("the link %q in links is not used by any #go, #qr or #pic(\"qr:...\")", n)})
		}
	}
	return p
}

// coverCalls is what Pandoc and vet's glyph check take and show nothing for: the cover marks, and a QR
// code's margin. They are not in Lib, whose text is in Prepared.Hash: there they would make every review saved before them look old.
const coverCalls = "#let cover(side) = []\n#let inner-cover(side) = []\n#let inner-cover-opposite(side) = []\n" +
	"#let smitten-qr-call = qr\n#let qr(url, margin: auto, ..args) = smitten-qr-call(url, ..args)\n" +
	"#let smitten-pic-call = pic\n#let pic(src, margin: auto, ..args) = smitten-pic-call(src, ..args)\n"

// Prepare runs, in order: Scan; the flat file (the lib text, then the manuscript with its
// includes joined); one Pandoc read of it to JSON under --sandbox (a failure is pandoc-read);
// then the link check on the JSON. Findings from Scan stop the run before Pandoc starts.
func Prepare(in Input) (*Prepared, error) {
	r := in.Res
	p := Scan(r)
	if rules.HasErrors(p.Findings) {
		return p, nil
	}
	qrs := QRURLs(p.Text, r.Settings.Links)
	text := p.Text
	if in.MarkOutline {
		text = markDrawn(markOutline(text))
	}
	lib := Lib(ImageFiles(r.Aliases), qrs, r.Settings.Links, qrSizeOf(r), imageWidthOf(r), captionsOf(r), false) + "\n"
	p.Hash = Hash(lib + text) // of the author's own text, so the marks never make a review look old
	doc, f := PandocRead(in.Pandoc, in.Env, in.Work, lib+coverCalls+markUnlisted(text))
	if f != nil {
		if text != p.Text { // the marks move the lines, so read it once more without them to learn which line it is
			if _, plain := PandocRead(in.Pandoc, in.Env, in.Work, lib+coverCalls+p.Text); plain != nil {
				f = plain
			}
		}
		p.Findings = append(p.Findings, asWritten(*f, r.VersionDir, strings.Count(lib+coverCalls, "\n")))
		return p, nil
	}
	if in.MarkOutline {
		doc = takeDrawn(doc)
	}
	takeUnlisted(doc)
	p.Doc = doc
	p.Findings = append(p.Findings, rules.CheckLinks(doc, Manuscript)...)
	rules.Sort(p.Findings)
	return p, nil
}

var flatPlace = regexp.MustCompile(`"flat\.typ" \(line (\d+), column (\d+)\)`)

// asWritten gives a pandoc-read finding the file and the line the author wrote: Pandoc names a place in the
// flat file, which is above lines of smitten's own and then the joined text. A place it cannot find stays as it is.
func asWritten(f rules.Finding, versionDir string, above int) rules.Finding {
	m := flatPlace.FindStringSubmatch(f.Message)
	if m == nil {
		return f
	}
	n, _ := strconv.Atoi(m[1])
	lines, _, _ := AssembleLines(filepath.Join(versionDir, Manuscript), filepath.Base)
	i := n - above - 1
	if i < 0 || i >= len(lines) || lines[i].File == "" {
		return f
	}
	rel, err := filepath.Rel(versionDir, lines[i].File)
	if err != nil {
		return f
	}
	f.File = filepath.ToSlash(rel)
	f.Message = strings.Replace(f.Message, m[0], fmt.Sprintf("line %d, column %s", lines[i].N, m[2]), 1)
	return f
}

// PandocRead reads the flat Typst file once, into Pandoc JSON.
func PandocRead(pandoc string, env []string, work, flat string) (any, *rules.Finding) {
	in := filepath.Join(work, "flat.typ")
	if err := os.WriteFile(in, []byte(flat), 0o644); err != nil {
		return nil, &rules.Finding{Rule: rules.PandocRead, File: Manuscript, Message: err.Error()}
	}
	out, errb, err := tools.Run(pandoc, []string{"--sandbox", "--from", "typst", "--to", "json", "flat.typ"}, work, env, nil)
	if err != nil {
		return nil, &rules.Finding{Rule: rules.PandocRead, File: Manuscript,
			Message: strings.TrimSpace(fmt.Sprintf("Pandoc could not read it: %v: %s", err, errb))}
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return nil, &rules.Finding{Rule: rules.PandocRead, File: Manuscript, Message: "Pandoc's JSON did not parse: " + err.Error()}
	}
	return doc, nil
}

// Marshal writes Pandoc JSON without escaping < > &.
func Marshal(doc any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Reload returns a deep copy of the JSON, so a caller can edit it and leave the read alone.
func Reload(doc any) (any, error) {
	b, err := Marshal(doc)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var cp any
	return cp, dec.Decode(&cp)
}
