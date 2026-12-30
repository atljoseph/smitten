// Package settings reads the config files, runs the settings cascade, finds the workspace
// and resolves asset aliases.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"smitten/internal/jsonc"
	"smitten/internal/ordjson"
	"smitten/internal/review"
	"smitten/internal/rules"
)

// Level is one place a config file can sit in the cascade.
type Level int

const (
	BuiltIn Level = iota
	User
	Workspace
	Doc
	Manuscript
)

func (l Level) String() string {
	return [...]string{"built-in", "user", "workspace", "doc", "manuscript"}[l]
}

// allowed lists the top-level fields each level takes. Any other field is unknown-field.
var allowed = map[Level][]string{
	BuiltIn:    {"theme", "outDir", "formats"},
	User:       {"workspaces", "systems", "default", "openCmdDefault", "preview", "assets", "install", "theme", "page", "text", "reviewerDispositionDefault", "reviewerWeightDefault", "web", "formats"},
	Workspace:  {"theme", "srcDir", "outDir", "rolesDir", "themesDir", "headers", "footers", "assets", "page", "colors", "text", "iterator", "reviewerDispositionDefault", "reviewerWeightDefault", "web", "formats"},
	Doc:        {"current", "assets", "theme", "page", "text", "iterator", "reviewerDispositionDefault", "reviewerWeightDefault", "formats"},
	Manuscript: {"title", "theme", "reviewers", "proofreaders", "iterator", "reviewerDispositionDefault", "reviewerWeightDefault", "authors", "date", "assets", "page", "colors", "text", "qr", "image", "links", "formats"},
}

// OldOpen is the name openCmdDefault had until 0.0.38. A user file that still has it works, with a warning.
const OldOpen = "open"

// System is one agent tool a user adds to smitten install: Agent the file name of its agent file.
type System struct {
	Agent string `json:"agent"`
}

// Alias is one declared asset folder.
type Alias struct {
	Alias string `json:"alias"`
	Path  string `json:"path"`
}

// Text is a header or footer: a string, a list of 2 or 3 strings (left and right, or left,
// center and right), or false to turn it off. Parts is set only for a list.
type Text struct {
	Off   bool
	Value string
	Parts []string
	// Template is the name of the header or footer template this text was read from, when a
	// name in page was replaced by the template's text.
	Template string
}

// UnmarshalJSON takes a string, a list of 2 or 3 strings, or false.
func (t *Text) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		t.Value = s
		return nil
	}
	var p []string
	if err := json.Unmarshal(b, &p); err == nil && (len(p) == 2 || len(p) == 3) {
		t.Parts = p
		return nil
	}
	var f bool
	if err := json.Unmarshal(b, &f); err == nil && !f {
		t.Off = true
		return nil
	}
	return errors.New("must be a string, a list of 2 or 3 strings (left and right, or left, center and right), or false")
}

// MarshalJSON writes the text as it is written in a settings file: a string, a list or false.
func (t Text) MarshalJSON() ([]byte, error) {
	switch {
	case t.Off:
		return []byte("false"), nil
	case t.Parts != nil:
		return json.Marshal(t.Parts)
	}
	return json.Marshal(t.Value)
}

// Format is one entry of formats: its options, or false (nil here) to turn off a format that a less
// local level names.
type Format map[string]any

// UnmarshalJSON takes an object or false.
func (f *Format) UnmarshalJSON(b []byte) error {
	var on bool
	if string(b) != "null" && json.Unmarshal(b, &on) == nil && !on {
		*f = nil
		return nil
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		return errors.New("a formats entry must be an object of options, such as {}, or false to turn the format off")
	}
	if m == nil { // null
		m = map[string]any{}
	}
	*f = m
	return nil
}

// MarshalJSON writes the entry as it is written in a settings file: an object or false.
func (f Format) MarshalJSON() ([]byte, error) {
	if f == nil {
		return []byte("false"), nil
	}
	return json.Marshal(map[string]any(f))
}

// Page is the page object: header and footer text and the pages left bare.
type Page struct {
	Header *Text     `json:"header,omitempty"`
	Footer *Text     `json:"footer,omitempty"`
	Skip   *[]string `json:"skip,omitempty"`
}

// Colors are the theme colours a document can carry over from its source: the accent for the
// header and footer rule, the table header row's fill and text, the table rule, the To-do note's
// bar and the code block fill, each "#rrggbb"; and Named, the swatches a section writes as
// #swatch("name"), name to "#rrggbb".
type Colors struct {
	Accent          *string           `json:"accent,omitempty"`
	TableHeader     *string           `json:"tableHeader,omitempty"`
	TableHeaderText *string           `json:"tableHeaderText,omitempty"`
	TableRule       *string           `json:"tableRule,omitempty"`
	Note            *string           `json:"note,omitempty"`
	CodeFill        *string           `json:"codeFill,omitempty"`
	Named           map[string]string `json:"named,omitempty"`
}

