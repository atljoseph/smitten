package site

import (
	"bytes"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"smitten/internal/svg"
)

type link struct {
	to     *url.URL
	text   string
	inText bool   // in the main content, not in a menu
	words  string // its words, in a menu too
	level  int    // how many lists it is nested in, below the first
}

// content is one page, read: its main content without the menus, and what it links to.
type content struct {
	title  string
	nodes  []*html.Node // the main content
	links  []link
	images []*url.URL
	ids    map[string]bool
	words  int
	base   *url.URL
}

func readPage(b []byte, at *url.URL) (*content, error) {
	doc, err := html.Parse(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	c := &content{ids: map[string]bool{}, base: at}
	each(doc, func(n *html.Node) {
		switch {
		case n.DataAtom == atom.Title && c.title == "" && (n.Parent == nil || n.Parent.DataAtom == atom.Head):
			c.title = textOf(n)
		case n.DataAtom == atom.Base && attr(n, "href") != "":
			if u, err := at.Parse(attr(n, "href")); err == nil {
				c.base = u
			}
		}
	})
	parts := svg.Index(doc) // an icon in the text may draw a part kept outside it
	main := mainOf(doc)
	each(main, func(n *html.Node) {
		if svg.Is(n) {
			svg.Complete(n, parts)
		}
	})
	c.clean(main)
	// links in document order, the menus' too: that is how the pages are found
	doc2, err := html.Parse(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	text := map[string]string{}
	each(main, func(n *html.Node) {
		if inDrawing(n) {
			return
		}
		if n.DataAtom == atom.A {
			if u := c.resolve(attr(n, "href")); u != nil {
				if _, ok := text[u.String()]; !ok {
					text[u.String()] = textOf(n)
				}
			}
		}
		if n.DataAtom == atom.Img {
			if u := c.resolve(pictureOf(n)); u != nil {
				c.images = append(c.images, u)
			}
		}
		if id := attr(n, "id"); id != "" {
			c.ids[id] = true
		}
		if n.Type == html.TextNode {
			c.words += len(strings.Fields(n.Data))
		}
	})
	each(doc2, func(n *html.Node) {
		if n.DataAtom == atom.A || n.DataAtom == atom.Area {
			if u := c.resolve(attr(n, "href")); u != nil {
				t, in := text[u.String()]
				level := -1
				for p := n.Parent; p != nil; p = p.Parent {
					if p.DataAtom == atom.Ul || p.DataAtom == atom.Ol {
						level++
					}
				}
				c.links = append(c.links, link{to: u, text: t, inText: in, words: textOf(n), level: max(level, 0)})
			}
		}
	})
	c.nodes = []*html.Node{main}
	if main.DataAtom == atom.Body {
		c.nodes = nil
		for n := main.FirstChild; n != nil; n = n.NextSibling {
			c.nodes = append(c.nodes, n)
		}
	}
	return c, nil
}

// resolve reads an address written on the page; only a web address counts.
func (c *content) resolve(s string) *url.URL {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	u, err := c.base.Parse(s)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return nil
	}
	u.User = nil
	return u
}

// mainOf finds the part of the page that is its own text: the first of these it has.
func mainOf(doc *html.Node) *html.Node {
	byID := func(id string) func(*html.Node) bool {
		return func(n *html.Node) bool { return attr(n, "id") == id }
	}
	for _, is := range []func(*html.Node) bool{
		func(n *html.Node) bool { return n.DataAtom == atom.Main },
		func(n *html.Node) bool { return attr(n, "role") == "main" },
	} {
		if n := find(doc, is); n != nil {
			return n
		}
	}
	// a page of several articles is all of them, so only one alone is the main part
	articles := 0
	each(doc, func(n *html.Node) {
		if n.DataAtom == atom.Article {
			articles++
		}
	})
	if articles == 1 {
		return find(doc, func(n *html.Node) bool { return n.DataAtom == atom.Article })
	}
	for _, id := range []string{"content", "main-content", "main"} {
		if n := find(doc, byID(id)); n != nil {
			return n
		}
	}
	return find(doc, func(n *html.Node) bool { return n.DataAtom == atom.Body })
}

var dropped = map[atom.Atom]bool{atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Template: true, atom.Iframe: true, atom.Nav: true, atom.Button: true, atom.Link: true, atom.Meta: true}

// clean takes out of n what is not the page's text. The page's own header, footer and side column
// go too when n is the whole body.
func (c *content) clean(n *html.Node) {
	body := n.DataAtom == atom.Body
	var rec func(*html.Node)
	rec = func(n *html.Node) {
		for k := n.FirstChild; k != nil; {
			next := k.NextSibling
			mark := false // the sign beside a heading that links to it
			if k.DataAtom == atom.A {
				t := textOf(k)
				mark = t == "¶" || t == "#" || t == "" && strings.Contains(attr(k, "href"), "#") && find(k, svg.Is) != nil && find(k, isImg) == nil
			}
			frame := body && (k.DataAtom == atom.Header || k.DataAtom == atom.Footer || k.DataAtom == atom.Aside)
			role := attr(k, "role")
			trail := strings.Contains(strings.ToLower(attr(k, "class")+" "+attr(k, "aria-label")), "breadcrumb") // where the page sits in the site
			switch {
			case svg.Is(k): // an icon is often marked as hidden from a screen reader, and still shows
				if has(k, "hidden") || svg.StateOf(k) == svg.Empty {
					n.RemoveChild(k)
				}
			case k.Type == html.CommentNode, dropped[k.DataAtom], mark, frame, trail, role == "navigation", has(k, "hidden"), attr(k, "aria-hidden") == "true", isClutter(k):
				n.RemoveChild(k)
			default:
				rec(k)
			}
			k = next
		}
	}
	rec(n)
	dropMenus(n)
}

// skipLink is the words of the link that jumps over the menu.
var skipLink = regexp.MustCompile(`(?i)^(skip|jump) to (the )?(main )?(content|text|navigation|page)\b|^skip (navigation|menu)\b`)

// chatBox is the id or class of the chat window a site lays over its pages.
var chatBox = regexp.MustCompile(`(?i)chat[-_ ]?(bot|widget|window|button|icon|launcher|bubble)|live[-_ ]?chat`)

// isClutter reports whether n is a link that jumps over the menu, or a chat window. A box that holds a
// heading may be the page itself, whatever its class says, so it stays.
func isClutter(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	if n.DataAtom == atom.A && strings.Contains(attr(n, "href"), "#") && skipLink.MatchString(textOf(n)) {
		return true
	}
	return chatBox.MatchString(attr(n, "id")+" "+attr(n, "class")) && find(n, isHeading) == nil
}

// dropMenus takes out each list above the page's first heading that is three links or more and no other
// words: a menu that is not marked as one. A page with no heading keeps its lists.
func dropMenus(root *html.Node) {
	var menus []*html.Node
	var before func(*html.Node) bool // false once the heading is reached
	before = func(n *html.Node) bool {
		if isHeading(n) {
			return false
		}
		if n.DataAtom == atom.Ul || n.DataAtom == atom.Ol {
			if find(n, isHeading) == nil && onlyLinks(n) {
				menus = append(menus, n)
				return true
			}
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			if !before(k) {
				return false
			}
		}
		return true
	}
	if before(root) {
		return
	}
	for _, n := range menus {
		n.Parent.RemoveChild(n)
	}
}

func onlyLinks(n *html.Node) bool {
	links, words := 0, 0
	var rec func(*html.Node)
	rec = func(n *html.Node) {
		if n.DataAtom == atom.A && attr(n, "href") != "" {
			links++
			return
		}
		if n.Type == html.TextNode {
			words += len(strings.Fields(n.Data))
		}
		for k := n.FirstChild; k != nil; k = k.NextSibling {
			rec(k)
		}
	}
	rec(n)
	return links >= 3 && words == 0
}

// finish makes the page part of the one file: its ids start with its key, its first heading has
// the key itself, and to and picture say where its links and pictures now point. A page with no
// heading gets its title as one, so it can be linked to and named.
func (c *content) finish(key string, to func(link) string, picture func(*url.URL) string) {
	root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	for _, n := range c.nodes {
		if n.Parent != nil {
			n.Parent.RemoveChild(n)
		}
		root.AppendChild(n)
	}
	each(root, func(n *html.Node) {
		if inDrawing(n) { // its ids are its own, and the same icon stays the same on every page
			return
		}
		if id := attr(n, "id"); id != "" {
			setAttr(n, "id", key+"-"+id)
		}
		switch n.DataAtom {
		case atom.Main: // Pandoc reads only the main of a file that has one, and the other pages would be lost
			n.Data, n.DataAtom = "div", atom.Div
			delAttr(n, "role")
		case atom.A:
			if u := c.resolve(attr(n, "href")); u != nil {
				setAttr(n, "href", to(link{to: u, text: textOf(n), inText: true}))
			}
		case atom.Img:
			u := c.resolve(pictureOf(n))
			delAttr(n, "srcset")
			if u == nil {
				return
			}
			setAttr(n, "src", u.String()) // one that was not saved keeps its address, and extract flags it
			if f := picture(u); f != "" {
				setAttr(n, "src", f)
			}
		}
	})
	anchor := &html.Node{Type: html.ElementNode, Data: "span", DataAtom: atom.Span, Attr: []html.Attribute{{Key: "id", Val: key}}}
	h := find(root, isHeading)
	if h == nil {
		h = &html.Node{Type: html.ElementNode, Data: "h1", DataAtom: atom.H1}
		t := c.title
		if t == "" {
			t = c.base.String()
		}
		h.AppendChild(&html.Node{Type: html.TextNode, Data: t})
		root.InsertBefore(h, root.FirstChild)
	}
	if old := attr(h, "id"); old == "" {
		setAttr(h, "id", key)
	} else {
		h.InsertBefore(anchor, h.FirstChild)
	}
	c.nodes = []*html.Node{root}
}

// inDrawing reports whether n is an <svg> or inside one.
func inDrawing(n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if svg.Is(n) {
			return true
		}
	}
	return false
}

