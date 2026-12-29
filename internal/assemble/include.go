// Package assemble turns a manuscript into what Pandoc reads: it joins the includes, runs
// one Pandoc read to JSON and edits the Image nodes. Export and vet share Prepare.
package assemble

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"smitten/internal/rules"
	"smitten/internal/settings"
)

var (
	includeRe  = regexp.MustCompile(`^#include\s+"([^"]*)"\s*$`)
	fenceOpen  = regexp.MustCompile("^ {0,3}(`{3,})(.*)$")
	picRe      = regexp.MustCompile(`(?:^|[^\w.\-])pic\(\s*"((?:\\.|[^"\\])*)"`)
	qrCallRe   = regexp.MustCompile(`(?:^|[^\w.\-])qr\(`)
	picQRRe    = regexp.MustCompile(`(?:^|[^\w.\-])pic\(\s*"qr:`)
	picQRLitRe = regexp.MustCompile(`^((?:\\.|[^"\\])*)"\s*[,)]`)
	goCallRe   = regexp.MustCompile(`(?:^|[^\w.\-])go\(\s*"((?:\\.|[^"\\])*)"`)
	qrLitRe    = regexp.MustCompile(`^\s*"((?:\\.|[^"\\])*)"\s*[,)]`)
)

// Hash is the sha256 of the assembled text, hex. It is the contextHash vet prints.
func Hash(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])
}

// ReadText reads a file as UTF-8, drops a leading byte-order mark and turns CRLF into LF.
func ReadText(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := strings.TrimPrefix(string(b), "\xef\xbb\xbf")
	return strings.ReplaceAll(s, "\r\n", "\n"), nil
}

type assembler struct {
	label    func(string) string
	root     string // the version folder: no include may leave it
	findings []rules.Finding
	files    []string // every file read, absolute
}

// Assemble joins the manuscript's includes. Outside a raw block, a line that holds
// `#include "relative/path.typ"` alone is replaced by the text of the named file. A missing
// file or a loop is missing-include; any other form of #include, or a path that leaves the
// version folder, is bad-option. Each file read is also checked by rules.CheckUnsafe.
// label turns an absolute path into the name findings use.
func Assemble(entry string, label func(string) string) (string, []rules.Finding) {
	text, fs, _ := AssembleFiles(entry, label)
	return text, fs
}

// AssembleFiles is Assemble that also returns the absolute path of every file it read: the
// manuscript and each included file, in the order read.
func AssembleFiles(entry string, label func(string) string) (string, []rules.Finding, []string) {
	lines, fs, files := AssembleLines(entry, label)
	var b strings.Builder
	for i, l := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(l.Text)
	}
	text := b.String()
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text, fs, files
}

// Line is one line of an assembled text and where it is written: the absolute path of its file and its
// number there. A blank line that joins an include to the text around it has no file.
type Line struct {
	Text, File string
	N          int
}

// AssembleLines is AssembleFiles with the text as lines that know where they come from.
func AssembleLines(entry string, label func(string) string) ([]Line, []rules.Finding, []string) {
	a := &assembler{label: label, root: filepath.Dir(entry)}
	lines := a.expand(entry, nil, 0)
	rules.Sort(a.findings)
	return lines, a.findings, a.files
}

func (a *assembler) add(rule, file, format string, args ...any) {
	a.findings = append(a.findings, rules.Finding{Rule: rule, File: file, Message: fmt.Sprintf(format, args...)})
}

