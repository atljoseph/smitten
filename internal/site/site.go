// Package site brings a website in: it follows the links under a start address, keeps the main
// content of each page and writes it all as one HTML file with its pictures beside it, which
// extract and docs new --source then read like any HTML file. A list of every page, website.json,
// is saved after each one, so a run that stops goes on where it left off.
package site

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"

	"smitten/internal/names"
)

// ListFile is the list of every page a run saw.
const ListFile = "website.json"

// Dir is the folder in the temp folder that holds one folder per website; tidy removes the
// finished ones.
const Dir = "smitten-website"

// What became of a page.
const (
	In        = "in"        // brought in
	Queued    = "queued"    // not fetched yet: the run stopped before it
	Failed    = "failed"    // could not be read; the next run tries again
	Skipped   = "skipped"   // left out: --skip, robots.txt or the same page twice
	Undecided = "undecided" // seen and not fetched; --add brings it in, --skip leaves it out
)

// Page is one page of the list.
type Page struct {
	Key    string `json:"key,omitempty"` // p0001: its file in pages/ and the name links to it use
	URL    string `json:"url"`
	Final  string `json:"final,omitempty"` // where the address led, when it is not URL
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	Title  string `json:"title,omitempty"`
	From   string `json:"from,omitempty"` // the page whose link was seen first
	Depth  int    `json:"depth,omitempty"`
	Added  bool   `json:"added,omitempty"` // named with --add
	Note   string `json:"note,omitempty"`  // what the page held that did not come across
}

// Gap is a link in the text to a page of the site that was not brought in.
type Gap struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Text   string `json:"text,omitempty"`
	Status string `json:"status"`
}

// List is website.json.
type List struct {
	Start  string            `json:"start"`
	Scope  string            `json:"scope"` // pages under this address belong to the site
	Saved  time.Time         `json:"saved"`
	Pages  []*Page           `json:"pages"`
	Skip   []string          `json:"skip,omitempty"` // every --skip given so far
	Gaps   []Gap             `json:"gaps,omitempty"`
	Images map[string]string `json:"images,omitempty"` // address to file, "" when it could not be read
	Done   bool              `json:"done"`             // no page is still queued
}

// Options say what to bring in and how politely.
type Options struct {
	Start  string
	Add    []string // pages to bring in whatever the scope says
	Skip   []string // pages to leave out; one ending in * is every address that starts so
	Robots bool     // obey robots.txt
	Agent  string   // the User-Agent, whose first word robots.txt is read for

	MaxPages, MaxDepth int
	Delay              time.Duration
	Log                func(format string, a ...any)
}

// Defaults are the starting limits; a test lowers them.
var Defaults = Options{Robots: true, MaxPages: 500, MaxDepth: 10, Delay: time.Second}

const (
	maxPage  = 20 << 20
	maxImage = 25 << 20
)

// IsURL is true for a source that is a web address and not a file.
func IsURL(s string) bool {
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://")
}

// Folder is where the pages of a start address are kept inside parent, the temp folder: one
// folder per address, so a run finds what an earlier one brought in.
func Folder(parent, start string) (string, error) {
	u, err := parse(start)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(ident(u)))
	return filepath.Join(parent, Dir, fileName(u)+"-"+hex.EncodeToString(sum[:4])), nil
}

// fileName names the HTML file and the doc's copy of it after the address.
func fileName(u *url.URL) string {
	p := strings.TrimSuffix(strings.TrimSuffix(u.Path, "index.html"), "index.htm")
	n := names.SourceName(strings.ReplaceAll(u.Host+" "+p, ".", " "), nil)
	if len(n) > 60 {
		n = strings.TrimRight(n[:60], "-")
	}
	return n
}

// Load reads the list in dir; a folder with none gives nil.
func Load(dir string) (*List, error) {
	b, err := os.ReadFile(filepath.Join(dir, ListFile))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	l := &List{}
	if err := json.Unmarshal(b, l); err != nil {
		return nil, fmt.Errorf("%s: %v", filepath.Join(dir, ListFile), err)
	}
	return l, nil
}

type run struct {
	o      Options
	dir    string
	l      *List
	byID   map[string]*Page
	robots map[string]*robots // by scheme and host
	client *http.Client
	last   time.Time // of the latest request
}

