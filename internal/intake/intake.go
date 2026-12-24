// Package intake reads intake.smith.json, the record the intake skill writes into a version
// it brought in, and finds the items a person has not checked yet.
package intake

import (
	"fmt"
	"os"

	"docsmith/internal/jsonc"
	"docsmith/internal/rules"
	"docsmith/internal/settings"
)

// File is the name of the record in a version folder.
const File = "intake.smith.json"

// Record is intake.smith.json.
type Record struct {
	Source *string `json:"source"`
	Proven *struct {
		Clean  bool `json:"clean"`
		Rounds int  `json:"rounds"`
	} `json:"proven"`
	Sections *[]struct {
		File  string `json:"file"`
		Pages []int  `json:"pages"`
	} `json:"sections"`
	Flags []struct {
		Page  *int   `json:"page"`
		Issue string `json:"issue"`
	} `json:"flags"`
	Hidden []struct {
		Page *int   `json:"page"`
		Text string `json:"text"`
		Kind string `json:"kind"`
	} `json:"hidden"`
	Links []struct {
		Page    *int   `json:"page"`
		URL     string `json:"url"`
		From    string `json:"from"`
		Checked *bool  `json:"checked"`
	} `json:"links"`
	Personal []struct {
		Page    *int   `json:"page"`
		Kind    string `json:"kind"`
		File    string `json:"file"`
		Text    string `json:"text"`
		Checked *bool  `json:"checked"`
	} `json:"personal"`
}

// Load reads the record at path. A missing file is not a problem: it gives nil and no
// findings. A file that does not parse is bad-json, an unknown field is unknown-field, and a
// missing required key or a value outside its list is bad-option. label names the file in
// findings.
func Load(path, label string) (*Record, []rules.Finding) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, []rules.Finding{{Rule: rules.BadJSON, File: label, Message: err.Error()}}
	}
	var r Record
	if err := jsonc.Unmarshal(b, &r); err != nil {
		return nil, []rules.Finding{settings.DecodeFinding(err, label)}
	}
	var fs []rules.Finding
	bad := func(format string, a ...any) {
		fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf(format, a...)})
	}
	if r.Source == nil || *r.Source == "" {
		bad("the required key %q is missing", "source")
	}
	if r.Sections == nil {
		bad("the required key %q is missing", "sections")
	}
	for i, l := range r.Links {
		if l.From != "text" && l.From != "link" && l.From != "qr" {
			bad("links entry %d: from must be text, link or qr, not %q", i+1, l.From)
		}
	}
	for i, p := range r.Personal {
		switch p.Kind {
		case "face", "name", "phone", "email":
		default:
			bad("personal entry %d: kind must be face, name, phone or email, not %q", i+1, p.Kind)
		}
	}
	return &r, fs
}

// Unchecked gives one unchecked-intake warning for each link and personal detail whose
// checked is false or missing, so an entry the skill forgot to mark never lets approval pass.
func (r *Record) Unchecked(label string) []rules.Finding {
	var fs []rules.Finding
	if r == nil {
		return nil
	}
	where := func(page *int) string {
		if page == nil {
			return ""
		}
		return fmt.Sprintf(" on page %d", *page)
	}
	for _, l := range r.Links {
		if l.Checked == nil || !*l.Checked {
			fs = append(fs, rules.Finding{Rule: rules.UncheckedIntake, File: label,
				Message: fmt.Sprintf("the link %s%s has not been checked by a person", l.URL, where(l.Page))})
		}
	}
	for _, p := range r.Personal {
		if p.Checked == nil || !*p.Checked {
			what := p.Text
			if p.Kind == "face" {
				what = p.File
			}
			fs = append(fs, rules.Finding{Rule: rules.UncheckedIntake, File: label,
				Message: fmt.Sprintf("the %s %q%s has not been checked by a person", p.Kind, what, where(p.Page))})
		}
	}
	return fs
}