// inside reports whether rel, read from the folder of from, stays in the version folder. An
// absolute path, a backslash or a drive letter is never inside.
func (a *assembler) inside(from, rel string) bool {
	if strings.HasPrefix(rel, "/") || strings.Contains(rel, "\\") || (len(rel) >= 2 && rel[1] == ':') {
		return false
	}
	full := filepath.Join(filepath.Dir(from), filepath.FromSlash(rel))
	r, err := filepath.Rel(a.root, full)
	if err != nil {
		return false
	}
	return r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func (a *assembler) chain(stack []string, last string) string {
	var names []string
	for _, s := range stack {
		names = append(names, a.label(s))
	}
	names = append(names, a.label(last))
	return strings.Join(names, " -> ")
}

func (a *assembler) expand(path string, stack []string, depth int) []Line {
	text, err := ReadText(path)
	if err != nil {
		a.add(rules.MissingInclude, a.label(path), "cannot read the file: %v", err)
		return nil
	}
	a.files = append(a.files, path)
	a.findings = append(a.findings, rules.CheckUnsafe(text, a.label(path))...)
	stack = append(stack, path)
	src := strings.Split(text, "\n")
	if len(src) > 0 && src[len(src)-1] == "" {
		src = src[:len(src)-1]
	}
	var out []Line
	skipBlank := false
	at := 0
	push := func(l string) {
		if skipBlank {
			skipBlank = false
			if strings.TrimSpace(l) == "" {
				return
			}
		}
		out = append(out, Line{l, path, at})
	}
	var fenceCh byte
	fenceLen := 0
	for i := 0; i < len(src); i++ {
		line := src[i]
		at = i + 1
		if fenceLen > 0 {
			if isFenceClose(line, fenceCh, fenceLen) {
				fenceLen = 0
			}
			push(line)
			continue
		}
		if m := fenceOpen.FindStringSubmatch(line); m != nil && !(m[1][0] == '`' && strings.Contains(m[2], "`")) {
			fenceCh, fenceLen = m[1][0], len(m[1])
			push(line)
			continue
		}
		if !strings.Contains(line, "#include") || strings.HasPrefix(strings.TrimSpace(line), "//") {
			push(line)
			continue
		}
		lineNo := i + 1
		here := a.label(path)
		m := includeRe.FindStringSubmatch(line)
		if m == nil {
			a.add(rules.BadOption, here, "line %d: an include is #include \"relative/path.typ\" alone on its line, with the path in double quotes", lineNo)
			continue
		}
		if !a.inside(path, m[1]) {
			a.add(rules.BadOption, here, "line %d: include file %q must be a relative path that stays inside the version folder", lineNo, m[1])
			continue
		}
		target, ok := settings.ExactPath(filepath.Dir(path), m[1])
		if !ok {
			a.add(rules.MissingInclude, here, "line %d: %s includes %q, which is missing (chain: %s)", lineNo, a.label(path), m[1], a.chain(stack, filepath.Join(filepath.Dir(path), filepath.FromSlash(m[1]))))
			continue
		}
		loop := false
		for _, s := range stack {
			if s == target {
				loop = true
			}
		}
		if loop {
			a.add(rules.MissingInclude, here, "line %d: include loops back on itself (chain: %s)", lineNo, a.chain(stack, target))
			continue
		}
		child := a.expand(target, stack, depth+1)
		for len(child) > 0 && strings.TrimSpace(child[len(child)-1].Text) == "" {
			child = child[:len(child)-1]
		}
		if len(out) > 0 && strings.TrimSpace(out[len(out)-1].Text) != "" {
			out = append(out, Line{})
		}
		out = append(out, child...)
		out = append(out, Line{})
		skipBlank = true
	}
	return out
}

func isFenceClose(line string, ch byte, n int) bool {
	t := strings.TrimRight(line, " \t")
	i := 0
	for i < len(t) && i < 3 && t[i] == ' ' {
		i++
	}
	t = t[i:]
	if len(t) < n {
		return false
	}
	for k := 0; k < len(t); k++ {
		if t[k] != ch {
			return false
		}
	}
	return true
}

// PicUse is one pic("...") call that is not a QR code: its source as written (with the escapes
// of a Typst string undone) and the 1-based line of the call.
type PicUse struct {
	Src  string
	Line int
}

// PicUses lists the pic("...") calls of an author file's text, in order, with their lines. One in a
// comment, a string or a code sample draws nothing and is left out.
func PicUses(text string) []PicUse {
	var out []PicUse
	mask := maskText(text)
	for _, m := range picRe.FindAllStringSubmatchIndex(text, -1) {
		at := m[0] + strings.Index(text[m[0]:], "pic(")
		src := text[m[2]:m[3]]
		if !strings.HasPrefix(mask[at:], "pic(") || strings.HasPrefix(src, "qr:") {
			continue
		}
		if u, err := strconv.Unquote(`"` + src + `"`); err == nil {
			src = u
		}
		out = append(out, PicUse{src, 1 + strings.Count(text[:at], "\n")})
	}
	return out
}

// PicSources lists the source of every pic("...") call in an author file's text, in order.
func PicSources(text string) []string {
	var out []string
	for _, u := range PicUses(text) {
		out = append(out, u.Src)
	}
	return out
}

// QRSources lists the URL of every qr("...") call and every pic("qr:...") call in a text, in
// order, and the 1-based line of every such call whose link is not a plain string literal. The
// string may also be the name of a link of the manuscript (see LinkUses).
func QRSources(text string) (urls []string, bad []int) {
	for i, line := range strings.Split(text, "\n") {
		u, nonLiteral := qrCalls(line)
		urls = append(urls, u...)
		if nonLiteral > 0 {
			for range nonLiteral {
				bad = append(bad, i+1)
			}
		}
	}
	return urls, bad
}

// QRUse is one qr("...") or pic("qr:...") call whose link is a plain string: the string (a link
// name or a URL) and the 1-based line of the call.
type QRUse struct {
	Value string
	Line  int
}

// QRUses lists, in order, the QR calls of a text with their lines; it reads each line the way
// QRSources does, so vet, export and the lists agree on what a QR code is.
func QRUses(text string) []QRUse {
	var out []QRUse
	for i, line := range strings.Split(text, "\n") {
		for _, u := range qrLiterals(line) {
			out = append(out, QRUse{u, i + 1})
		}
	}
	return out
}

func qrLiterals(line string) []string {
	u, _ := qrCalls(line)
	return u
}

// qrCalls reads the qr and pic("qr:") calls of one line: the strings they hold, and how many
// do not hold a plain string literal.
func qrCalls(line string) (strs []string, nonLiteral int) {
	for _, loc := range qrCallRe.FindAllStringIndex(line, -1) {
		m := qrLitRe.FindStringSubmatch(line[loc[1]:])
		if m == nil {
			nonLiteral++
			continue
		}
		strs = append(strs, unquote(m[1]))
	}
	for _, loc := range picQRRe.FindAllStringIndex(line, -1) {
		m := picQRLitRe.FindStringSubmatch(line[loc[1]:])
		if m == nil {
			nonLiteral++
			continue
		}
		strs = append(strs, unquote(m[1]))
	}
	return strs, nonLiteral
}

// QRFile is the stage path of the PNG that holds the QR code of a URL.
func QRFile(url string) string {
	return "/_smitten/qr/" + Hash(url) + ".png"
}

// QRBareFile is the stage path of the same code with no border, for margin: 0.
func QRBareFile(url string) string {
	return strings.TrimSuffix(QRFile(url), ".png") + "-bare.png"
}

// LinkUse is one use of a link name: the name and the 1-based line of the call.
type LinkUse struct {
	Name string
	Line int
}

// LinkUses lists, in order, every go("name") call and every qr("name") or pic("qr:name") call
// whose string is not a literal URL (it holds no ://), the names of the manuscript's links.
func LinkUses(text string) []LinkUse {
	var out []LinkUse
	for i, line := range strings.Split(text, "\n") {
		for _, m := range goCallRe.FindAllStringSubmatch(line, -1) {
			out = append(out, LinkUse{unquote(m[1]), i + 1})
		}
		for _, u := range qrLiterals(line) {
			if !strings.Contains(u, "://") {
				out = append(out, LinkUse{u, i + 1})
			}
		}
	}
	return out
}

func unquote(s string) string {
	if v, err := strconv.Unquote(`"` + s + `"`); err == nil {
		return v
	}
	return s
}

// QRURLs is QRSources with each link name replaced by the URL links gives it, so the QR code
// encodes the real address. A name links does not define is left out: Scan reports it.
func QRURLs(text string, links map[string]string) []string {
	var out []string
	srcs, _ := QRSources(text)
	for _, u := range srcs {
		if !strings.Contains(u, "://") {
			var ok bool
			if u, ok = links[u]; !ok {
				continue
			}
		}
		out = append(out, u)
	}
	return out
}
