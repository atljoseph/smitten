// Package svg turns a drawing from a web page or a file into an SVG file that stands alone. An
// <svg> written inside a page may lean on the rest of it: its names lose their capitals on the way
// through an HTML reader, its namespace is left out, and an icon often draws a part kept in another
// <svg>. What could run or load something from elsewhere is left out.
package svg

import (
	"bytes"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// start is what may come before the root of an SVG file.
var start = regexp.MustCompile(`(?is)^\x{feff}?(?:\s|<\?.*?\?>|<!--.*?-->|<!doctype[^>\[]*(?:\[.*?\]\s*)?>)*<svg[\s/>]`)

// Read gives the root of the SVG in data, or nil when data is something else, such as a page that
// holds one.
func Read(data []byte) *html.Node {
	at := start.FindIndex(data)
	if at == nil {
		return nil
	}
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(bytes.NewReader(data[at[1]-len("<svg "):]), body)
	if err != nil {
		return nil
	}
	for _, n := range nodes {
		if Is(n) {
			return n
		}
	}
	return nil
}

// Is reports whether n is an <svg>.
func Is(n *html.Node) bool {
	return n.Type == html.ElementNode && n.Namespace == "svg" && n.Data == "svg"
}

// Index is every named part inside the drawings of a page, for Complete.
func Index(doc *html.Node) map[string]*html.Node {
	ids := map[string]*html.Node{}
	each(doc, func(n *html.Node) {
		if n.Namespace != "svg" {
			return
		}
		if id := attr(n, "id"); id != "" && ids[id] == nil {
			ids[id] = n
		}
	})
	return ids
}

var urlRef = regexp.MustCompile(`url\(\s*['"]?#([^'")\s]+)`)

// refs is every id the drawing points to.
func refs(pic *html.Node) []string {
	var out []string
	each(pic, func(n *html.Node) {
		for _, a := range n.Attr {
			if id, ok := strings.CutPrefix(strings.TrimSpace(a.Val), "#"); ok && a.Key == "href" {
				out = append(out, id)
			}
			for _, m := range urlRef.FindAllStringSubmatch(a.Val, -1) {
				out = append(out, m[1])
			}
		}
	})
	return out
}

// Complete copies into pic each part it draws from another drawing of its page.
func Complete(pic *html.Node, page map[string]*html.Node) {
	for {
		own, added := Index(pic), false
		for _, id := range refs(pic) {
			part := page[id]
			if own[id] != nil || part == nil || holds(part, pic) {
				continue
			}
			defs := &html.Node{Type: html.ElementNode, Namespace: "svg", Data: "defs"}
			defs.AppendChild(clone(part))
			pic.AppendChild(defs)
			own, added = Index(pic), true
		}
		if !added {
			return
		}
	}
}

// State is what is left of a drawing once it stands alone.
type State int

const (
	Drawn   State = iota // it shows something
	Empty                // nothing to see: a store of parts for other drawings
	Missing              // what it draws is in a file it does not have
)

var (
	shapes = []string{"path", "rect", "circle", "ellipse", "line", "polyline", "polygon", "text", "image"}
	stores = []string{"defs", "symbol", "clipPath", "mask", "marker", "pattern", "linearGradient", "radialGradient", "filter", "script", "foreignObject"}
)

// StateOf says whether the drawing shows anything.
func StateOf(pic *html.Node) State {
	own, st := Index(pic), Empty
	var rec func(*html.Node)
	rec = func(n *html.Node) {
		if n.Namespace != "svg" || slices.Contains(stores, n.Data) {
			if n.Data == "foreignObject" && len(strings.Fields(text(n))) > 0 && st == Empty {
				st = Missing
			}
			return
		}
		if n.Data == "use" {
			href := attr(n, "href")
			if own[strings.TrimPrefix(href, "#")] != nil {
				st = Drawn
			} else if href != "" && st == Empty {
				st = Missing
			}
		}
		if n.Data == "image" && !kept(attr(n, "href")) {
			if st == Empty {
				st = Missing
			}
			return
		}
		if slices.Contains(shapes, n.Data) {
			st = Drawn
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			rec(k)
		}
	}
	rec(pic)
	return st
}

// Label is the drawing's own name for itself, for the alt text.
func Label(pic *html.Node) string {
	if s := strings.TrimSpace(attr(pic, "aria-label")); s != "" {
		return s
	}
	for k := pic.FirstChild; k != nil; k = k.NextSibling {
		if k.Data == "title" && k.Namespace == "svg" {
			return strings.Join(strings.Fields(text(k)), " ")
		}
	}
	return ""
}

// LostWords is the text Write leaves out: a web page's own text set inside the drawing, which only a
// browser can draw.
func LostWords(pic *html.Node) string {
	var out []string
	each(pic, func(n *html.Node) {
		if n.Data == "foreignObject" {
			out = append(out, strings.Fields(text(n))...)
		}
	})
	return strings.Join(out, " ")
}

var (
	name      = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)
	cssImport = regexp.MustCompile(`(?i)@import[^;]*;?`)
	cssURL    = regexp.MustCompile(`(?i)url\(\s*("[^"]*"?|'[^']*'?|[^)]*)\s*\)?`)
	cssSet    = regexp.MustCompile(`(?i)(?:-webkit-)?image-set\((?:[^()]|\([^()]*\))*\)?`)
	cssEscape = regexp.MustCompile(`\\(?:([0-9a-fA-F]{1,6})\s?|(.))`)
)