// Fetch brings the pages into dir, or goes on with what an earlier run left there, and returns
// the HTML file that holds them all.
func Fetch(ctx context.Context, dir string, o Options) (string, *List, error) {
	if o.Log == nil {
		o.Log = func(string, ...any) {}
	}
	start, err := parse(o.Start)
	if err != nil {
		return "", nil, err
	}
	for _, d := range []string{"pages", "images"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			return "", nil, err
		}
	}
	l, err := Load(dir)
	if err != nil {
		return "", nil, err
	}
	if l == nil {
		l = &List{Start: start.String(), Pages: []*Page{{URL: start.String(), Status: Queued}}}
	}
	if l.Images == nil {
		l.Images = map[string]string{}
	}
	r := &run{o: o, dir: dir, l: l, byID: map[string]*Page{}, robots: map[string]*robots{}, client: &http.Client{Timeout: time.Minute}}
	for _, p := range l.Pages {
		r.index(p)
	}
	if err := r.decide(); err != nil {
		return "", nil, err
	}
	for addr, file := range l.Images { // a picture an earlier run could not save
		if u, err := url.Parse(addr); file == "" && err == nil {
			delete(l.Images, addr)
			if err := r.image(ctx, u); err != nil {
				return "", l, err
			}
		}
	}
	if err := r.fetchAll(ctx); err != nil {
		return "", l, err
	}
	if !slices.ContainsFunc(l.Pages, func(p *Page) bool { return p.Status == In }) {
		why := l.Pages[0].Reason
		if why == "" {
			why = l.Pages[0].Status
		}
		return "", l, fmt.Errorf("no page of %s could be brought in: %s", l.Start, why)
	}
	out := filepath.Join(dir, fileName(start)+".html")
	if err := r.write(out); err != nil {
		return "", l, err
	}
	l.Done = true
	return out, l, r.save()
}

