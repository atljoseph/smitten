package site

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// serve answers from pages, path to HTML; a path that is not there is 404. It counts requests.
func serve(t *testing.T, pages map[string]string) (*httptest.Server, map[string]int) {
	t.Helper()
	hits := map[string]int{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits[r.URL.Path]++
		b, ok := pages[r.URL.Path]
		switch {
		case strings.HasPrefix(b, "-> "):
			http.Redirect(w, r, b[3:], http.StatusFound)
		case !ok:
			http.NotFound(w, r)
		case strings.HasSuffix(r.URL.Path, ".pdf"):
			w.Header().Set("Content-Type", "application/pdf")
			w.Write([]byte(b))
		case r.URL.Path == "/robots.txt":
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte(b))
		default:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(b))
		}
	}))
	t.Cleanup(s.Close)
	return s, hits
}

func options(start string) Options {
	o := Defaults
	o.Start, o.Delay, o.Agent = start, 0, "smitten/test"
	return o
}

func fetch(t *testing.T, dir string, o Options) (string, *List) {
	t.Helper()
	file, l, err := Fetch(context.Background(), dir, o)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), l
}

func status(l *List, path string) string {
	for _, p := range l.Pages {
		if strings.HasSuffix(p.URL, path) {
			return p.Status + " " + p.Reason
		}
	}
	return "not on the list"
}

func want(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("missing %q in:\n%s", p, text)
		}
	}
}

// A drawing in the text stays, a small icon too, with the part it takes from outside the text and its
// own ids. The icon that links to a heading, and a store of parts, stay out.
func TestDrawingsStay(t *testing.T) {
	s, _ := serve(t, map[string]string{"/b/": `<body><svg><symbol id="i"><path d="M0 0L9 9"/></symbol></svg><main><h1 id="t"><a href="#t"><svg><path d="M1 1"/></svg></a>Book</h1>
<svg><defs><path id="unused"/></defs></svg><p>Yes <svg aria-hidden="true"><use href="#i"/></svg></p><svg viewBox="0 0 5 5"><title>Map</title><linearGradient id="g"/><rect fill="url(#g)"/></svg></main></body>`})
	out, _ := fetch(t, t.TempDir(), options(s.URL+"/b/"))
	want(t, out, `<path d="M0 0L9 9">`, `id="g"`, `url(#g)`, "<title>Map</title>")
	if strings.Contains(out, "M1 1") || strings.Contains(out, "unused") || strings.Count(out, "<svg") != 2 {
		t.Errorf("the wrong drawings came across:\n%s", out)
	}
}

// Pages whose address ends in a slash: a link on one is read from that folder, so "../two/" and
// "a.png" are found. The menu, the footer and the ¶ beside a heading stay out.
func TestFolderPages(t *testing.T) {
	s, _ := serve(t, map[string]string{
		"/book/":      `<title>Book</title><nav><a href="one/">One</a><a href="two/">Two</a></nav><main><h1>Book</h1><p>Start with <a href="one/">One</a>.</p><img src="a.png"></main><footer>Foot</footer>`,
		"/book/one/":  `<main><h1 id="top">One<a href="#top">¶</a></h1><p>Go to <a href="../two/#end">the end</a> or <a href="../two/#none">Two</a>.</p><svg><text>Drawn</text></svg></main>`,
		"/book/two/":  `<title>Two</title><ul class="Breadcrumbs"><li>Trail</li></ul><p id="end">Back to <a href="../one/index.html">One</a>.</p>`,
		"/book/a.png": "picture",
	})
	out, l := fetch(t, t.TempDir(), options(s.URL+"/book/"))
	want(t, out, `href="#p0002"`, `href="#p0003-end"`, `href="#p0003"`, `src="images/`, `<h1 id="p0003">Two</h1>`)
	for _, no := range []string{"Foot", "¶", "<nav", "<main", "Trail"} {
		if strings.Contains(out, no) {
			t.Errorf("%q came across", no)
		}
	}
	if len(l.Gaps) != 0 || !l.Done {
		t.Errorf("gaps %v, done %v", l.Gaps, l.Done)
	}
	if a, b := strings.Index(out, "Go to"), strings.Index(out, "Back to"); a > b {
		t.Error("the pages are not in the order of the menu")
	}
}

