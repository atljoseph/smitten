// Package fonts knows the basic set of free fonts and downloads fonts from Google Fonts. No font file
// is in the program: smitten downloads one only when asked, once, and keeps it.
package fonts

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Font is one font of the basic set.
type Font struct {
	Name   string // the easy name, such as smit-modern
	Family string // the font's own name, which Typst knows
	Use    string // what it is good for
	Files  []File
}

// File is one file of a font: the address of one version of it, and the SHA-256 it must have, so the
// basic set is the same on every computer.
type File struct{ Name, URL, SHA256 string }

// Set is the basic set: four faces each from Google Fonts, and the license, the SIL Open Font License.
var Set = []Font{
	{"smit-modern", "Inter", "most things", []File{
		{"Inter-Italic.ttf", "https://fonts.gstatic.com/s/inter/v21/UcCM3FwrK3iLTcvneQg7Ca725JhhKnNqk4j1ebLhAm8SrXTc2dthjQ.ttf", "ef8f755d933b9310804cc9152f1f18cb2ac460d6b05054ec913d889c9f11f79e"},
		{"Inter-BoldItalic.ttf", "https://fonts.gstatic.com/s/inter/v21/UcCM3FwrK3iLTcvneQg7Ca725JhhKnNqk4j1ebLhAm8SrXTcPtxhjQ.ttf", "c1811d32ac0f6eed1bbf57529f2ecdfc6c717d48a969dd864942436315a1b198"},
		{"Inter-Regular.ttf", "https://fonts.gstatic.com/s/inter/v21/UcCO3FwrK3iLTeHuS_nVMrMxCp50SjIw2boKoduKmMEVuLyfMZg.ttf", "1b08e7fc267a5c7e1d614100f604b83e7e8a0be241f0f288faa2b3ac93a683ba"},
		{"Inter-Bold.ttf", "https://fonts.gstatic.com/s/inter/v21/UcCO3FwrK3iLTeHuS_nVMrMxCp50SjIw2boKoduKmMEVuFuYMZg.ttf", "b37284b5701b6b168dfc770aa1a4ac492106422fd3ba76bc7641e37434e8019c"},
		{"OFL.txt", "https://raw.githubusercontent.com/google/fonts/ba5b6e57f9ba58c967fbe54dafb5eaa12fcc77c9/ofl/inter/OFL.txt", "5b9321a4298cfeb6b34354164a1c3afc3db114569984c502b9b35d988fd58c57"},
	}},
	{"smit-easy-read", "Atkinson Hyperlegible", "cards, signs and handouts", []File{
		{"AtkinsonHyperlegible-Italic.ttf", "https://fonts.gstatic.com/s/atkinsonhyperlegible/v12/9Bt43C1KxNDXMspQ1lPyU89-1h6ONRlW45G055It.ttf", "46a05c6dbdffd57b909313e56e6a84fdef0f5724a771b1981699fc52f3afd1c2"},
		{"AtkinsonHyperlegible-BoldItalic.ttf", "https://fonts.gstatic.com/s/atkinsonhyperlegible/v12/9Bt93C1KxNDXMspQ1lPyU89-1h6ONRlW45G056qRdiWK.ttf", "3e57ae441c7bec55aa9924b6442bc7b870087eeee32f0dbc06feca6d2ebb77e8"},
		{"AtkinsonHyperlegible-Regular.ttf", "https://fonts.gstatic.com/s/atkinsonhyperlegible/v12/9Bt23C1KxNDXMspQ1lPyU89-1h6ONRlW45GE5Q.ttf", "daa4fc7275d21266748afad0563d8f57e075933686ca6995f06ed8619e99e9e4"},
		{"AtkinsonHyperlegible-Bold.ttf", "https://fonts.gstatic.com/s/atkinsonhyperlegible/v12/9Bt73C1KxNDXMspQ1lPyU89-1h6ONRlW45G8WbcNcw.ttf", "b5d9490cf95d925a28ab7b1560e76385134c9bca6cd2d83eee1e51d8c7b1295f"},
		{"OFL.txt", "https://raw.githubusercontent.com/google/fonts/ba5b6e57f9ba58c967fbe54dafb5eaa12fcc77c9/ofl/atkinsonhyperlegible/OFL.txt", "f32d22b3908fcad2c86a74000614ec22e6a7f66ea7e867e616026a27aebdc143"},
	}},
	{"smit-book", "Source Serif 4", "books and long reading", []File{
		{"SourceSerif4-Italic.ttf", "https://fonts.gstatic.com/s/sourceserif4/v15/vEF02_tTDB4M7-auWDN0ahZJW1ge6NmXpVAHV83Bfb_US2D2QYxoUKIkn98pRl9dCw.ttf", "eb04ae6974781ab7145f7ea57838bf0248b6fc0280a5a5e803c1b56f687e7621"},
		{"SourceSerif4-BoldItalic.ttf", "https://fonts.gstatic.com/s/sourceserif4/v15/vEF02_tTDB4M7-auWDN0ahZJW1ge6NmXpVAHV83Bfb_US2D2QYxoUKIkn98poVhdCw.ttf", "c1ad73c368fd9ae22df53fbd75ee3b81d9900885a607491586fe182584b03a13"},
		{"SourceSerif4-Regular.ttf", "https://fonts.gstatic.com/s/sourceserif4/v15/vEFy2_tTDB4M7-auWDN0ahZJW3IX2ih5nk3AucvUHf6OAVIJmeUDygwjihdqrhw.ttf", "f01900495012279f1e95d721c59363395eeffb79ef806eaa4dfa8bd923ccec0b"},
		{"SourceSerif4-Bold.ttf", "https://fonts.gstatic.com/s/sourceserif4/v15/vEFy2_tTDB4M7-auWDN0ahZJW3IX2ih5nk3AucvUHf6OAVIJmeUDygwjivBtrhw.ttf", "0efc0b44578e439999fc8654670925d7abc22d17b557588487acd673ff07c068"},
		{"OFL.txt", "https://raw.githubusercontent.com/google/fonts/ba5b6e57f9ba58c967fbe54dafb5eaa12fcc77c9/ofl/sourceserif4/OFL.txt", "5f94c3fd3a23131a417ab5a0c8452de57e70c3cfb9f604d88241f7065ebf9fd9"},
	}},
	{"smit-headline", "Montserrat", "flyers, menus and covers", []File{
		{"Montserrat-Italic.ttf", "https://fonts.gstatic.com/s/montserrat/v31/JTUFjIg1_i6t8kCHKm459Wx7xQYXK0vOoz6jq6R9aX8.ttf", "afb8986a68a0d5189122bd11ed236bd4087abb2b4415b5df1e2bc2579f5d1241"},
		{"Montserrat-BoldItalic.ttf", "https://fonts.gstatic.com/s/montserrat/v31/JTUFjIg1_i6t8kCHKm459Wx7xQYXK0vOoz6jq0N6aX8.ttf", "24ffadc3cd172e73f8205c11b3136baf8daec40b97855eb710c8c5074747eb1b"},
		{"Montserrat-Regular.ttf", "https://fonts.gstatic.com/s/montserrat/v31/JTUHjIg1_i6t8kCHKm4532VJOt5-QNFgpCtr6Ew-.ttf", "84f3d3275dfb159dd311c61828fd754a82ec31c377120518e2cd3e7d34394e96"},
		{"Montserrat-Bold.ttf", "https://fonts.gstatic.com/s/montserrat/v31/JTUHjIg1_i6t8kCHKm4532VJOt5-QNFgpCuM70w-.ttf", "247f052d2f5b84a5bbe7831c3b08a71ca391ff54f1dfb9be88a3d3da569e3a38"},
		{"OFL.txt", "https://raw.githubusercontent.com/google/fonts/ba5b6e57f9ba58c967fbe54dafb5eaa12fcc77c9/ofl/montserrat/OFL.txt", "8b7141c03fa4f8d44e6345d5d4931709290f0f67875e452e95ac1fd3a027802e"},
	}},
	{"smit-code", "JetBrains Mono", "code", []File{
		{"JetBrainsMono-Italic.ttf", "https://fonts.gstatic.com/s/jetbrainsmono/v24/tDba2o-flEEny0FZhsfKu5WU4xD-IQ-PuZJJXxfpAO-LflOQ.ttf", "f3ad0f703a734b38b49b3ee2d8121ef2718fba185198c3482e81a618272cb4af"},
		{"JetBrainsMono-BoldItalic.ttf", "https://fonts.gstatic.com/s/jetbrainsmono/v24/tDba2o-flEEny0FZhsfKu5WU4xD-IQ-PuZJJXxfpAO9seVOQ.ttf", "cc17f1489da4f8a376839e183f61c8e5256d0a974aaa99a196c847455b6116d0"},
		{"JetBrainsMono-Regular.ttf", "https://fonts.gstatic.com/s/jetbrainsmono/v24/tDbY2o-flEEny0FZhsfKu5WU4zr3E_BX0PnT8RD8yKxjPQ.ttf", "44ce4a84f20d60f24539bd0cef11f79c29e38609e0f8adf18551c9794a5d9dc3"},
		{"JetBrainsMono-Bold.ttf", "https://fonts.gstatic.com/s/jetbrainsmono/v24/tDbY2o-flEEny0FZhsfKu5WU4zr3E_BX0PnT8RD8L6tjPQ.ttf", "a1d92abc6b02a87faed23d98067ab1027e8e95242fd7c9978a072ea383b89d1a"},
		{"OFL.txt", "https://raw.githubusercontent.com/google/fonts/ba5b6e57f9ba58c967fbe54dafb5eaa12fcc77c9/ofl/jetbrainsmono/OFL.txt", "b2fe5e8987594e9ffd1d2ca52a2f5d73eb8335243893c5d6254b5ad69269591d"},
	}},
}

