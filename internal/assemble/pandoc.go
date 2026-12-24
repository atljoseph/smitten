package assemble

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"docsmith/internal/rules"
	"docsmith/internal/settings"
	"docsmith/internal/tools"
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
	// so the html export can put its contents list exactly there.
	MarkOutline bool
}

// OutlineMark is the text of the paragraph that stands for the author's #outline(...) call in the
// read of an html export.
const OutlineMark = "DOCSMITHOUTLINEMARK"

var outlineCall = regexp.MustCompile(`#outline\(`)

// OutlineCall finds the first #outline( call of the source: start is where it begins, args where
// its arguments begin, end the index after its closing parenthesis (-1 when it never closes).
// ok is false for a source without the call.
func OutlineCall(src string) (start, args, end int, ok bool) {
	loc := outlineCall.FindStringIndex(src)
	if loc == nil {
		return 0, 0, 0, false
	}
	depth := 0
	for i := loc[1]; i < len(src); i++ {
		switch src[i] {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return loc[0], loc[1], i + 1, true
			}
			depth--
		}
	}
	return loc[0], loc[1], -1, true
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
				Message: fmt.Sprintf("line %d: qr() takes the link as a plain string, qr(\"https://...\") or pic(\"qr:https://...\"); docsmith draws the code from the text it can read, so a variable or a computed link cannot be used", n)})
		}
		for _, u := range LinkUses(text) {
			usedLinks[u.Name] = true
			if _, ok := r.Settings.Links[u.Name]; !ok {
				p.Findings = append(p.Findings, rules.Finding{Rule: rules.UnknownLink, File: label(f),
					Message: fmt.Sprintf("line %d: the link %q is not a name in links of manuscript.smith.json", u.Line, u.Name)})
			}
		}
		for _, src := range PicSources(text) {
			abs, st := settings.FindImage(src, r.Aliases)
			p.Images = append(p.Images, rules.ImageRef{Src: src, Abs: abs, Status: st, File: label(f)})
		}
	}
	p.Findings = append(p.Findings, rules.CheckImages(p.Images)...)
	names := make([]string, 0, len(r.Settings.Links))
	for n := range r.Settings.Links {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if !usedLinks[n] {
			p.Findings = append(p.Findings, rules.Finding{Rule: rules.UnusedLink, File: "manuscript.smith.json",
				Message: fmt.Sprintf("the link %q in links is not used by any #go, #qr or #pic(\"qr:...\")", n)})
		}
	}
	return p
}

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
		text = markOutline(text)
	}
	flat := Lib(ImageFiles(r.Aliases), qrs, r.Settings.Links, qrSizeOf(r), imageWidthOf(r), captionsOf(r), false) + "\n" + text
	p.Hash = Hash(flat)
	doc, f := PandocRead(in.Pandoc, in.Env, in.Work, flat)
	if f != nil {
		p.Findings = append(p.Findings, *f)
		return p, nil
	}
	p.Doc = doc
	p.Findings = append(p.Findings, rules.CheckLinks(doc, Manuscript)...)
	rules.Sort(p.Findings)
	return p, nil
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