func TestWhatStaysOut(t *testing.T) {
	s, hits := serve(t, map[string]string{
		"/robots.txt":   "User-agent: other\nDisallow: /\n\nUser-agent: *\nDisallow: /book/no\nAllow: /book/no-but-yes\n",
		"/book/":        `<main><p>See <a href="no.html">no</a>, <a href="no-but-yes.html">yes</a>, <a href="gone.html">gone</a>, <a href="/news.html">news</a>, <a href="f.pdf">file</a>, <a href="away.html">away</a>, <a href="https://example.org/">elsewhere</a>, <a href="?sort=up">sorted</a>.</p></main><a href="/shop.html">Shop</a>`,
		"/book/no.html": `<main>Hidden</main>`, "/book/no-but-yes.html": `<main>Fine</main>`,
		"/news.html": `<main>News</main>`, "/login.html": `<main>Log in</main>`, "/book/away.html": "-> /login.html",
	})
	dir := t.TempDir()
	o := options(s.URL + "/book/")
	out, l := fetch(t, dir, o)
	for path, st := range map[string]string{
		"/no.html": "skipped robots.txt", "/no-but-yes.html": "in", "/gone.html": "failed the site answered 404", "/news.html": "undecided the text",
		"/f.pdf": "undecided a file", "/away.html": "undecided leads outside", "?sort=up": "undecided the same address", "/shop.html": "not on", "example.org/": "not on",
	} {
		if got := status(l, path); !strings.HasPrefix(got, st) {
			t.Errorf("%s: %q, want %q", path, got, st)
		}
	}
	if hits["/book/no.html"] != 0 {
		t.Error("a page robots.txt keeps out was asked for")
	}
	if len(l.Gaps) != 6 {
		t.Errorf("gaps: %+v", l.Gaps)
	}
	want(t, out, "https://example.org/", s.URL+"/news.html")

	// the next run reads only what is new: the added page, the failed one and, with robots.txt off, the one it kept out
	before := hits["/book/"]
	o.Robots, o.Add, o.Skip = false, []string{s.URL + "/news.html"}, []string{s.URL + "/book/no-*"}
	out, l = fetch(t, dir, o)
	want(t, out, "News", "Hidden")
	if hits["/book/"] != before {
		t.Error("a page already in was read again")
	}
	if got := status(l, "/no-but-yes.html"); got != "skipped --skip" || strings.Contains(out, "Fine") {
		t.Errorf("--skip: %q", got)
	}
}

func TestLimitsAndGoingOn(t *testing.T) {
	s, hits := serve(t, map[string]string{
		"/a/": `<main>1 <a href="b">b</a></main>`, "/a/b": `<main>2 <a href="c">c</a></main>`, "/a/c": `<main>3</main>`,
	})
	dir := t.TempDir()
	o := options(s.URL + "/a/")
	o.MaxPages = 2
	_, l := fetch(t, dir, o)
	if got := status(l, "/a/c"); !strings.HasPrefix(got, "undecided over the limit") {
		t.Errorf("third page: %q", got)
	}
	o.MaxPages = 3
	out, _ := fetch(t, dir, o)
	want(t, out, "3")
	if hits["/a/"] != 1 || hits["/a/b"] != 1 {
		t.Errorf("read again: %v", hits)
	}
	// a run that is stopped keeps its list
	ctx, stop := context.WithCancel(context.Background())
	dir = t.TempDir()
	o.Log = func(string, ...any) { stop() }
	if _, _, err := Fetch(ctx, dir, o); err == nil {
		t.Fatal("a stopped run gave no error")
	}
	l, err := Load(dir)
	if err != nil || l == nil || l.Done || l.Pages[0].Status != In {
		t.Fatalf("the list after a stop: %+v, %v", l, err)
	}
}

func TestRefusals(t *testing.T) {
	s, _ := serve(t, map[string]string{"/empty": `<main><script>draw()</script></main>`})
	for _, start := range []string{"ftp://example.org/", "https://me:pw@example.org/", s.URL + "/empty", s.URL + "/none"} {
		if _, _, err := Fetch(context.Background(), t.TempDir(), options(start)); err == nil {
			t.Errorf("%s was taken", start)
		}
	}
	busy := 0
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/robots.txt" {
			w.WriteHeader(404)
			return
		}
		if busy++; busy == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			return
		}
		w.Write([]byte("<html><main>Here</main></html>"))
	}))
	defer b.Close()
	if out, _ := fetch(t, t.TempDir(), options(b.URL)); !strings.Contains(out, "Here") {
		t.Error("a busy site was not asked again")
	}
}

func TestRobots(t *testing.T) {
	rb := parseRobots("User-agent: smitten\nUser-agent: x\nDisallow: /*.php$\nCrawl-delay: 2\n\nUser-agent: *\nDisallow: /\n", "smitten/1")
	if rb.delay != 2*time.Second || len(rb.rules) != 1 || !rb.rules[0].re.MatchString("/a/b.php") || rb.rules[0].re.MatchString("/a.php?x") {
		t.Errorf("%+v", rb)
	}
}

func TestFolder(t *testing.T) {
	a, _ := Folder("tmp", "https://Example.org/guide/")
	b, _ := Folder("tmp", "http://example.org/guide/index.html")
	c, _ := Folder("tmp", "https://example.org/gui/de/")
	if a != b || a == c || filepath.Dir(a) != filepath.Join("tmp", Dir) {
		t.Errorf("%s %s %s", a, b, c)
	}
}

