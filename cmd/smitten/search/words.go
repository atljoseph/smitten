package search

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// passage is a run of words a reader sees as one: a paragraph, a list item, a table cell, a caption, a
// string or a comment. No match crosses from one to the next.
type passage struct {
	text  string
	at    []int    // for each byte of text, its place in the source
	heads []string // the headings it is under, outermost first
}

type head struct {
	level int
	text  string
}

// reader takes the words out of a text, without its markup. What it cannot follow it keeps as words, so
// it may find too much but does not lose text.
type reader struct {
	src     string
	i       int
	text    []byte
	at      []int
	heads   []head
	heading int // the level of the heading being read, or 0
	out     []passage
}

// typstWords are the passages of a Typst text, in order.
func typstWords(src string) []passage {
	r := &reader{src: src}
	for r.i < len(src) {
		r.markup()
		if r.i < len(src) { // a ] that closes nothing
			r.keep(1)
		}
	}
	return r.done()
}

// markdownWords are the passages of a Markdown text, in order.
func markdownWords(src string) []passage {
	r := &reader{src: src}
	for r.i < len(src) {
		end := lineEnd(src, r.i)
		line := strings.TrimLeft(src[r.i:end], " \t>")
		if line == "" || listMark.MatchString(line) || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "|") {
			r.flush()
		}
		if m := mdHeading.FindString(line); m != "" {
			r.i = end - len(line) + len(m)
			r.heading = strings.Count(m, "#")
		}
		for r.i < end {
			if c := src[r.i]; c == '*' || c == '`' {
				r.i++
			} else {
				r.keep(1)
			}
		}
		if r.heading > 0 {
			r.flush()
		}
		r.space()
		r.i++
	}
	return r.done()
}

var (
	listMark  = regexp.MustCompile(`^(?:[-+*/]|\d+\.)[ \t]`)
	mdHeading = regexp.MustCompile(`^#+[ \t]+`)
	typHead   = regexp.MustCompile(`^=+[ \t]+`)
	label     = regexp.MustCompile(`^<[A-Za-z_][\w.:-]*>`)
	name      = regexp.MustCompile(`^[A-Za-z_][\w-]*`)
	unicodeEs = regexp.MustCompile(`^\\u\{([0-9a-fA-F]+)\}`)
	rawLang   = regexp.MustCompile(`^[A-Za-z0-9_+-]*`)
	elseNext  = regexp.MustCompile(`^\s*else\b`)
)

func lineEnd(s string, i int) int {
	if n := strings.IndexByte(s[i:], '\n'); n >= 0 {
		return i + n
	}
	return len(s)
}

func (r *reader) done() []passage {
	r.flush()
	slices.SortStableFunc(r.out, func(a, b passage) int { return a.at[0] - b.at[0] })
	return r.out
}

// put adds words that stand at a place in the source.
func (r *reader) put(s string, at int) {
	switch s { // so a straight quote finds a curly one
	case "‘", "’":
		s = "'"
	case "“", "”":
		s = `"`
	}
	for k := range len(s) {
		r.text, r.at = append(r.text, s[k]), append(r.at, at)
	}
}

func (r *reader) space() {
	if n := len(r.text); n > 0 && r.text[n-1] != ' ' {
		r.put(" ", r.i)
	}
}

// keep takes the next n characters as they are.
func (r *reader) keep(n int) {
	for ; n > 0 && r.i < len(r.src); n-- {
		c, w := utf8.DecodeRuneInString(r.src[r.i:])
		if unicode.IsSpace(c) {
			r.space()
		} else {
			r.put(r.src[r.i:r.i+w], r.i)
		}
		r.i += w
	}
}

// flush ends the passage.
func (r *reader) flush() {
	n := len(strings.TrimRight(string(r.text), " "))
	text, at := string(r.text[:n]), r.at[:n]
	r.text, r.at = nil, nil
	if r.heading > 0 {
		for len(r.heads) > 0 && r.heads[len(r.heads)-1].level >= r.heading {
			r.heads = r.heads[:len(r.heads)-1]
		}
		if text != "" {
			r.heads = append(r.heads, head{r.heading, text})
		}
		r.heading = 0
	}
	if text == "" {
		return
	}
	p := passage{text: text, at: at}
	for _, h := range r.heads {
		p.heads = append(p.heads, h.text)
	}
	r.out = append(r.out, p)
}

// apart runs f with a passage of its own, and then goes on with the one it was in.
func (r *reader) apart(f func()) {
	text, at, heading := r.text, r.at, r.heading
	r.text, r.at, r.heading = nil, nil, 0
	f()
	r.flush()
	r.text, r.at, r.heading = text, at, heading
}

// markup reads content up to the ] that closes it, which it leaves, or to the end.
func (r *reader) markup() {
	depth, start := 0, true
	for r.i < len(r.src) {
		rest := r.src[r.i:]
		if start {
			start = false
			blank := len(rest) - len(strings.TrimLeft(rest, " \t"))
			if m := typHead.FindString(rest[blank:]); m != "" {
				r.flush()
				r.heading = strings.Count(m, "=")
				r.i += blank + len(m)
				continue
			}
			if m := listMark.FindString(rest[blank:]); m != "" && m[0] != '*' {
				r.flush()
				r.i += blank + len(m)
				continue
			}
		}
		switch c := rest[0]; {
		case c == '\n':
			if next := strings.TrimLeft(rest[1:], " \t\r"); r.heading > 0 || next == "" || next[0] == '\n' {
				r.flush()
			}
			r.space()
			r.i++
			start = true
		case c == '\\':
			r.escape(rest)
		case strings.HasPrefix(rest, "//") && !strings.HasSuffix(r.src[:r.i], ":") || strings.HasPrefix(rest, "/*"):
			r.comment()
		case c == '`':
			r.raw()
		case c == '#':
			r.hash()
		case c == '*' || c == '_':
			if r.i > 0 && wordByte(r.src[r.i-1]) && len(rest) > 1 && wordByte(rest[1]) {
				r.keep(1)
			} else {
				r.i++
			}
		case c == '~':
			r.space()
			r.i++
		case c == '<' && label.MatchString(rest):
			r.i += len(label.FindString(rest))
		case c == '[':
			depth++
			r.keep(1)
		case c == ']':
			if depth == 0 {
				return
			}
			depth--
			r.keep(1)
		default:
			r.keep(1)
		}
	}
}

