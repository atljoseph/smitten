package docsmith

import (
	"strings"
	"testing"

	gendocs "docsmith/cmd/docsmith/gendocs"
	"docsmith/internal/cli"
	"docsmith/internal/testutil"
	"docsmith/internal/version"
)

// Every generated page and every man has "docsmith <version>" directly under its title.
func TestEveryPageAndManpageCarriesTheVersion(t *testing.T) {
	e := newEnv(t)
	want := "docsmith " + version.String()
	pages, err := gendocs.Pages(cli.IO{Env: testutil.Env(t, e.home)})
	if err != nil || len(pages) != 12 {
		t.Fatalf("pages: %v, %d", err, len(pages))
	}
	for n, p := range pages {
		l := strings.Split(p, "\n")
		if len(l) < 4 || !strings.HasPrefix(l[0], "# ") || l[1] != "" || l[2] != want || l[3] != "" {
			t.Errorf("%s does not carry %q under its title:\n%s", n, want, strings.Join(l[:min(5, len(l))], "\n"))
		}
	}
	for _, topic := range topics() {
		_, out, _ := manText(e, topic)
		l := strings.Split(out, "\n")
		if len(l) < 4 || !strings.HasPrefix(l[0], "# ") || l[2] != want {
			t.Errorf("%s man does not carry %q under its title:\n%s", topic, want, strings.Join(l[:min(4, len(l))], "\n"))
		}
		if strings.Count(out, want+"\n") != 1 {
			t.Errorf("%s man carries the version line %d times", topic, strings.Count(out, want+"\n"))
		}
	}
	_, whole, _ := e.run("man")
	if n := strings.Count(whole, want+"\n"); n != len(topics()) {
		t.Errorf("the whole manual carries the version line %d times, want once per topic (%d)", n, len(topics()))
	}
}