func (r *run) save() error {
	r.l.Saved = time.Now().UTC().Truncate(time.Second)
	b, err := json.MarshalIndent(r.l, "", "  ")
	if err != nil {
		return err
	}
	p := filepath.Join(r.dir, ListFile)
	if err := os.WriteFile(p+".tmp", append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

func (r *run) index(p *Page) {
	for _, a := range []string{p.URL, p.Final} {
		if u, err := url.Parse(a); a != "" && err == nil {
			r.byID[ident(u)] = p
		}
	}
}

// decide applies --add and --skip to the list and queues what an earlier run left.
func (r *run) decide() error {
	r.l.Done = false
	for _, s := range r.o.Skip {
		if !slices.Contains(r.l.Skip, s) {
			r.l.Skip = append(r.l.Skip, s)
		}
		prefix, all := strings.CutSuffix(s, "*")
		u, err := parse(prefix)
		if err != nil {
			return err
		}
		if !all && r.byID[ident(u)] == nil {
			p := &Page{URL: u.String()}
			r.l.Pages = append(r.l.Pages, p)
			r.index(p)
		}
		for _, p := range r.l.Pages {
			if pu, err := url.Parse(p.URL); err == nil && (all && strings.HasPrefix(p.URL, prefix) || !all && ident(pu) == ident(u)) {
				p.Status, p.Reason, p.Added = Skipped, "--skip", false
			}
		}
	}
	for _, s := range r.o.Add {
		u, err := parse(s)
		if err != nil {
			return err
		}
		p := r.byID[ident(u)]
		if p == nil {
			p = &Page{URL: u.String()}
			r.l.Pages = append(r.l.Pages, p)
			r.index(p)
		}
		p.Added = true
		if p.Status != In {
			p.Status = Queued
		}
	}
	for _, p := range r.l.Pages {
		again := p.Status == Skipped && strings.HasPrefix(p.Reason, byRobots) && (!r.o.Robots || p.Reason != byRobots+staysOut)
		if p.Status == Failed || again || p.Status == Undecided && strings.HasPrefix(p.Reason, overLimit) {
			p.Status = Queued
		}
	}
	return nil
}

const (
	byRobots  = "robots.txt"
	staysOut  = " asks programs to stay out"
	overLimit = "over the limit"
)

// fetchAll takes the queued pages in the order they were seen; reading one adds the pages it
// links to at the end of the list.
func (r *run) fetchAll(ctx context.Context) error {
	n := 0
	for _, p := range r.l.Pages {
		if p.Status == In {
			n++
		}
	}
	for i := 0; i < len(r.l.Pages); i++ {
		p := r.l.Pages[i]
		if p.Status != Queued {
			continue
		}
		if n >= r.o.MaxPages {
			p.Status, p.Reason = Undecided, fmt.Sprintf("%s of %d pages", overLimit, r.o.MaxPages)
			continue
		}
		if err := r.fetch(ctx, p); err != nil {
			return err
		}
		if p.Status == In {
			n++
			r.o.Log("%d: %s", n, p.URL)
		} else {
			r.o.Log("%s: %s (%s)", p.Status, p.URL, p.Reason)
		}
		if err := r.save(); err != nil {
			return err
		}
	}
	return r.save()
}

// fetch reads one page, its pictures and its links. An error is one that stops the whole run.
func (r *run) fetch(ctx context.Context, p *Page) error {
	u, err := parse(p.URL)
	if err != nil {
		p.Status, p.Reason = Failed, err.Error()
		return nil
	}
	if ok, why := r.allowed(ctx, u); !ok {
		p.Status, p.Reason = Skipped, why
		return ctx.Err()
	}
	res, err := r.get(ctx, u, maxPage, r.o.Delay)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		p.Status, p.Reason = Failed, err.Error()
		return nil
	}
	if mt, _, _ := mime.ParseMediaType(res.kind); mt != "" && !strings.Contains(mt, "html") {
		p.Status, p.Reason = Undecided, "a file ("+mt+"), not a page: save it and bring it in on its own"
		return nil
	}
	first := r.l.Scope == ""
	if first {
		r.l.Scope = scopeOf(res.url)
	}
	if id := ident(res.url); id != ident(u) {
		if other := r.byID[id]; other != nil && other != p && other.Status == In {
			p.Status, p.Reason = Skipped, "the same page as "+other.URL
			return nil
		}
		if !first && !p.Added && !r.inScope(res.url) {
			p.Status, p.Reason = Undecided, "leads outside the site, to "+res.url.String()
			return nil
		}
	}
	if s := res.url.String(); s != p.URL {
		p.Final = s
		r.index(p)
	}
	rd, err := charset.NewReader(bytes.NewReader(res.body), res.kind)
	if err != nil {
		p.Status, p.Reason = Failed, err.Error()
		return nil
	}
	utf, err := io.ReadAll(rd)
	if err != nil {
		p.Status, p.Reason = Failed, err.Error()
		return nil
	}
	pg, err := readPage(utf, res.url)
	if err != nil {
		p.Status, p.Reason = Failed, err.Error()
		return nil
	}
	if pg.words == 0 {
		p.Status, p.Reason = Failed, "no words on the page; a script may draw it: open it in a browser, save it and bring the file in"
		return nil
	}
	if p.Key == "" {
		p.Key = r.nextKey()
	}
	// kept as UTF-8, whatever the site sent, so that is what write reads back
	if err := os.WriteFile(r.pageFile(p), utf, 0o644); err != nil {
		return err
	}
	p.Title, p.Note = pg.title, pg.note()
	for _, img := range pg.images {
		if err := r.image(ctx, img); err != nil {
			return err
		}
	}
	for _, ln := range pg.links {
		r.see(p, ln)
	}
	p.Status, p.Reason = In, ""
	return nil
}

func (r *run) pageFile(p *Page) string { return filepath.Join(r.dir, "pages", p.Key+".html") }

func (r *run) nextKey() string {
	n := 0
	for _, p := range r.l.Pages {
		if k, err := strconv.Atoi(strings.TrimPrefix(p.Key, "p")); err == nil {
			n = max(n, k)
		}
	}
	return fmt.Sprintf("p%04d", n+1)
}

// see puts the page a link leads to on the list, when it is new and belongs there: a page of the
// site, or one the text links to on the same host. Another site's page is only a link.
func (r *run) see(from *Page, ln link) {
	u := ln.to
	id := ident(u)
	if r.byID[id] != nil || isPicture(u.Path) {
		return
	}
	in := r.inScope(u)
	if !in && !(ln.inText && sameHost(u, r.l.Scope)) {
		return
	}
	plain := *u
	plain.Fragment, plain.RawFragment = "", ""
	p := &Page{URL: plain.String(), From: from.URL, Depth: from.Depth + 1, Status: Queued}
	bare := plain
	bare.RawQuery = ""
	switch {
	case r.skipped(p.URL):
		p.Status, p.Reason = Skipped, "--skip"
	case isFile(u.Path):
		p.Status, p.Reason = Undecided, "a file, not a page: save it and bring it in on its own"
	case !in:
		p.Status, p.Reason = Undecided, "the text links to it, outside "+r.l.Scope
	case plain.RawQuery != "" && r.byID[ident(&bare)] != nil:
		p.Status, p.Reason = Undecided, "the same address as another page but for what follows the ?"
	case p.Depth > r.o.MaxDepth:
		p.Status, p.Reason = Undecided, fmt.Sprintf("%s of %d links from the start", overLimit, r.o.MaxDepth)
	}
	r.l.Pages = append(r.l.Pages, p)
	r.index(p)
}

func (r *run) skipped(addr string) bool {
	return slices.ContainsFunc(r.l.Skip, func(s string) bool {
		pre, all := strings.CutSuffix(s, "*")
		return all && strings.HasPrefix(addr, pre)
	})
}

func (r *run) inScope(u *url.URL) bool {
	s, err := url.Parse(r.l.Scope)
	if err != nil || !strings.EqualFold(s.Host, u.Host) {
		return false
	}
	return strings.HasPrefix(u.Path, s.Path) || u.Path+"/" == s.Path || u.Path == "" && s.Path == "/"
}

// image saves one picture, once. One that cannot be read is listed with no file.
func (r *run) image(ctx context.Context, u *url.URL) error {
	addr := u.String()
	if _, ok := r.l.Images[addr]; ok {
		return nil
	}
	r.l.Images[addr] = ""
	if ok, _ := r.allowed(ctx, u); !ok {
		return ctx.Err()
	}
	res, err := r.get(ctx, u, maxImage, r.o.Delay/5)
	if err != nil {
		if ctx.Err() == nil {
			r.o.Log("picture not saved: %s (%v)", addr, err)
		}
		return ctx.Err()
	}
	sum := sha256.Sum256([]byte(addr))
	ext := strings.ToLower(path.Ext(u.Path))
	if !isPicture(u.Path) {
		ext = ".img" // read by its content, never by this name
	}
	rel := "images/" + hex.EncodeToString(sum[:8]) + ext
	if err := os.WriteFile(filepath.Join(r.dir, filepath.FromSlash(rel)), res.body, 0o644); err != nil {
		return err
	}
	r.l.Images[addr] = rel
	return nil
}

type response struct {
	url  *url.URL
	kind string
	body []byte
}

// get waits its turn and reads one address. A site that says it is busy is asked twice more.
func (r *run) get(ctx context.Context, u *url.URL, limit int64, pause time.Duration) (*response, error) {
	if rb := r.robots[hostKey(u)]; r.o.Robots && rb != nil && pause == r.o.Delay && rb.delay > pause {
		pause = rb.delay
	}
	for try := 0; ; try++ {
		if err := wait(ctx, time.Until(r.last.Add(pause))); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", r.o.Agent)
		resp, err := r.client.Do(req)
		r.last = time.Now()
		if err != nil {
			var ue *url.Error
			if errors.As(err, &ue) {
				err = ue.Err
			}
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		resp.Body.Close()
		busy := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable
		switch {
		case busy && try < 2:
			s, err := strconv.Atoi(resp.Header.Get("Retry-After"))
			if err != nil {
				s = 5
			}
			if err := wait(ctx, time.Duration(min(max(s, 0), 60))*time.Second); err != nil {
				return nil, err
			}
			continue
		case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
			return nil, &httpError{resp.StatusCode, fmt.Sprintf("the site does not let smitten in (%d): open it in a browser, save it and bring the file in", resp.StatusCode)}
		case resp.StatusCode != http.StatusOK:
			return nil, &httpError{resp.StatusCode, "the site answered " + resp.Status}
		case err != nil:
			return nil, err
		case int64(len(body)) > limit:
			return nil, fmt.Errorf("over the limit of %d MB", limit>>20)
		}
		return &response{resp.Request.URL, resp.Header.Get("Content-Type"), body}, nil
	}
}

type httpError struct {
	code int
	msg  string
}

func (e *httpError) Error() string { return e.msg }

func wait(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func parse(s string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil {
		return nil, err
	}
	u.Scheme, u.Host = strings.ToLower(u.Scheme), strings.ToLower(u.Host)
	if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return nil, fmt.Errorf("%q is not a web address; one starts with https://", s)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%s holds a user name or password; smitten never logs in", u.Host)
	}
	u.Fragment, u.RawFragment = "", ""
	return u, nil
}

// ident is what makes two addresses the same page: the scheme, a closing slash and index.html
// do not count. It is only for comparing. The address itself is kept as it is, since a link on
// the page is read from it, and there the closing slash does count.
func ident(u *url.URL) string {
	p := u.Path
	if b := path.Base(p); b == "index.html" || b == "index.htm" {
		p = strings.TrimSuffix(p, b)
	}
	p = strings.TrimRight(p, "/")
	id := strings.ToLower(u.Host) + p
	if u.RawQuery != "" {
		id += "?" + u.RawQuery
	}
	return id
}

// scopeOf is the folder of the start page: /book/ for /book/, /book/index.html and /book.
func scopeOf(u *url.URL) string {
	s := url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}
	switch {
	case strings.HasSuffix(s.Path, "/"):
	case path.Ext(s.Path) != "":
		s.Path = strings.TrimRight(path.Dir(s.Path), "/") + "/"
	default:
		s.Path += "/"
	}
	return s.String()
}

func hostKey(u *url.URL) string { return u.Scheme + "://" + u.Host }

func sameHost(u *url.URL, scope string) bool {
	s, err := url.Parse(scope)
	return err == nil && strings.EqualFold(s.Host, u.Host)
}

func isPicture(p string) bool {
	return slices.Contains([]string{".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".avif", ".ico", ".bmp"}, strings.ToLower(path.Ext(p)))
}

func isFile(p string) bool {
	return slices.Contains([]string{".pdf", ".doc", ".docx", ".ppt", ".pptx", ".xls", ".xlsx", ".odt", ".epub", ".rtf", ".zip", ".gz", ".tar", ".mp3", ".mp4", ".mov", ".csv", ".json", ".xml", ".txt"}, strings.ToLower(path.Ext(p)))
}

// inOrder lists the pages brought in as a reader meets them: a page, then the pages first seen on
// it, each with its own behind it.
func (r *run) inOrder() []*Page {
	kids := map[string][]*Page{}
	known := map[string]bool{}
	for _, p := range r.l.Pages {
		known[p.URL] = true
	}
	var roots []*Page
	for _, p := range r.l.Pages {
		if p.From != "" && known[p.From] {
			kids[p.From] = append(kids[p.From], p)
		} else {
			roots = append(roots, p)
		}
	}
	var out []*Page
	var visit func(*Page)
	visit = func(p *Page) {
		if p.Status == In {
			out = append(out, p)
		}
		for _, k := range kids[p.URL] {
			visit(k)
		}
	}
	for _, p := range roots {
		visit(p)
	}
	return out
}

// write puts the main content of every page into one HTML file, each in a div of the class
// extract cuts at, with its links and pictures pointing inside the file where they can.
func (r *run) write(out string) error {
	pages := r.inOrder()
	read := map[*Page]*content{}
	for _, p := range pages {
		b, err := os.ReadFile(r.pageFile(p))
		if err != nil {
			return err
		}
		at := p.URL
		if p.Final != "" {
			at = p.Final
		}
		u, err := parse(at)
		if err != nil {
			return err
		}
		if read[p], err = readPage(b, u); err != nil {
			return err
		}
	}
	r.l.Gaps = nil
	seen := map[string]bool{}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"><title>%s</title></head><body>\n", html.EscapeString(pages[0].Title))
	for _, p := range pages {
		c := read[p]
		c.finish(p.Key, func(ln link) string {
			t := r.byID[ident(ln.to)]
			if t != nil && t.Status == In {
				if f := ln.to.Fragment; f != "" && read[t].ids[f] {
					return "#" + t.Key + "-" + f
				}
				return "#" + t.Key
			}
			if t != nil {
				if k := p.URL + " " + t.URL; !seen[k] {
					seen[k] = true
					r.l.Gaps = append(r.l.Gaps, Gap{From: p.URL, To: t.URL, Text: ln.text, Status: t.Status})
				}
			}
			return ln.to.String()
		}, func(u *url.URL) string { return r.l.Images[u.String()] })
		buf.WriteString("<div class=\"" + PageClass + "\">\n")
		for _, n := range c.nodes {
			if err := html.Render(&buf, n); err != nil {
				return err
			}
		}
		buf.WriteString("\n</div>\n")
	}
	buf.WriteString("</body></html>\n")
	return os.WriteFile(out, buf.Bytes(), 0o644)
}

// PageClass marks the div of each page in the one HTML file; extract makes one section of each.
const PageClass = "smitten-page"
