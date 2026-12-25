package fonts

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// web puts pages in the place of the network and counts the reads.
func web(t *testing.T, pages map[string]string) *int {
	t.Helper()
	old, n := Fetch, new(int)
	t.Cleanup(func() { Fetch = old })
	ch := make(chan struct{}, 1)
	Fetch = func(u string) ([]byte, error) {
		ch <- struct{}{}
		*n++
		<-ch
		if p, ok := pages[u]; ok {
			return []byte(p), nil
		}
		return nil, &statusError{400, u}
	}
	return n
}

func names(t *testing.T, dir string) string {
	t.Helper()
	var out []string
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return strings.Join(out, " ")
}

const face = "@font-face {\n  font-family: 'New Font';\n  font-style: STYLE;\n  font-weight: WEIGHT;\n  src: url(https://fonts.gstatic.com/s/newfont/WEIGHTSTYLE.ttf) format('truetype');\n}\n"

func css(style, weight string) string {
	return strings.NewReplacer("STYLE", style, "WEIGHT", weight).Replace(face)
}

// Any font of Google Fonts can be had by its name, with its license, and only once.
func TestGetAFontByName(t *testing.T) {
	font := "\x00\x01\x00\x00font"
	n := web(t, map[string]string{
		"https://fonts.googleapis.com/css2?family=New+Font:wght@400;700":          css("normal", "400") + css("normal", "700"),
		"https://fonts.gstatic.com/s/newfont/400normal.ttf":                       font,
		"https://fonts.gstatic.com/s/newfont/700normal.ttf":                       font,
		"https://raw.githubusercontent.com/google/fonts/main/ofl/newfont/OFL.txt": "license",
	})
	dir := filepath.Join(t.TempDir(), "fonts")
	got, err := Get("New Font", dir)
	folder := filepath.Join(dir, "new-font")
	if err != nil || got != (Got{Folder: folder}) {
		t.Fatalf("%+v %v", got, err)
	}
	if got := names(t, folder); got != "NewFont-400.ttf NewFont-700.ttf OFL.txt" {
		t.Errorf("files: %s", got)
	}
	if got := names(t, dir); got != "new-font" {
		t.Errorf("left behind: %s", got)
	}
	before := *n
	if got, err := Get("new font", dir); err != nil || !got.Have || *n != before {
		t.Errorf("a font that is there was read again: %+v %v %d", got, err, *n-before)
	}
}

// A name Google does not have, a file that is no font, and a file of the basic set that is not the one
// expected all write nothing.
func TestGetWritesNothingWhenItFails(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fonts")
	pages := map[string]string{}
	web(t, pages)
	if _, err := Get("Nope", dir); !errors.Is(err, ErrUnknown) {
		t.Errorf("want ErrUnknown, got %v", err)
	}
	pages["https://fonts.googleapis.com/css2?family=New+Font"] = css("normal", "400")
	pages["https://fonts.gstatic.com/s/newfont/400normal.ttf"] = "<html>"
	if _, err := Get("New Font", dir); err == nil || !strings.Contains(err.Error(), "not a font file") {
		t.Errorf("a page was taken for a font: %v", err)
	}
	for _, f := range Set[0].Files {
		pages[f.URL] = "\x00\x01\x00\x00changed"
	}
	if _, err := Get(Set[0].Name, dir); err == nil || !strings.Contains(err.Error(), "not the file smitten expects") {
		t.Errorf("a changed file was taken: %v", err)
	}
	if got := names(t, dir); got != "" {
		t.Errorf("written: %s", got)
	}
}

// When an address of the basic set is gone, the font is asked for by name instead.
func TestAStaleAddressIsAskedByName(t *testing.T) {
	web(t, map[string]string{
		"https://fonts.googleapis.com/css2?family=Inter:wght@400;700": css("normal", "400"),
		"https://fonts.gstatic.com/s/newfont/400normal.ttf":           "\x00\x01\x00\x00font",
	})
	got, err := Get("smit-modern", t.TempDir())
	if err != nil || !got.Newer || names(t, got.Folder) != "Inter-400.ttf" {
		t.Errorf("%+v %v", got, err)
	}
}

// Every font of the basic set has four faces and a license, each with a sum.
func TestTheBasicSetIsWhole(t *testing.T) {
	sum := regexp.MustCompile(`^[0-9a-f]{64}$`)
	for _, f := range Set {
		if len(f.Files) != 5 || !strings.HasPrefix(f.Name, "smit-") || Family(f.Name) != f.Family || Family(strings.ToLower(f.Family)) != f.Family {
			t.Errorf("%s: %d files", f.Name, len(f.Files))
		}
		for _, x := range f.Files {
			if !sum.MatchString(x.SHA256) || !strings.HasPrefix(x.URL, "https://") {
				t.Errorf("%s %s has no sum or address", f.Name, x.Name)
			}
		}
	}
}
