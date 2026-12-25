package extract

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smitten/internal/site"
	"smitten/internal/testutil"
)

// extract --look prints the links and where the page and the list are, and makes nothing else.
func TestLook(t *testing.T) {
	old := site.Defaults
	t.Cleanup(func() { site.Defaults = old })
	site.Defaults.Delay = 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/g/" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`<html><title>Guide</title><main><h1>Guide</h1><ul><li><a href="one">Part one</a><ul><li><a href="two">Water</a></li></ul></li></ul><a href="https://example.org/">Other</a></main></html>`))
	}))
	t.Cleanup(s.Close)
	cfg := testutil.Config(t)
	code, out, se, _ := run(t, s.URL+"/g/", "--look", "--config", cfg)
	for _, w := range []string{"== Guide  " + s.URL + "/g/\nsaved: ", "not in      Part one  " + s.URL + "/g/one\n", "not in        Water  ", "other site  Other  https://example.org/", "list of pages: ", site.ListFile} {
		if code != 0 || !strings.Contains(out, w) {
			t.Errorf("exit %d, no %q in:\n%s%s", code, w, out, se)
		}
	}
	for _, args := range [][]string{
		{s.URL + "/g/", "--look", "--out", "x"}, {data("small.html"), "--look"}, {data("small.html"), "--max", "5"}, {s.URL + "/g/", "--max", "0"}, {s.URL + "/g/", "--max", "many"},
	} {
		if code, out, _, _ := run(t, append(args, "--config", cfg)...); code != 2 || out != "" {
			t.Errorf("%v: %d %q", args, code, out)
		}
	}
}
