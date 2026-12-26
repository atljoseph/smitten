package assemble

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The bytes maskText writes. A comment counts as space; the rest counts as something, so what stands
// before it and after it are not side by side.
const maskSpace, maskMark = ' ', '~'

// mode is what the scanner of maskText is in.
type mode int

const (
	inMarkup mode = iota // text, to its ] when a [ opened it
	inCode               // ( or {, to the end of it
	inLine               // a #let, #set, #show and so on, to the end of the line
	inFlow               // a #if, #for, #while or #context, to the end of its last body
	inCall               // what follows #name: more arguments, or nothing
	inMath               // $ to $
)

var (
	typstName  = regexp.MustCompile(`^[\p{L}_][\p{L}\p{N}_-]*`)
	typstField = regexp.MustCompile(`^\.[\p{L}_][\p{L}\p{N}_-]*`)
	elseNext   = regexp.MustCompile(`^\s*else\b`)
	letterCode = regexp.MustCompile(`^\\u\{[^}\n]*\}`)
	lineWords  = []string{"let", "set", "show", "import", "include", "return", "break", "continue"}
	flowWords  = []string{"if", "for", "while", "context"}
)

// maskText is src with what only looks like code written over: comments, strings, code samples,
// escaped characters, web addresses, and the brackets of text that do not nest. It is as long as src,
// with the same lines, so a place found in it is the same place in src.
func maskText(src string) string {
	m := &masker{src: src, out: []byte(src), modes: []mode{inMarkup}}
	for m.i < len(src) {
		m.step()
	}
	return string(m.out)
}

type masker struct {
	src   string
	out   []byte
	i     int
	modes []mode
}

func (m *masker) push(k mode) { m.modes = append(m.modes, k) }

// pop leaves the mode.
func (m *masker) pop() {
	if len(m.modes) > 1 {
		m.modes = m.modes[:len(m.modes)-1]
	}
}

// closed leaves the mode of a bracket that has just been read. A #if and its kind end with their body,
// unless an else follows.
func (m *masker) closed(c byte) {
	m.pop()
	if c != ')' && m.modes[len(m.modes)-1] == inFlow && !elseNext.MatchString(m.src[m.i:]) {
		m.pop()
	}
}

// cover writes b over the next n bytes, line ends aside.
func (m *masker) cover(n int, b byte) {
	for end := min(m.i+n, len(m.src)); m.i < end; m.i++ {
		if m.src[m.i] != '\n' {
			m.out[m.i] = b
		}
	}
}

func (m *masker) step() {
	now, rest, c := m.modes[len(m.modes)-1], m.src[m.i:], m.src[m.i]
	if now == inCall { // only what touches the name belongs to it
		switch field := typstField.FindString(rest); {
		case c == '(':
			m.i++
			m.push(inCode)
		case c == '[':
			m.i++
			m.push(inMarkup)
		case field != "":
			m.i += len(field)
		default:
			m.pop()
		}
		return
	}
	switch {
	case now == inMarkup && (strings.HasPrefix(rest, "http://") || strings.HasPrefix(rest, "https://")):
		m.cover(addressLen(rest), maskMark)
		return
	case strings.HasPrefix(rest, "//"):
		n := strings.IndexByte(rest, '\n')
		if n < 0 {
			n = len(rest)
		}
		m.cover(n, maskSpace)
		return
	case strings.HasPrefix(rest, "/*"):
		m.cover(commentLen(rest), maskSpace)
		return
	case c == '`' && now != inMath:
		m.cover(rawLen(rest), maskMark)
		return
	case c == '"' && now != inMarkup:
		m.text()
		return
	}
	if now == inMarkup || now == inMath {
		m.stepText(now, rest, c)
		return
	}
	switch c {
	case '(', '{':
		m.i++
		m.push(inCode)
	case '[':
		m.i++
		m.push(inMarkup)
	case '$':
		if now != inCode && len(m.modes) > 1 && m.modes[len(m.modes)-2] == inMath {
			m.pop() // it ends the formula the line is in
			return
		}
		m.i++
		m.push(inMath)
	case ')', '}':
		if now != inCode {
			m.pop()
			return
		}
		m.i++
		m.closed(c)
	case ']':
		if now != inCode {
			m.pop() // the ] of the text the line is in
			return
		}
		m.i++
	case ';':
		m.i++
		if now != inCode {
			m.pop()
		}
	case '\n':
		m.i++
		// a line that ends in one of these goes on in the next one
		if so := strings.TrimRight(string(m.out[max(0, m.i-200):m.i]), " \t\n"); now != inCode && !strings.ContainsAny(so[max(0, len(so)-1):], "=+-*/<>,:") {
			m.pop()
		}
	default:
		m.i++
	}
}

// stepText is step in markup and in a formula.
func (m *masker) stepText(now mode, rest string, c byte) {
	switch c {
	case '\\':
		n := len(letterCode.FindString(rest))
		if n == 0 {
			_, size := utf8.DecodeRuneInString(rest[1:])
			n = 1 + size
		}
		m.cover(n, maskMark)
	case '#':
		m.i++
		rest = rest[1:]
		word := typstName.FindString(rest)
		switch {
		case slices.Contains(lineWords, word):
			m.i += len(word)
			m.push(inLine)
		case slices.Contains(flowWords, word):
			m.i += len(word)
			m.push(inFlow)
		case word != "":
			m.i += len(word)
			m.push(inCall)
		case strings.HasPrefix(rest, `"`):
			m.push(inCall)
			m.text()
		case strings.HasPrefix(rest, "{"):
			m.i++
			m.modes = append(m.modes, inCall, inCode)
		case strings.HasPrefix(rest, "("), strings.HasPrefix(rest, "["):
			m.push(inCall)
		}
	case '$':
		m.i++
		if now == inMath {
			m.pop()
		} else {
			m.push(inMath)
		}
	case '[', ']':
		switch {
		case now == inMath:
			m.cover(1, maskMark)
		case c == '[':
			m.i++
			m.push(inMarkup)
		default:
			m.i++
			m.closed(c)
		}
	case '(', ')', '{', '}':
		m.cover(1, maskMark)
	default:
		m.i++
	}
}

// text covers what a string holds and leaves its quotes.
func (m *masker) text() {
	m.i++
	n := 0
	for rest := m.src[m.i:]; n < len(rest) && rest[n] != '"'; n++ {
		if rest[n] == '\\' {
			n++
		}
	}
	m.cover(n, maskMark)
	m.i = min(m.i+1, len(m.src))
}

// commentLen is the length of the comment s starts with; one may hold another.
func commentLen(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch {
		case strings.HasPrefix(s[i:], "/*"):
			depth++
			i++
		case strings.HasPrefix(s[i:], "*/"):
			depth--
			i++
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}

// rawLen is the length of the code sample s starts with: it ends at as many backticks as it began with.
func rawLen(s string) int {
	n := len(s) - len(strings.TrimLeft(s, "`"))
	if n == 2 {
		return n
	}
	end := strings.Index(s[n:], s[:n])
	if end < 0 {
		return len(s)
	}
	return n + end + n
}

// addressLen is the length of the web address s starts with, as Typst reads one: a closing bracket
// is part of it only when it holds the opening one.
func addressLen(s string) int {
	var open []byte
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '(':
			open = append(open, ')')
		case c == '[':
			open = append(open, ']')
		case c == ')' || c == ']':
			if len(open) == 0 || open[len(open)-1] != c {
				return i
			}
			open = open[:len(open)-1]
		case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("!#$%&*+,-./:;=?@_~'", c) >= 0:
		default:
			return i
		}
	}
	return len(s)
}
