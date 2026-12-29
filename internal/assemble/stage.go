package assemble

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"smitten/internal/qr"
	"smitten/internal/settings"
)

// MainTyp is the generated _main.typ of the stage folder. The text setting comes after the theme, so
// it wins over what the theme sets, and before the manuscript, so the author's own rules win over it.
func MainTyp(t settings.TextStyle) string {
	return `#import "/_theme/template.typ": conf
#show: conf.with(json("/_smitten/settings.json"))
` + textRules(t) + `#include "/manuscript.typ"
`
}

// FallbackFonts draw what the font of the text setting lacks. Typst carries both inside itself.
var FallbackFonts = []string{"Libertinus Serif", "DejaVu Sans Mono"}

// textRules is the text setting as Typst set rules. The values were checked when they were read.
func textRules(t settings.TextStyle) string {
	var b strings.Builder
	if t.Font != nil {
		fmt.Fprintf(&b, "#set text(font: (%q, %q, %q))\n", *t.Font, FallbackFonts[0], FallbackFonts[1])
	}
	for level, s := range t.Sizes() {
		if s.Value == nil {
			continue
		}
		if level > 0 {
			fmt.Fprintf(&b, "#show heading.where(level: %d): ", level)
		} else {
			b.WriteString("#")
		}
		fmt.Fprintf(&b, "set text(size: %s)\n", *s.Value)
	}
	return b.String()
}

// Stage builds the folder Typst compiles in, at dir. It holds copies of the author files
// (each with the lib import added as line 1), every image of the declared aliases under
// /<alias>/, _smitten/lib.typ and settings.json (the theme's argument), the theme under
// /_theme/, and _main.typ. Typst is run with --root on it, so nothing outside it can be read.
// files are the absolute author files, as Scan lists them. The lib panics on an unknown pic.
func Stage(dir string, res *settings.Resolved, files []string, themeDir string, themeSettings any) error {
	for _, f := range files {
		text, err := ReadText(f)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(res.VersionDir, f)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(dir, rel), "#import \""+LibPath+"\": pic, qr, go, todo, swatch, landscape, cover, inner-cover, inner-cover-opposite\n"+text); err != nil {
			return err
		}
	}
	imgs := ImageFiles(res.Aliases)
	qrs, err := qrSourcesOf(files, res.Settings.Links)
	if err != nil {
		return err
	}
	for _, u := range qrs {
		for file, encode := range map[string]func(string) ([]byte, error){QRFile(u): qr.Encode, QRBareFile(u): qr.EncodeBare} {
			png, err := encode(u)
			if err != nil {
				return err
			}
			if err := writeFile(filepath.Join(dir, filepath.FromSlash(file)), string(png)); err != nil {
				return err
			}
		}
	}
	for _, im := range imgs {
		if err := copyFile(im.Abs, filepath.Join(dir, im.Alias, filepath.FromSlash(im.Rel))); err != nil {
			return fmt.Errorf("cannot copy the image %s/%s: %w", im.Alias, im.Rel, err)
		}
	}
	if err := writeFile(filepath.Join(dir, "_smitten", "lib.typ"), Lib(imgs, qrs, res.Settings.Links, qrSizeOf(res), imageWidthOf(res), captionsOf(res), true)); err != nil {
		return err
	}
	sb, err := json.MarshalIndent(themeSettings, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "_smitten", "settings.json"), string(sb)); err != nil {
		return err
	}
	if err := copyTree(themeDir, filepath.Join(dir, "_theme")); err != nil {
		return fmt.Errorf("cannot copy the theme: %w", err)
	}
	return writeFile(filepath.Join(dir, "_main.typ"), MainTyp(res.Settings.Text))
}

// qrSourcesOf lists the URL of every qr("...") call, a link name resolved through links, in the author files.
func qrSourcesOf(files []string, links map[string]string) ([]string, error) {
	var out []string
	for _, f := range files {
		text, err := ReadText(f)
		if err != nil {
			return nil, err
		}
		out = append(out, QRURLs(text, links)...)
	}
	return out, nil
}

func writeFile(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func copyFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		return copyFile(p, filepath.Join(to, rel))
	})
}

var (
	typLoc    = regexp.MustCompile(`([\w./\-]+\.typ):(\d+):(\d+)`)
	typGutter = regexp.MustCompile(`^(\s*)(\d+)( │)`)
)

// TypstError turns Typst's error text back into what the author wrote: the stage folder is cut
// from paths, and a line number in an author file loses the import line the stage added.
func TypstError(stage, versionDir string, files []string, text string) string {
	author := map[string]bool{}
	for _, f := range files {
		if rel, err := filepath.Rel(versionDir, f); err == nil {
			author[filepath.ToSlash(rel)] = true
		}
	}
	text = strings.ReplaceAll(text, stage+string(filepath.Separator), "")
	var out []string
	cur := ""
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		line = typLoc.ReplaceAllStringFunc(line, func(m string) string {
			sub := typLoc.FindStringSubmatch(m)
			name := strings.TrimPrefix(sub[1], "./")
			if !author[name] {
				return m
			}
			n, _ := strconv.Atoi(sub[2])
			if strings.Contains(line, "┌─") {
				cur = name
			}
			return fmt.Sprintf("%s:%d:%s", name, n-1, sub[3])
		})
		if g := typGutter.FindStringSubmatch(line); g != nil && author[cur] {
			n, _ := strconv.Atoi(g[2])
			line = g[1] + strconv.Itoa(n-1) + line[len(g[1])+len(g[2]):]
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}