// TextStyle is the text object: Font is the family of the body and the headings, Size the size of the
// body text and H1 to H3 the sizes of the first three heading levels. A key left out leaves the theme's own.
type TextStyle struct {
	Font *string `json:"font,omitempty"`
	Size *string `json:"size,omitempty"`
	H1   *string `json:"h1,omitempty"`
	H2   *string `json:"h2,omitempty"`
	H3   *string `json:"h3,omitempty"`
}

// Sizes are the sizes with the name of each key.
func (t TextStyle) Sizes() []struct {
	Key   string
	Value *string
} {
	return []struct {
		Key   string
		Value *string
	}{{"size", t.Size}, {"h1", t.H1}, {"h2", t.H2}, {"h3", t.H3}}
}

// QR is the qr object: Size is the width of a QR code that names none, a Typst length. CaptionSize is
// the font size of the caption under a code, a Typst length (unset, it follows the code's width);
// CaptionWrap says whether the caption wraps inside the code's width (unset, it does); CaptionWidth is the width it
// wraps at instead, a Typst length that may be wider than the code; CaptionAlign is "left" or "center" (unset, center).
// The Label fields are the old names of the same four, from when the text under a code was called a label: the Caption field wins when both are set.
type QR struct {
	Size         *string `json:"size,omitempty"`
	CaptionSize  *string `json:"captionSize,omitempty"`
	CaptionWrap  *bool   `json:"captionWrap,omitempty"`
	CaptionWidth *string `json:"captionWidth,omitempty"`
	CaptionAlign *string `json:"captionAlign,omitempty"`
	LabelSize    *string `json:"labelSize,omitempty"`
	LabelWrap    *bool   `json:"labelWrap,omitempty"`
	LabelWidth   *string `json:"labelWidth,omitempty"`
	LabelAlign   *string `json:"labelAlign,omitempty"`
}

// Image is the image object: Width is the width of a picture that names no size, a Typst length
// or a percent. The Caption fields are the four of QR for the caption of a picture shown as a figure.
type Image struct {
	Width        *string `json:"width,omitempty"`
	CaptionSize  *string `json:"captionSize,omitempty"`
	CaptionWrap  *bool   `json:"captionWrap,omitempty"`
	CaptionWidth *string `json:"captionWidth,omitempty"`
	CaptionAlign *string `json:"captionAlign,omitempty"`
}

// Web is the web object: Robots false brings in a website without asking its robots.txt.
type Web struct {
	Robots *bool `json:"robots,omitempty"`
}

var (
	percentRe = regexp.MustCompile(`^([0-9]+(\.[0-9]+)?|\.[0-9]+)%$`)
	lengthRe  = regexp.MustCompile(`^([0-9]+(\.[0-9]+)?|\.[0-9]+)(pt|mm|cm|in|em)$`)
	// a text size is a fixed length: em would mean one thing in the pdf and another in the html
	textSizeRe = regexp.MustCompile(`^([0-9]+(\.[0-9]+)?|\.[0-9]+)(pt|mm|cm|in)$`)
	// a font's name goes into Typst code and a style sheet, so it holds nothing that ends a string
	fontNameRe = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N} ._+&'-]*$`)
	hexColor   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	swatchKey  = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	linkName   = regexp.MustCompile(`^[a-z0-9-]+$`)
)

