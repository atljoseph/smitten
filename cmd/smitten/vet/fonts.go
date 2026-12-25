package vet

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/cli"
	"smitten/internal/fonts"
	"smitten/internal/rules"
	"smitten/internal/settings"
	"smitten/internal/themeinfo"
	"smitten/internal/tools"
)

// checkFonts looks up each font the text setting, a workspace theme and the author files name. One
// found nowhere is missing-font. One that only this computer has is fine to use, so it is no finding:
// a note on stderr says what it means.
func (v *vetter) checkFonts(h tools.Home, c cli.IO) []rules.Finding {
	if v.typst == "" {
		return nil
	}
	type use struct{ font, file string }
	var uses []use
	set := v.res.Settings.Text.Font
	if set != nil {
		l := v.res.Layers
		file := ""
		for _, x := range []*settings.Layer{l.User, l.Workspace, l.Doc, l.Manuscript} {
			if x != nil && x.Text != nil && x.Text.Font != nil {
				file = x.Label
			}
		}
		uses = append(uses, use{*set, file})
	}
	theme := v.res.Settings.Theme
	if dir, from := settings.ThemeDir(v.ws, v.themes, theme); from == "workspace" {
		b, _ := os.ReadFile(filepath.Join(dir, "template.typ"))
		for _, f := range themeinfo.Fonts(string(b)) {
			uses = append(uses, use{f, settings.WorkspaceThemeFile(v.ws, theme, "template.typ")})
		}
	}
	for _, file := range v.p.Files {
		if text, err := assemble.ReadText(file); err == nil {
			for _, f := range themeinfo.Fonts(text) {
				uses = append(uses, use{f, v.label(file)})
			}
		}
	}
	if len(uses) == 0 {
		return nil
	}
	find := themeinfo.NewFinder(h, v.ws)
	if !find.OK() {
		return nil
	}
	anywhere := func() string {
		return "put its font file in the workspace's fonts/ folder, or use one that is there: " + strings.Join(find.Families(""), ", ")
	}
	var out []rules.Finding
	noted := map[string]bool{}
	for _, u := range uses {
		where := find.Where(u.font)
		basic, isBasic := fonts.Find(u.font)
		if where == themeinfo.NotFound {
			fix := "to fix it, get it from Google Fonts if it is there, with: " + fonts.GetCommand(u.font) + "; or " + anywhere()
			if isBasic && !strings.EqualFold(u.font, basic.Family) {
				fix = fmt.Sprintf("the easy names work only in the text setting, so write %q here", basic.Family)
			} else if isBasic {
				fix = "to download it: " + fonts.GetCommand(basic.Name)
			}
			out = append(out, rules.Finding{Rule: rules.MissingFont, File: u.file,
				Message: fmt.Sprintf("the font %q was not found, so another font is used; %s", u.font, fix)})
			continue
		}
		if noted[strings.ToLower(u.font)] {
			continue
		}
		noted[strings.ToLower(u.font)] = true
		if where == themeinfo.InComputer {
			fix := anywhere()
			if isBasic {
				fix = "run: " + fonts.GetCommand(basic.Name)
			}
			c.Errf("note: %s: the font %q comes from this computer, so the document may look different on another one. To make it the same everywhere, %s", u.file, u.font, fix)
		} else if where == themeinfo.InTypst && set != nil && u.font == *set && slices.ContainsFunc(v.res.Settings.FormatNames(), func(f string) bool { return f == "html" || f == "epub" }) {
			c.Errf("note: %s: the pdf carries the font %q, but the html and epub cannot: a reader without it sees another font.", u.file, u.font)
		}
	}
	return out
}
