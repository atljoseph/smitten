package assemble

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/internal/rules"
	"docsmith/internal/settings"
)

var testLinks = map[string]string{"guide-online": "https://example.org/guide", "unused-page": "https://example.org/unused"}

func TestLinkUsesFindsNamesAndLines(t *testing.T) {
	got := LinkUses("a #go(\"guide-online\")[text]\n#qr(\"guide-online\", size: 3cm)\n#qr(\"https://x.org/a\")\n#pic(\"qr:other-page\")\n#pic(\"pot.png\") #ago(\"no\")\n")
	want := []LinkUse{{"guide-online", 1}, {"guide-online", 2}, {"other-page", 4}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("use %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestQRURLsResolvesNames(t *testing.T) {
	got := QRURLs("#qr(\"guide-online\")\n#pic(\"qr:https://x.org/a\")\n#qr(\"missing\")\n", testLinks)
	if len(got) != 2 || got[0] != "https://example.org/guide" || got[1] != "https://x.org/a" {
		t.Errorf("got %v", got)
	}
}

func TestLibGoWithAndWithoutText(t *testing.T) {
	for _, strict := range []bool{true, false} {
		lib := Lib(nil, nil, testLinks, "", "", Captions{}, strict)
		for _, want := range []string{
			`#let docsmith-links = (`,
			`"guide-online": "https://example.org/guide"`,
			`#let go(name, ..body)`,
		} {
			if !strings.Contains(lib, want) {
				t.Errorf("strict %v: lib lacks %s\n%s", strict, want, lib)
			}
		}
		if strings.Contains(lib, "panic(\"docsmith: no link") != strict {
			t.Errorf("strict %v: an unknown link panics only under strict", strict)
		}
	}
	if !strings.Contains(Lib(nil, nil, nil, "", "", Captions{}, true), "#let docsmith-links = (:)") {
		t.Error("no links is (:)")
	}
}

func TestLibMapsTheQRCodeOfANamedLink(t *testing.T) {
	urls := QRURLs("#qr(\"guide-online\")", testLinks)
	lib := Lib(nil, urls, testLinks, "", "", Captions{}, true)
	if !strings.Contains(lib, `"https://example.org/guide": "`+QRFile("https://example.org/guide")+`"`) {
		t.Errorf("the QR map must hold the real URL:\n%s", lib)
	}
	if !strings.Contains(lib, `docsmith-links.at(`) {
		t.Errorf("pic must resolve a name:\n%s", lib)
	}
}

func scanVersion(t *testing.T, manuscript string, links map[string]string) *Prepared {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, Manuscript), []byte(manuscript), 0o644); err != nil {
		t.Fatal(err)
	}
	return Scan(&settings.Resolved{VersionDir: dir, Settings: settings.Settings{Links: links}})
}

func TestScanUnknownAndUnusedLinks(t *testing.T) {
	p := scanVersion(t, "= T\n\n#go(\"guide-online\")[ok]\n#go(\"missing-page\")[x]\n#qr(\"nope\")\n#qr(\"https://x.org\")\n", testLinks)
	var unknown, unused []rules.Finding
	for _, f := range p.Findings {
		switch f.Rule {
		case rules.UnknownLink:
			unknown = append(unknown, f)
		case rules.UnusedLink:
			unused = append(unused, f)
		}
	}
	if len(unknown) != 2 || unknown[0].File != Manuscript || unknown[0].Severity() != rules.Error ||
		!strings.Contains(unknown[0].Message, "line 4") || !strings.Contains(unknown[0].Message, `"missing-page"`) ||
		!strings.Contains(unknown[1].Message, "line 5") || !strings.Contains(unknown[1].Message, `"nope"`) {
		t.Errorf("unknown: %v", unknown)
	}
	if len(unused) != 1 || unused[0].Severity() != rules.Warning || unused[0].File != "manuscript.smith.json" || !strings.Contains(unused[0].Message, `"unused-page"`) {
		t.Errorf("unused: %v", unused)
	}
	if p := scanVersion(t, "= T\n\n#go(\"guide-online\")\n#qr(\"unused-page\")\n", testLinks); len(p.Findings) != 0 {
		t.Errorf("a clean doc: %v", p.Findings)
	}
}
