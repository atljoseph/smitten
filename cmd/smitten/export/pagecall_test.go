package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smitten/internal/testutil"
	"smitten/internal/typsttemplates"
)

// Pandoc drops a #page(...)[ ] call with all its text; the html must keep it, in blocks of its own,
// also in the certificate template, which is one such call.
func TestHtmlKeepsTheTextOfAPageCall(t *testing.T) {
	testutil.RequireTools(t)
	env, cfg := setup(t)
	cert, ok := typsttemplates.Get("certificate")
	if !ok {
		t.Fatal("no certificate template")
	}
	for name, c := range map[string]struct {
		text string
		want []string
	}{
		"calls": {"Before\n#set page(margin: 1in)\n#page(flipped: true, header: [HEAD])[\n  = Sideways\n\n  Inside.\n]\nAfter\n#let own(b) = page(b)\n#own[Through a function.]\n",
			[]string{"<p>Before</p>", ">Sideways</h", "<p>Inside.</p>", "<p>After</p>", "<p>Through a function.</p>"}},
		"certificate": {cert, []string{"Certificate", "This certifies that", "Name", "What the certificate is for", "Date", "Signature"}},
	} {
		ws, out := copySample(t), t.TempDir()
		writeManuscript(t, ws, c.text)
		if r := call(t, env, cfg, "chili-book", "--workspace", ws, "--format", "html", "--out", out); r.code != 0 {
			t.Fatalf("%s: exit %d: %s", name, r.code, r.errOut)
		}
		b, err := os.ReadFile(filepath.Join(out, "chili-book", "v1", "chili-book.html"))
		if err != nil {
			t.Fatal(err)
		}
		_, main, _ := strings.Cut(string(b), "<main")
		for _, w := range c.want {
			if !strings.Contains(main, w) {
				t.Errorf("%s: the html lost %q:\n%s", name, w, main)
			}
		}
	}
}
