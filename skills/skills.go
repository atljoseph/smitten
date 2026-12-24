// Package skills embeds the product's skills, so a binary built with go install carries them:
// docsmith skills list and show read them from here. The files beside this file are
// the only copy of each skill.
package skills

import (
	"embed"
	"regexp"
	"sort"
	"strings"
)

//go:embed *.md
var files embed.FS

// Rules is the text every skill relies on: the rules that hold in all of them and what "the old
// file" is. It is written once, in shared/rules.md, and skills show prints it after the skills it
// names, since an agent reads one skill at a time and nothing sits beside it.
//
//go:embed shared/rules.md
var Rules string

// Skill is one skill: its file in skills, the name and description of its front matter,
// and the text of its markdown.
type Skill struct {
	Folder      string
	Name        string
	Description string
	Text        string
}

var (
	frontRe = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)
	nameRe  = regexp.MustCompile(`(?m)^name:\s*(.+?)\s*$`)
	descRe  = regexp.MustCompile(`(?m)^description:\s*(.+?)\s*$`)
)

// All returns every skill, sorted by file name. README.md is the folder's note to
// developers, not a skill: the embed carries it, All() does not return it.
func All() []Skill {
	ents, err := files.ReadDir(".")
	if err != nil {
		return nil
	}
	var out []Skill
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Name() == "README.md" {
			continue
		}
		b, err := files.ReadFile(e.Name())
		if err != nil {
			continue
		}
		s := Skill{Folder: strings.TrimSuffix(e.Name(), ".md"), Text: string(b)}
		if fm := frontRe.FindStringSubmatch(s.Text); fm != nil {
			if m := nameRe.FindStringSubmatch(fm[1]); m != nil {
				s.Name = m[1]
			}
			if m := descRe.FindStringSubmatch(fm[1]); m != nil {
				s.Description = m[1]
			}
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Folder < out[j].Folder })
	return out
}

// Find returns the skill called name: its front-matter name (docsmith-export) or the part after
// "docsmith-" (export).
func Find(name string) (Skill, bool) {
	for _, s := range All() {
		if name == s.Name || "docsmith-"+name == s.Name {
			return s, true
		}
	}
	return Skill{}, false
}