// Layer is one config file, read. Pointer and nil fields say what the file set. One shape
// serves every level; allowed says which fields a level may use.
type Layer struct {
	Theme *string `json:"theme,omitempty"`
	// Headers and Footers are the workspace's own header and footer templates, name to text.
	Headers map[string]Text   `json:"headers,omitempty"`
	Footers map[string]Text   `json:"footers,omitempty"`
	OutDir  *string           `json:"outDir,omitempty"`
	Page    *Page             `json:"page,omitempty"`
	Colors  *Colors           `json:"colors,omitempty"`
	Text    *TextStyle        `json:"text,omitempty"`
	QR      *QR               `json:"qr,omitempty"`
	Image   *Image            `json:"image,omitempty"`
	Links   map[string]string `json:"links,omitempty"`
	Formats map[string]Format `json:"formats,omitempty"`
	Preview map[string]string `json:"preview,omitempty"`
	Web     *Web              `json:"web,omitempty"`
	Assets  []Alias           `json:"assets,omitempty"`
	// Iterator is the name of the iterator role the edits are made as; "" is none.
	Iterator *string `json:"iterator,omitempty"`
	// ReviewerDispositionDefault is the temper of the reviewers whose own file sets none.
	ReviewerDispositionDefault *string `json:"reviewerDispositionDefault,omitempty"`
	// ReviewerWeightDefault is the weight of the reviewers whose own file sets none.
	ReviewerWeightDefault *string `json:"reviewerWeightDefault,omitempty"`

	// workspace
	SrcDir    *string `json:"srcDir,omitempty"`
	RolesDir  *string `json:"rolesDir,omitempty"`
	ThemesDir *string `json:"themesDir,omitempty"`
	// user
	Workspaces map[string]string `json:"workspaces,omitempty"`
	// Systems adds agent tools to smitten install: a name and its agent file name.
	Systems map[string]System `json:"systems,omitempty"`
	Default string            `json:"default,omitempty"`
	// OpenCmdDefault is the command that open runs for every file that preview names no command for,
	// with {file} for its path; "" is smitten's own choice.
	OpenCmdDefault string `json:"openCmdDefault,omitempty"`
	Install        string `json:"install,omitempty"`
	// doc
	Current string `json:"current,omitempty"`
	// manuscript
	Title     string   `json:"title,omitempty"`
	Reviewers []string `json:"reviewers,omitempty"`
	// Proofreaders maps a kind of iterate run to the name of the proofreader for it.
	Proofreaders map[string]string `json:"proofreaders,omitempty"`
	Authors      []string          `json:"authors,omitempty"`
	// Date is the version's release date, "YYYY-MM-DD": {date} in the header and footer.
	Date *string `json:"date,omitempty"`

	// Dir is the folder of the file, which relative asset paths are read from. Set by Read.
	Dir string `json:"-"`
	// Label is how findings name the file.
	Label string `json:"-"`
	// Found is false when the file was not there.
	Found bool `json:"-"`
}

// Read reads one config file at a level. A missing file is not an error and gives an empty
// layer with Found false. A file that does not parse is bad-json, a field the level does not
// take is unknown-field, and a bad value is bad-option; all three come back as findings.
func Read(path string, level Level, label string) (*Layer, []rules.Finding) {
	l := &Layer{Dir: filepath.Dir(path), Label: label}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return l, nil
		}
		return l, []rules.Finding{{Rule: rules.BadJSON, File: label, Message: err.Error()}}
	}
	l.Found = true
	return l, decode(b, level, label, l)
}

// ReadBytes is Read for content already in memory, such as the built-in file.
func ReadBytes(b []byte, level Level, label, dir string) (*Layer, []rules.Finding) {
	l := &Layer{Dir: dir, Label: label, Found: true}
	return l, decode(b, level, label, l)
}

func decode(b []byte, level Level, label string, l *Layer) []rules.Finding {
	var fs, moved []rules.Finding
	var oldOpen string
	var top map[string]json.RawMessage
	if err := json.Unmarshal(jsonc.Clean(b), &top); err != nil {
		return []rules.Finding{{Rule: rules.BadJSON, File: label, Message: err.Error()}}
	}
	ok := map[string]bool{}
	for _, k := range allowed[level] {
		ok[k] = true
	}
	var keys []string
	for k := range top {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if k == "preview" && level == Workspace { // a workspace could set it until 0.0.16
			moved = append(moved, rules.Finding{Rule: rules.MovedSetting, File: label,
				Message: "preview is not used here any more, so a workspace cannot pick the programs that run; move it to your own user.smit.json"})
			continue
		}
		if k == OldOpen && level == User { // the name of openCmdDefault until 0.0.38
			if json.Unmarshal(top[k], &oldOpen) != nil {
				return []rules.Finding{{Rule: rules.BadOption, File: label, Message: "open must be a command in quotes; it is now called openCmdDefault"}}
			}
			var err error
			if b, err = ordjson.Set(b, k, nil); err != nil {
				return []rules.Finding{{Rule: rules.BadJSON, File: label, Message: err.Error()}}
			}
			moved = append(moved, rules.Finding{Rule: rules.MovedSetting, File: label,
				Message: "open is now called openCmdDefault; the old name still works, but change it to the new one"})
			continue
		}
		if !ok[k] {
			fs = append(fs, rules.Finding{Rule: rules.UnknownField, File: label,
				Message: fmt.Sprintf("the key %q is not a setting at the %s level", k, level)})
		}
	}
	if len(fs) > 0 {
		return fs
	}
	if err := jsonc.Unmarshal(b, l); err != nil {
		return []rules.Finding{DecodeFinding(err, label)}
	}
	if level == Workspace {
		l.Preview = nil
	}
	if l.OpenCmdDefault == "" {
		l.OpenCmdDefault = oldOpen
	}
	return append(moved, validate(l, level, label)...)
}