// Extra is the extra fonts: more good ones, each the version Google Fonts has on the day.
var Extra = []Font{
	{Family: "Source Sans 3", Use: "most things"},
	{Family: "Open Sans", Use: "most things"},
	{Family: "Lato", Use: "most things"},
	{Family: "Roboto", Use: "most things"},
	{Family: "IBM Plex Sans", Use: "most things"},
	{Family: "EB Garamond", Use: "books and long reading"},
	{Family: "Crimson Pro", Use: "books and long reading"},
	{Family: "Poppins", Use: "flyers, menus and covers"},
	{Family: "Oswald", Use: "flyers, menus and covers"},
	{Family: "IBM Plex Mono", Use: "code"},
}

// Find is the font of the basic set with this easy name or family.
func Find(name string) (Font, bool) {
	for _, f := range Set {
		if strings.EqualFold(f.Name, name) || strings.EqualFold(f.Family, name) {
			return f, true
		}
	}
	return Font{}, false
}

// Family is the family an easy name stands for; any other name is returned as it is.
func Family(name string) string {
	if f, ok := Find(name); ok {
		return f.Family
	}
	return name
}

// SetNames lists the basic set in words: each easy name with its font.
func SetNames() string {
	var names []string
	for _, f := range Set {
		names = append(names, f.Name+" ("+f.Family+")")
	}
	return strings.Join(names, ", ")
}

