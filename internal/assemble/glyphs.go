package assemble

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/internal/tools"
)

var (
	glyphMsg = regexp.MustCompile("the text `\"(.*)\"` could not be displayed with font `\"(.*)\"`")
	glyphEsc = regexp.MustCompile(`\\u\{([0-9a-fA-F]+)\}`)
	glyphLoc = regexp.MustCompile(`┌─ ([\w./\-]+\.typ):(\d+):(\d+)`)
)

// GlyphPDF is the file MissingGlyphs compiles to, in its folder.
const GlyphPDF = "glyphs.pdf"

// MissingGlyphs builds the stage folder and compiles it with Typst.s
// PDF/A-2b check turned on, which is the one mode where Typst reports a character no font in
// reach can draw (a plain compile prints nothing and puts a boxed "?" in the page). Each report
// becomes a missing-glyph finding naming the file, line and character. The compile's pdf is
// left in dir as GlyphPDF, and is there only when every character could be drawn. A document Typst cannot
// compile at all gives an error.
func MissingGlyphs(typst string, env, fontDirs []string, dir string, res *settings.Resolved, files []string, themeDir string, themeSettings any) ([]rules.Finding, error) {
	if err := Stage(dir, res, files, themeDir, themeSettings); err != nil {
		return nil, err
	}
	qrs, err := qrSourcesOf(files, res.Settings.Links)
	if err != nil {
		return nil, err
	}
	if err := writeFile(filepath.Join(dir, "_smitten", "lib.typ"), strings.Replace(Lib(ImageFiles(res.Aliases), qrs, res.Settings.Links, qrSizeOf(res), imageWidthOf(res), captionsOf(res), false)+coverCalls, pandocPages, "", 1)); err != nil {
		return nil, err
	}
	args := []string{"compile", "--root", ".", "--pdf-standard", "a-2b"}
	args = append(args, tools.FontArgs(fontDirs)...)
	args = append(args, "_main.typ", GlyphPDF)
	_, stderr, runErr := tools.Run(typst, args, dir, env, nil)
	text := TypstError(dir, res.VersionDir, files, string(stderr))
	var out []rules.Finding
	lines := splitLines(text)
	for i, l := range lines {
		m := glyphMsg.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		file, line := "_main.typ", 0
		for _, next := range lines[i+1 : min(i+4, len(lines))] {
			if loc := glyphLoc.FindStringSubmatch(next); loc != nil {
				file = loc[1]
				line, _ = strconv.Atoi(loc[2])
				break
			}
		}
		// Typst writes a character it cannot show as \u{...}
		ch := glyphEsc.ReplaceAllStringFunc(m[1], func(e string) string {
			n, _ := strconv.ParseInt(glyphEsc.FindStringSubmatch(e)[1], 16, 32)
			return string(rune(n))
		})
		out = append(out, rules.Finding{Rule: rules.MissingGlyph, File: file,
			Message: fmt.Sprintf("line %d: no font can draw %s (%s), so the PDF shows a boxed ?", line, ch, codePoints(ch))})
	}
	if len(out) == 0 && runErr != nil && !glyphMsg.MatchString(text) {
		return nil, fmt.Errorf("typst could not compile the document: %v\n%s", runErr, text)
	}
	return out, nil
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// codePoints writes the code points of s as U+XXXX, so an invisible character can be found.
func codePoints(s string) string {
	out := ""
	for _, r := range s {
		if out != "" {
			out += " "
		}
		out += fmt.Sprintf("U+%04X", r)
	}
	return out
}
