package new

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/cmd/smitten/vet"
	"smitten/internal/cli"
	"smitten/internal/extract"
	"smitten/internal/site"
	"smitten/internal/testutil"
)

// docs new --source with a web address makes one section of each page, with the pictures in
// assets/, and the sections pass vet as they are: their links point at labels that are there.
func TestSourceWebsite(t *testing.T) {
	testutil.RequireTools(t)
	old := site.Defaults
	t.Cleanup(func() { site.Defaults = old })
	site.Defaults.Delay = 0
	small, err := os.ReadFile(data("small.html"))
	if err != nil {
		t.Fatal(err)
	}
	pic, _ := os.ReadFile(data("picture.png"))
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			w.Write([]byte("User-agent: *\nDisallow: /guide/secret/\n"))
		case "/guide/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<main><h1>Start</h1><p><a href="snacks/">Snacks</a> <a href="snacks/#what-to-bring">What to bring</a> <a href="secret/">Secret</a></p></main>`))
		case "/guide/snacks/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(strings.Replace(string(small), "<h2>What to bring", `<h2 id="what-to-bring">What to bring`, 1)))
		case "/guide/secret/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<main><h1>Secret</h1><p>x</p></main>`))
		default:
			if strings.HasSuffix(r.URL.Path, ".png") {
				w.Write(pic)
				return
			}
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	ws := workspace(t)
	code, _, se := newDocRun(t, ws, "guide", "--as", "v1", "--source", s.URL+"/guide/")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, se)
	}
	if !strings.Contains(se, "2 pages in, 0 failed, 1 skipped") || !strings.Contains(se, "robots.txt asks") {
		t.Errorf("the report: %s", se)
	}
	ver := filepath.Join(ws, "documents", "guide", "v1")
	b, err := os.ReadFile(filepath.Join(ver, "extracted", "extract.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m extract.Manifest
	json.Unmarshal(b, &m)
	if len(m.Sections) != 2 || len(m.Images) == 0 {
		t.Fatalf("sections %+v, images %+v", m.Sections, m.Images)
	}
	var man strings.Builder
	for _, sec := range m.Sections {
		text, _ := os.ReadFile(filepath.Join(ver, "extracted", sec.File))
		os.WriteFile(filepath.Join(ver, sec.File), text, 0o644)
		man.WriteString("#include \"" + sec.File + "\"\n\n")
	}
	os.WriteFile(filepath.Join(ver, "manuscript.typ"), []byte(man.String()), 0o644)
	if _, err := os.Stat(filepath.Join(ws, "documents", "guide", "sources", site.ListFile)); err != nil {
		t.Error(err)
	}
	var so, ve strings.Builder
	c := cli.IO{Stdout: &so, Stderr: &ve, Env: testutil.Env(t, testutil.Home(t)), WorkDir: t.TempDir()}
	if code := vet.Run([]string{"guide", "--workspace", ws, "--config", testutil.Config(t)}, c); code != 0 {
		t.Errorf("vet: exit %d\n%s%s", code, so.String(), ve.String())
	}

	// the setting lets the kept-out page in
	os.WriteFile(filepath.Join(ws, "work.smit.json"), []byte(`{"web": {"robots": false}}`), 0o644)
	if code, _, se := newDocRun(t, ws, "guide-2", "--as", "v1", "--source", s.URL+"/guide/"); code != 0 || !strings.Contains(se, "3 pages in") {
		t.Errorf("robots off: exit %d: %s", code, se)
	}
}