// A page that marks none of it: the link over the menu, the menu above the title and the chat window stay
// out. A list of links under the title is the page's own, and so is a box that holds a heading.
func TestUnmarkedMenuAndChat(t *testing.T) {
	menu := `<ul><li><a href="/g/">Home</a></li><li><a href="/g/a">Rules</a><ul><li><a href="/g/b">Water</a></li></ul></li></ul>`
	s, _ := serve(t, map[string]string{
		"/g/":  `<body><a href="#content">Skip to main content</a><div>` + menu + `</div><p>Before the title</p><h1>Guide</h1><p>Read on.</p><ul><li><a href="a">One</a></li><li><a href="b">Two</a></li><li><a href="/g/">Three</a></li></ul><div id="x-chatbot-chatButton"><img src="i.png" alt="Chat Icon"></div><div class="x-chatWindow">Hello there</div></body>`,
		"/g/a": `<body><div class="with-chatbot"><h1>Rules</h1><p>Skip to the good part: <a href="b">Water</a></p></div></body>`,
		"/g/b": `<body>` + strings.ReplaceAll(menu, "Home", "Start") + `<p>No heading here</p></body>`,
	})
	out, l := fetch(t, t.TempDir(), options(s.URL+"/g/"))
	want(t, out, "Before the title", ">One<", ">Three<", "Read on.", "Skip to the good part", "No heading here", ">Start<")
	for _, no := range []string{"Skip to main", ">Home<", "Chat Icon", "Hello there"} {
		if strings.Contains(out, no) {
			t.Errorf("%q came across", no)
		}
	}
	if len(l.Pages) != 3 {
		t.Errorf("the menu's pages were not followed: %+v", l.Pages)
	}
}

// A look opens one page and lists its links, the menu's and the nested ones too. The pages picked from
// it come in, with their pictures, and nothing else does.
func TestLookThenPick(t *testing.T) {
	s, hits := serve(t, map[string]string{
		"/g/":        `<title>Guide</title><nav><ul><li><a href="one">Part one</a><ul><li><a href="one/a">Water</a></li><li><a href="one/b">Food</a></li></ul></li><li><a href="two">Part two</a></li></ul></nav><main></main><a href="https://example.org/">Other</a>`,
		"/g/one":     `<main><h1>Part one</h1><p>Text, then <a href="two">two</a>.</p><img src="p.png"></main>`,
		"/g/one/a":   `<main><h1>Water</h1><p><a href="b">Food</a> <a href="a/deep">Deep</a></p></main>`,
		"/g/one/b":   `<main><h1>Food</h1><p>Eat.</p></main>`,
		"/g/two":     `<main><h1>Part two</h1></main>`,
		"/g/p.png":   "picture",
		"/g/one/a/x": "",
	})
	dir := t.TempDir()
	look := func(add ...string) []Looked {
		t.Helper()
		o := options(s.URL + "/g/")
		for _, a := range add {
			o.Add = append(o.Add, s.URL+a)
		}
		p, _, err := Look(context.Background(), dir, o)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := look()
	var got []string
	for _, k := range p[0].Links {
		got = append(got, strings.Repeat("-", k.Level)+k.Text+" "+k.Status)
	}
	if want := "Part one skipped|-Water skipped|-Food skipped|Part two skipped|Other "; strings.Join(got, "|") != want || !p[0].Links[4].Other {
		t.Errorf("links %q, want %q", strings.Join(got, "|"), want)
	}
	if hits["/g/one"]+hits["/g/two"]+hits["/g/one/a"] != 0 || p[0].File == "" {
		t.Errorf("the look opened more than its page: %v", hits)
	}
	if p = look("/g/one"); p[0].Title != "" || len(p) != 1 || p[0].Status != In || hits["/g/p.png"] != 0 {
		t.Errorf("the second look: %+v, %v", p[0].Page, hits)
	}
	if look(); hits["/g/"] != 1 {
		t.Errorf("the page was read again: %v", hits)
	}
	out, l := fetch(t, dir, options(s.URL+"/g/")) // as docs new does: no --add
	want(t, out, "Text, then", `src="images/`)
	if strings.Contains(out, "Water") || hits["/g/two"] != 0 || !l.Done {
		t.Errorf("a page nobody picked came in: %v", hits)
	}
	o := options(s.URL + "/g/")
	o.Add = []string{s.URL + "/g/one/*"} // a whole part, and what its pages link to under it
	out, _ = fetch(t, dir, o)
	want(t, out, "Water", "Eat.")
	if hits["/g/one/a/deep"] != 1 || hits["/g/two"] != 0 || hits["/g/one"] != 1 {
		t.Errorf("the pattern: %v", hits)
	}
}

// The limit holds for the pages a run finds, not for one that is named.
func TestNamedPagePassesTheLimit(t *testing.T) {
	s, _ := serve(t, map[string]string{"/g/": `<main>Here <a href="a">a</a></main>`, "/g/a": `<main>A</main>`, "/g/b": `<main>Bee</main>`})
	o := options(s.URL + "/g/")
	o.MaxPages, o.Add = 1, []string{s.URL + "/g/b"}
	out, l := fetch(t, t.TempDir(), o)
	want(t, out, "Bee")
	if !strings.Contains(status(l, "/g/a"), "over the limit") {
		t.Errorf("a: %s", status(l, "/g/a"))
	}
}