func wordByte(c byte) bool {
	return c >= utf8.RuneSelf || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func (r *reader) escape(rest string) {
	if m := unicodeEs.FindStringSubmatch(rest); m != nil {
		if n, err := strconv.ParseUint(m[1], 16, 32); err == nil {
			r.put(string(rune(n)), r.i)
		}
		r.i += len(m[0])
		return
	}
	r.i++
	if r.i < len(r.src) && r.src[r.i] == '\n' {
		r.space() // the line break itself is read as any other
		return
	}
	r.keep(1)
}

func (r *reader) comment() {
	r.apart(func() {
		end, after := lineEnd(r.src, r.i), 0
		if r.src[r.i+1] == '*' {
			end = len(r.src)
			if n := strings.Index(r.src[r.i+2:], "*/"); n >= 0 {
				end, after = r.i+2+n, 2
			}
		}
		r.i += 2
		for r.i < end {
			r.keep(1)
		}
		r.i = end + after
	})
}

// raw reads `code`, in place, or a block of it, each line a passage of its own.
func (r *reader) raw() {
	n := len(r.src[r.i:]) - len(strings.TrimLeft(r.src[r.i:], "`"))
	r.i += n
	if n == 2 {
		return
	}
	end, after := len(r.src), 0
	if k := strings.Index(r.src[r.i:], strings.Repeat("`", n)); k >= 0 {
		end, after = r.i+k, n
	}
	read := func() {
		for r.i < end {
			if n > 2 && r.src[r.i] == '\n' {
				r.flush()
			}
			r.keep(1)
		}
	}
	if n > 2 {
		r.i += len(rawLang.FindString(r.src[r.i:end]))
		r.apart(read)
	} else {
		read()
	}
	r.i = end + after
}

// hash reads what follows a # in content: a statement, or an expression with the content after it.
func (r *reader) hash() {
	rest := r.src[r.i+1:]
	word := name.FindString(rest)
	switch {
	case word == "let" || word == "set" || word == "show" || word == "import" || word == "include" || word == "return":
		r.i++
		r.code(func(byte) bool { return false })
	case word == "if" || word == "for" || word == "while" || word == "context":
		r.i++
		r.code(func(c byte) bool { return (c == ']' || c == '}') && !elseNext.MatchString(r.src[r.i:]) })
	case word != "":
		r.i += 1 + len(word)
		r.calls(word)
	case rest != "" && strings.IndexByte("({\"", rest[0]) >= 0:
		r.i++
		r.token()
		r.calls("")
	case rest != "" && rest[0] == '[':
		r.i++
		r.calls("")
	default:
		r.keep(1)
	}
}

// calls reads the (arguments), .fields and [content] after a name. The content is in the line, as a
// reader sees it; a footnote's is not.
func (r *reader) calls(fn string) {
	for r.i < len(r.src) {
		switch rest := r.src[r.i:]; {
		case rest[0] == '(':
			r.token()
		case rest[0] == '[' && fn == "footnote":
			r.token()
		case rest[0] == '[':
			r.i++
			r.markup()
			r.i++
		case rest[0] == '.' && name.MatchString(rest[1:]):
			fn = name.FindString(rest[1:])
			r.i += 1 + len(fn)
		case rest[0] == ';':
			r.i++
			return
		default:
			return
		}
	}
	r.i = min(r.i, len(r.src))
}

// code reads a statement: to the end of its line, or to where stop says after a group.
func (r *reader) code(stop func(last byte) bool) {
	for r.i < len(r.src) {
		c := r.src[r.i]
		if c == '\n' || c == ']' || c == '}' || c == ')' {
			return
		}
		if c == ';' {
			r.i++
			return
		}
		group := c == '(' || c == '{' || c == '['
		r.token()
		if group && stop(r.src[r.i-1]) {
			return
		}
	}
}

// token reads one thing of code: a group with all that is in it, a string, content, raw text or a
// comment, each a passage of its own, or one character, which is no word a reader sees.
func (r *reader) token() {
	rest := r.src[r.i:]
	switch c := rest[0]; {
	case c == '(' || c == '{':
		r.i++
		for r.i < len(r.src) && r.src[r.i] != ')' && r.src[r.i] != '}' {
			if r.src[r.i] == ']' { // not Typst: leave it to the content around it
				return
			}
			r.token()
		}
		r.i = min(r.i+1, len(r.src))
	case c == '[':
		r.apart(func() {
			r.i++
			r.markup()
		})
		r.i = min(r.i+1, len(r.src))
	case c == '"':
		r.apart(func() {
			for r.i++; r.i < len(r.src) && r.src[r.i] != '"'; {
				if r.src[r.i] == '\\' {
					r.i++
					if r.i < len(r.src) && (r.src[r.i] == 'n' || r.src[r.i] == 't') {
						r.space()
						r.i++
						continue
					}
				}
				r.keep(1)
			}
		})
		r.i = min(r.i+1, len(r.src))
	case c == '`':
		r.apart(r.raw)
	case strings.HasPrefix(rest, "//") || strings.HasPrefix(rest, "/*"):
		r.comment()
	default:
		r.i++
	}
}