// kept reports whether a link inside a drawing stays: to a part of it, or a picture held in it.
func kept(href string) bool {
	href = strings.TrimSpace(href)
	return strings.HasPrefix(href, "#") || strings.HasPrefix(href, "data:image/")
}

// ownCSS is a style sheet or the value of an attribute without what it loads from elsewhere. An address
// becomes url(#), which points to nothing, so a color given after it still counts.
func ownCSS(s string) string {
	strip := func(s string) string {
		s = cssSet.ReplaceAllString(cssImport.ReplaceAllString(s, ""), "none")
		return cssURL.ReplaceAllStringFunc(s, func(u string) string {
			to := strings.ToLower(strings.Trim(cssURL.FindStringSubmatch(u)[1], "\"' \t\r\n"))
			if strings.HasPrefix(to, "#") || strings.HasPrefix(to, "data:") {
				return u
			}
			return "url(#)"
		})
	}
	s = strip(s)
	// CSS may spell any letter as an escape, so what shows an address only once they are read goes whole
	plain := cssEscape.ReplaceAllStringFunc(s, func(e string) string {
		m := cssEscape.FindStringSubmatch(e)
		if n, err := strconv.ParseUint(m[1], 16, 32); err == nil {
			return string(rune(n))
		}
		return m[2]
	})
	if strip(plain) != plain {
		return ""
	}
	return s
}

// changesLink reports whether n is an animation that gives a link another address.
func changesLink(n *html.Node) bool {
	to := strings.ToLower(strings.TrimSpace(attr(n, "attributeName")))
	return to[strings.LastIndexByte(to, ':')+1:] == "href"
}

// Write is the drawing as an SVG file.
func Write(pic *html.Node) []byte {
	var out strings.Builder
	var rec func(*html.Node, bool)
	rec = func(n *html.Node, root bool) {
		if n.Type == html.TextNode {
			out.WriteString(escape(n.Data))
			return
		}
		if n.Type != html.ElementNode || n.Namespace != "svg" || !name.MatchString(n.Data) || n.Data == "script" || n.Data == "foreignObject" || changesLink(n) {
			return
		}
		out.WriteString("<" + n.Data)
		if root {
			out.WriteString(` xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"`)
		}
		seen := map[string]bool{}
		for _, a := range n.Attr {
			key := a.Key
			if a.Namespace == "xlink" || a.Namespace == "xml" && a.Key != "base" { // a base makes a link inside the drawing one to elsewhere
				key = a.Namespace + ":" + key
			} else if a.Namespace != "" {
				continue
			}
			if seen[key] || !name.MatchString(a.Key) || a.Key == "xmlns" || strings.HasPrefix(strings.ToLower(a.Key), "on") || a.Key == "href" && !kept(a.Val) {
				continue
			}
			seen[key] = true
			out.WriteString(" " + key + `="` + escape(ownCSS(a.Val)) + `"`)
		}
		if n.FirstChild == nil {
			out.WriteString("/>")
			return
		}
		out.WriteString(">")
		if n.Data == "style" { // read whole, since an address may be cut in two by a comment
			var css strings.Builder
			for k := n.FirstChild; k != nil; k = k.NextSibling {
				if k.Type == html.TextNode {
					css.WriteString(k.Data)
				}
			}
			out.WriteString(escape(ownCSS(css.String())) + "</style>")
			return
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			rec(k, false)
		}
		out.WriteString("</" + n.Data + ">")
	}
	rec(pic, true)
	return []byte(out.String() + "\n")
}

var quote = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")

// escape makes s safe in XML, which has no way to hold most control characters.
func escape(s string) string {
	return quote.Replace(strings.Map(func(r rune) rune {
		if r < ' ' && r != '\t' && r != '\n' && r != '\r' || r == 0xFFFE || r == 0xFFFF {
			return -1
		}
		return r
	}, s))
}

func each(n *html.Node, f func(*html.Node)) {
	f(n)
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		each(k, f)
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func text(n *html.Node) string {
	var b strings.Builder
	each(n, func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data + " ")
		}
	})
	return b.String()
}

// holds reports whether n is outer or inside it.
func holds(outer, n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if n == outer {
			return true
		}
	}
	return false
}

func clone(n *html.Node) *html.Node {
	c := &html.Node{Type: n.Type, DataAtom: n.DataAtom, Data: n.Data, Namespace: n.Namespace, Attr: slices.Clone(n.Attr)}
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		c.AppendChild(clone(k))
	}
	return c
}
