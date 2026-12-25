package export

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"smitten/internal/testutil"
)

// With formats.html.folder the web page is a folder: index.html links to each picture in assets/ and
// still holds the style sheet. open finds it, and preview goes on making one file.
func TestWebPageAsAFolder(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	ws := copySample(t)
	editManuscriptJSON(t, ws, func(m map[string]any) {
		m["formats"] = map[string]any{"html": map[string]any{"folder": true}}
	})
	if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html"); r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.errOut)
	}
	page := filepath.Join(ws, "exports", "chili-book", "v1", "chili-book-html", "index.html")
	b, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)
	links := regexp.MustCompile(`<img[^>]* src="([^"]*)"`).FindAllStringSubmatch(html, -1)
	if len(links) == 0 {
		t.Error("the page has no picture")
	}
	for _, l := range links {
		if !strings.HasPrefix(l[1], "assets/") {
			t.Errorf("not a link into assets/: %.80s", l[1])
		} else if _, err := os.Stat(filepath.Join(filepath.Dir(page), filepath.FromSlash(l[1]))); err != nil {
			t.Error(err)
		}
	}
	if !strings.Contains(html, "<style") || strings.Contains(html, `rel="stylesheet" href="/`) {
		t.Error("the style sheet is not inside the page")
	}
	if _, err := os.Stat(filepath.Join(ws, "exports", "chili-book", "v1", "chili-book.html")); err == nil {
		t.Error("the single file was made too")
	}
	if _, so, _ := openRun(t, "chili-book", "--workspace", ws, "--config", cfg); !strings.Contains(so, page) {
		t.Errorf("open prints %q, want the page %s", so, page)
	}
	ctx, stop := context.WithCancel(context.Background())
	stop() // one export, no watching
	c, so, se := ioFor(t, env)
	if code := runPreview(ctx, []string{"chili-book", "--workspace", ws, "--config", cfg}, c); code != 0 {
		t.Fatalf("preview: exit %d: %s", code, se)
	}
	if !strings.Contains(so.String(), "/chili-book.html") {
		t.Errorf("preview made no single file: %s", so)
	}
}