func isImg(n *html.Node) bool { return n.DataAtom == atom.Img }

func isHeading(n *html.Node) bool {
	switch n.DataAtom {
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		return true
	}
	return false
}

// pictureOf is the address of a picture; a page that loads its pictures late keeps it in data-src.
func pictureOf(n *html.Node) string {
	if s := attr(n, "src"); s != "" && !strings.HasPrefix(s, "data:") {
		return s
	}
	return attr(n, "data-src")
}

func each(n *html.Node, f func(*html.Node)) {
	f(n)
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		each(k, f)
	}
}

func find(n *html.Node, is func(*html.Node) bool) *html.Node {
	if n.Type == html.ElementNode && is(n) {
		return n
	}
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		if f := find(k, is); f != nil {
			return f
		}
	}
	return nil
}

func textOf(n *html.Node) string {
	var sb strings.Builder
	each(n, func(n *html.Node) {
		if n.Type == html.TextNode && !inDrawing(n) {
			sb.WriteString(n.Data)
		}
	})
	return strings.Join(strings.Fields(sb.String()), " ")
}

func has(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func setAttr(n *html.Node, key, val string) {
	delAttr(n, key)
	n.Attr = append(n.Attr, html.Attribute{Key: key, Val: val})
}

func delAttr(n *html.Node, key string) {
	var keep []html.Attribute
	for _, a := range n.Attr {
		if a.Key != key {
			keep = append(keep, a)
		}
	}
	n.Attr = keep
}