// GetCommand is the command that downloads a font.
func GetCommand(name string) string {
	if strings.Contains(name, " ") {
		name = `"` + name + `"`
	}
	return "smitten install fonts " + name
}

// Fetch reads one address. Tests put another in its place, so they never use the network.
var Fetch = func(address string) ([]byte, error) {
	resp, err := (&http.Client{Timeout: time.Minute}).Get(address)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &statusError{resp.StatusCode, address}
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

type statusError struct {
	code    int
	address string
}

func (e *statusError) Error() string { return fmt.Sprintf("%s answered %d", e.address, e.code) }

// ErrUnknown says that Google Fonts has no font of the name asked for.
var ErrUnknown = errors.New("Google Fonts has no font of that name")

// Got says what Get did.
type Got struct {
	Folder string
	Have   bool // the font was there already, so nothing was downloaded
	Newer  bool // the file of the basic set is gone, so this is the version Google has today
}

// Get downloads a font into a folder of its own in dir. It takes a name of the basic set or the name of
// any font on Google Fonts. A font is written whole or not at all.
func Get(name, dir string) (got Got, err error) {
	f, basic := Find(name)
	if !basic {
		f = Font{Family: strings.Join(strings.Fields(name), " ")}
	}
	folder := filepath.Join(dir, strings.ReplaceAll(strings.ToLower(f.Family), " ", "-"))
	if _, err := os.Stat(folder); err == nil {
		return Got{Folder: folder, Have: true}, nil
	}
	if !basic {
		if f.Files, err = look(f.Family); err != nil {
			return Got{}, err
		}
	}
	data, err := readAll(f.Files)
	var gone *statusError
	if basic && errors.As(err, &gone) { // an address of the list went stale: ask by name
		if f.Files, err = look(f.Family); err == nil {
			data, err = readAll(f.Files)
		}
		got.Newer = true
	}
	if err != nil {
		return Got{}, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Got{}, err
	}
	tmp, err := os.MkdirTemp(dir, ".download-")
	if err != nil {
		return Got{}, err
	}
	defer os.RemoveAll(tmp)
	for i, x := range f.Files {
		if err := os.WriteFile(filepath.Join(tmp, x.Name), data[i], 0o644); err != nil {
			return Got{}, err
		}
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return Got{}, err
	}
	got.Folder = folder
	return got, os.Rename(tmp, folder)
}

// readAll downloads the files at the same time.
func readAll(files []File) ([][]byte, error) {
	data := make([][]byte, len(files))
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	for i, x := range files {
		wg.Add(1)
		go func() {
			defer wg.Done()
			data[i], errs[i] = read(x)
		}()
	}
	wg.Wait()
	return data, errors.Join(errs...)
}

// read downloads a file and checks that it is the one meant: by its sum, or for a font outside the
// basic set by how a font file starts.
func read(f File) ([]byte, error) {
	b, err := Fetch(f.URL)
	if err != nil {
		return nil, err
	}
	if f.SHA256 != "" {
		if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != f.SHA256 {
			return nil, fmt.Errorf("%s is not the file smitten expects", f.URL)
		}
	} else if strings.HasSuffix(f.Name, ".ttf") && !strings.HasPrefix(string(b), "\x00\x01\x00\x00") && !strings.HasPrefix(string(b), "OTTO") && !strings.HasPrefix(string(b), "true") {
		return nil, fmt.Errorf("%s is not a font file", f.URL)
	}
	return b, nil
}

var (
	faceRe   = regexp.MustCompile(`(?s)@font-face \{(.*?)\}`)
	styleRe  = regexp.MustCompile(`font-style: (normal|italic)`)
	weightRe = regexp.MustCompile(`font-weight: (\d+)`)
	urlRe    = regexp.MustCompile(`url\((https://fonts\.gstatic\.com/[^)\s]+\.(?:ttf|otf))\)`)
)

// look asks Google Fonts for the files of a family: regular, bold and both italics, or as many of
// them as the font has. It adds the license when Google's list of fonts holds one.
func look(family string) ([]File, error) {
	var css []byte
	var err error
	for _, faces := range []string{":ital,wght@0,400;0,700;1,400;1,700", ":wght@400;700", ":ital@0;1", ""} {
		css, err = Fetch("https://fonts.googleapis.com/css2?family=" + url.QueryEscape(family) + faces)
		var se *statusError
		if err == nil || !errors.As(err, &se) || (se.code != http.StatusBadRequest && se.code != http.StatusNotFound) {
			break
		}
	}
	if err != nil {
		var se *statusError
		if errors.As(err, &se) && (se.code == http.StatusBadRequest || se.code == http.StatusNotFound) {
			return nil, ErrUnknown
		}
		return nil, err
	}
	short := strings.ReplaceAll(family, " ", "")
	var files []File
	for _, m := range faceRe.FindAllStringSubmatch(string(css), -1) {
		style, weight, address := styleRe.FindStringSubmatch(m[1]), weightRe.FindStringSubmatch(m[1]), urlRe.FindStringSubmatch(m[1])
		if style == nil || weight == nil || address == nil {
			return nil, fmt.Errorf("the answer of Google Fonts for %q is not one smitten can read", family)
		}
		files = append(files, File{Name: short + "-" + weight[1] + strings.TrimPrefix(style[1], "normal") + ".ttf", URL: address[1]})
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("the answer of Google Fonts for %q is not one smitten can read", family)
	}
	for _, l := range []string{"ofl/%s/OFL.txt", "apache/%s/LICENSE.txt", "ufl/%s/UFL.txt"} {
		u := "https://raw.githubusercontent.com/google/fonts/main/" + fmt.Sprintf(l, url.PathEscape(strings.ToLower(short)))
		if _, err := Fetch(u); err == nil {
			return append(files, File{Name: l[strings.LastIndex(l, "/")+1:], URL: u}), nil
		}
	}
	return files, nil
}