// DecodeFinding turns a strict decode error into the finding the plan sets: a key the struct
// does not have is unknown-field, text that is not JSON is bad-json and a wrong type is
// bad-option.
func DecodeFinding(err error, label string) rules.Finding {
	switch {
	case jsonc.IsUnknownField(err):
		return rules.Finding{Rule: rules.UnknownField, File: label, Message: err.Error()}
	default:
		var se *json.SyntaxError
		if errors.As(err, &se) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return rules.Finding{Rule: rules.BadJSON, File: label, Message: err.Error()}
		}
		return rules.Finding{Rule: rules.BadOption, File: label, Message: err.Error()}
	}
}

// checkCaption reports a bad size, width or align of the caption options named prefix+Size and so on.
func checkCaption(prefix string, size, width, align *string, bad func(string, ...any)) {
	if size != nil && !lengthRe.MatchString(*size) {
		bad("%sSize %q is not a length: a number and pt, mm, cm, in or em, such as 9pt or 0.8em", prefix, *size)
	}
	if width != nil && !lengthRe.MatchString(*width) {
		bad("%sWidth %q is not a length: a number and pt, mm, cm, in or em, such as 6cm or 2.5in", prefix, *width)
	}
	if align != nil && *align != "left" && *align != "center" {
		bad("%sAlign %q is not left or center", prefix, *align)
	}
}

func validate(l *Layer, level Level, label string) []rules.Finding {
	var fs []rules.Finding
	bad := func(format string, a ...any) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf(format, a...)})
	}
	if level == Workspace {
		fs = append(fs, checkDirs(l, label)...)
	}
	if level == Manuscript && l.Title == "" {
		bad("title is required and is missing")
	}
	for k, v := range l.Formats {
		if !ValidFormat(k) {
			bad("formats key %q is not %s%s", k, FormatChoice(), WhyNoFormat(k))
			continue
		}
		if folder, has := v["folder"]; has {
			if _, ok := folder.(bool); k != "html" {
				bad("formats.%s.folder is not allowed: only html takes it", k)
			} else if !ok {
				bad("formats.html.folder must be true or false")
			}
		}
		if sheet, has := v["sheet"]; has {
			name, _ := sheet.(string)
			if _, ok := Sheets[name]; k != "pdf" {
				bad("formats.%s.sheet is not allowed: only pdf takes it", k)
			} else if !ok {
				bad("formats.pdf.sheet must be %s", SheetChoice())
			}
		}
		if _, has := v["page"]; !has {
			continue
		}
		if !PageFormat(k) {
			bad("formats.%s.page is not allowed: %s has no header or footer, so a page there would be ignored", k, k)
			continue
		}
		if p, err := FormatPage(v); err != nil {
			bad("formats.%s.page: %v", k, err)
		} else {
			checkSkip(p, fmt.Sprintf("formats.%s.page.skip", k), bad)
		}
	}
	for i, a := range l.Assets {
		if a.Alias == "" {
			bad("assets entry %d has no alias", i+1)
		} else if Reserved(a.Alias) {
			bad("the alias %q is reserved: smitten keeps sections and every name that starts with _ for its own folders", a.Alias)
		}
		if a.Path == "" {
			bad("assets entry %d has no path", i+1)
		}
	}
	if d := l.ReviewerDispositionDefault; d != nil && !review.ValidDisposition(*d) {
		bad("reviewerDispositionDefault must be %s, not %q", review.DispositionChoice(), *d)
	}
	if w := l.ReviewerWeightDefault; w != nil && !review.ValidWeight(*w) {
		bad("reviewerWeightDefault must be %s, not %q", review.WeightChoice(), *w)
	}
	if l.Date != nil {
		if _, err := time.Parse("2006-01-02", *l.Date); err != nil {
			bad("date %q is not a calendar date written YYYY-MM-DD", *l.Date)
		}
	}
	if l.Page != nil {
		checkSkip(*l.Page, "page.skip", bad)
	}
	checkTemplates(l.Headers, "headers", bad)
	checkTemplates(l.Footers, "footers", bad)
	if l.Text != nil {
		if f := l.Text.Font; f != nil && !ValidFontName(*f) {
			bad("text.font %q is not the name of a font, such as Inter", *f)
		}
		for _, s := range l.Text.Sizes() {
			if s.Value != nil && !textSizeRe.MatchString(*s.Value) {
				bad("text.%s %q is not a size: a number and pt, mm, cm or in, such as 11pt", s.Key, *s.Value)
			}
		}
	}
	if l.QR != nil && l.QR.Size != nil && !lengthRe.MatchString(*l.QR.Size) {
		bad("qr.size %q is not a length: a number and pt, mm, cm, in or em, such as 3cm or 1.25in", *l.QR.Size)
	}
	if l.QR != nil {
		checkCaption("qr.label", l.QR.LabelSize, l.QR.LabelWidth, l.QR.LabelAlign, bad)
		checkCaption("qr.caption", l.QR.CaptionSize, l.QR.CaptionWidth, l.QR.CaptionAlign, bad)
	}
	if l.Image != nil {
		checkCaption("image.caption", l.Image.CaptionSize, l.Image.CaptionWidth, l.Image.CaptionAlign, bad)
	}
	if l.Image != nil && l.Image.Width != nil && !lengthRe.MatchString(*l.Image.Width) && !percentRe.MatchString(*l.Image.Width) {
		bad("image.width %q is not a length or a percent: a number and pt, mm, cm, in, em or %%, such as 12cm or 80%%", *l.Image.Width)
	}
	linkNames := make([]string, 0, len(l.Links))
	for k := range l.Links {
		linkNames = append(linkNames, k)
	}
	sort.Strings(linkNames)
	for _, k := range linkNames {
		if !linkName.MatchString(k) {
			bad("links.%s: the name must be lower-case letters, digits and -, such as health-risk-factors", k)
		}
		if v := l.Links[k]; !strings.Contains(v, "://") {
			bad("links.%s %q is not a URL: it must hold ://, such as https://example.org/page", k, v)
		}
	}
	if l.Colors != nil {
		for _, c := range []struct {
			name string
			v    *string
		}{{"accent", l.Colors.Accent}, {"tableHeader", l.Colors.TableHeader}, {"tableHeaderText", l.Colors.TableHeaderText},
			{"tableRule", l.Colors.TableRule}, {"note", l.Colors.Note}, {"codeFill", l.Colors.CodeFill}} {
			if c.v != nil && !hexColor.MatchString(*c.v) {
				bad("colors.%s %q is not a colour written #rrggbb", c.name, *c.v)
			}
		}
		names := make([]string, 0, len(l.Colors.Named))
		for k := range l.Colors.Named {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			if !swatchKey.MatchString(k) {
				bad("colors.named name %q must be lower-case letters, digits and - and start with a letter", k)
			}
			if v := l.Colors.Named[k]; !hexColor.MatchString(v) {
				bad("colors.named.%s %q is not a colour written #rrggbb", k, v)
			}
		}
	}
	return fs
}

