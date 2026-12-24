package settings

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"

	"docsmith/internal/names"
	"docsmith/internal/pagetext"
	"docsmith/internal/rules"
)

// templateNameRe is what a page.header or page.footer string must look like to be read as the name
// of a template: lowercase letters, digits and hyphens. Any other string is the text itself.
var templateNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// IsTemplateName says whether a page.header or page.footer string is read as a template name.
func IsTemplateName(s string) bool { return templateNameRe.MatchString(s) }

// Template is one named header or footer: the text of page.header or page.footer, from the
// built-ins or from the headers or footers of the workspace's work.smith.json.
type Template struct {
	Name string
	Text Text
	// From is "built-in" or "workspace".
	From string
	// Replaces is set for a workspace template with a built-in's name.
	Replaces bool
}

// Compact is the template as written in a settings file, on one line.
func (t Template) Compact() string {
	b, _ := json.Marshal(t.Text)
	return string(b)
}

// templates is the map a layer keeps for a kind.
func (l *Layer) templates(kind string) map[string]Text {
	if l == nil {
		return nil
	}
	if kind == pagetext.Headers {
		return l.Headers
	}
	return l.Footers
}

// BuiltInTemplate reads the built-in template of that kind and name.
func BuiltInTemplate(kind, name string) (Template, bool) {
	b, ok := pagetext.Get(kind, name)
	if !ok {
		return Template{}, false
	}
	var t Text
	if err := json.Unmarshal(b, &t); err != nil {
		return Template{}, false
	}
	return Template{Name: name, Text: t, From: "built-in"}, true
}

// FindTemplate finds a template by name: the workspace layer's first, else the built-in of that
// name, so a workspace template with a built-in's name replaces it. ws may be nil.
func FindTemplate(ws *Layer, kind, name string) (Template, bool) {
	if t, ok := ws.templates(kind)[name]; ok {
		_, builtIn := pagetext.Get(kind, name)
		return Template{Name: name, Text: t, From: "workspace", Replaces: builtIn}, true
	}
	return BuiltInTemplate(kind, names.Current(kind, name))
}

// Templates lists the templates a workspace layer sees: the built-ins by name, then its own by name.
func Templates(ws *Layer, kind string) (builtIn, own []Template) {
	for _, n := range pagetext.Names(kind) {
		if t, ok := BuiltInTemplate(kind, n); ok {
			builtIn = append(builtIn, t)
		}
	}
	mine := ws.templates(kind)
	names := make([]string, 0, len(mine))
	for n := range mine {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t, _ := FindTemplate(ws, kind, n)
		own = append(own, t)
	}
	return builtIn, own
}

// applyTemplates replaces a page.header or page.footer that is the name of a template with that
// template's text. A name that is in neither the workspace's work.smith.json nor the built-ins is
// unknown-template.
func applyTemplates(ws, l *Layer) []rules.Finding {
	if l.Page == nil {
		return nil
	}
	var fs []rules.Finding
	for _, k := range []struct {
		kind, one string
		text      **Text
	}{{pagetext.Headers, "header", &l.Page.Header}, {pagetext.Footers, "footer", &l.Page.Footer}} {
		t := *k.text
		if t == nil || t.Off || t.Parts != nil || !templateNameRe.MatchString(t.Value) {
			continue
		}
		found, ok := FindTemplate(ws, k.kind, t.Value)
		if !ok {
			fs = append(fs, rules.Finding{Rule: rules.UnknownTemplate, File: l.Label,
				Message: fmt.Sprintf("%s %q is neither in %s of work.smith.json nor built in", k.one, t.Value, k.kind)})
			continue
		}
		text := found.Text
		text.Template = t.Value
		*k.text = &text
	}
	return fs
}