// ValidFontName reports whether v can be the name of a font.
func ValidFontName(v string) bool { return fontNameRe.MatchString(v) }

// ValidHexColor reports whether v is a colour written #rrggbb.
func ValidHexColor(v string) bool { return hexColor.MatchString(v) }

// ValidSwatchName reports whether name can be a key of colors.named: lower-case letters, digits
// and hyphens, starting with a letter.
func ValidSwatchName(name string) bool { return swatchKey.MatchString(name) }

// checkSkip reports each skip value that is not first or toc, naming the key as where.
func checkSkip(p Page, where string, bad func(string, ...any)) {
	if p.Skip == nil {
		return
	}
	for _, s := range *p.Skip {
		if s != "first" && s != "toc" {
			bad("%s value %q is not first or toc", where, s)
		}
	}
}

// checkTemplates reports a template name that is not a name, and a template that is off or is
// itself a name (a template holds text, not another template).
func checkTemplates(m map[string]Text, key string, bad func(string, ...any)) {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t := m[n]
		switch {
		case !templateNameRe.MatchString(n):
			bad("%s name %q is lowercase letters, digits and hyphens, starting with a letter or digit", key, n)
		case t.Off:
			bad("%s.%s is false: a template holds the text of a header or footer", key, n)
		case t.Parts == nil && templateNameRe.MatchString(t.Value):
			bad("%s.%s is the name %q: a template holds the text of a header or footer, not another template", key, n, t.Value)
		}
	}
}

// FormatPage reads the "page" object of a formats entry strictly: an unknown key or a wrong
// type is an error.
func FormatPage(format map[string]any) (Page, error) {
	var p Page
	b, err := json.Marshal(format["page"])
	if err != nil {
		return p, err
	}
	return p, jsonc.Unmarshal(b, &p)
}
