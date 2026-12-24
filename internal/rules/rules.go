// Package rules holds the vet rules. Each rule is registered here with its severity and a
// one-line summary, so the docs command can list it. The error rules that export needs
// (step 1) are written here; vet reuses them in step 2.
package rules

import (
	"fmt"
	"sort"
	"strings"
)

// Severity is error or warning.
type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Rule is one registered rule.
type Rule struct {
	Name     string
	Severity Severity
	Summary  string
}

var registry = map[string]Rule{}

func register(name string, sev Severity, summary string) string {
	registry[name] = Rule{name, sev, summary}
	return name
}

// The error rules export stands on.
var (
	BadJSON         = register("bad-json", Error, "A JSON config file does not parse")
	TypstError      = register("typst-error", Error, "Typst cannot compile the manuscript, so the structure rules could not run")
	PandocRead      = register("pandoc-read", Error, "Pandoc cannot read the assembled manuscript")
	BadOption       = register("bad-option", Error, "A setting, include option or block is not allowed")
	MissingInclude  = register("missing-include", Error, "An include names a file that is missing, or the includes loop")
	BrokenLink      = register("broken-link", Error, "A link or image points at something that does not exist")
	UnknownField    = register("unknown-field", Error, "A config file has a field its level does not take")
	UnknownTheme    = register("unknown-theme", Error, "The theme is not in the themes folder")
	UnknownTemplate = register("unknown-template", Error, "A page.header or page.footer names a header or footer that is neither in headers or footers of work.smith.json nor built in")
	UndeclaredAsset = register("undeclared-asset", Error, "An image source is a web address, an absolute path or skips a declared alias")
	StrayDoc        = register("stray-doc", Error, "A doc folder sits at the top of the workspace, outside srcDir")
	AliasClash      = register("alias-clash", Error, "One alias name is declared as two different folders")
)

// All returns every registered rule sorted by name.
func All() []Rule {
	out := make([]Rule, 0, len(registry))
	for _, r := range registry {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Finding is one error or warning. File is relative to the version folder with forward
// slashes, as vet prints it.
type Finding struct {
	Rule    string `json:"rule"`
	File    string `json:"file"`
	Message string `json:"message"`
}

// Severity looks the rule up.
func (f Finding) Severity() Severity {
	if r, ok := registry[f.Rule]; ok {
		return r.Severity
	}
	return Error
}

// Line is the text line vet prints: "error <rule> <file>: <message>".
func (f Finding) Line() string {
	return fmt.Sprintf("%s %s %s: %s", f.Severity(), f.Rule, f.File, f.Message)
}

// Sort orders findings by file, then rule, then message, by byte order.
func Sort(fs []Finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Message < b.Message
	})
}

// HasErrors reports whether any finding is an error.
func HasErrors(fs []Finding) bool {
	for _, f := range fs {
		if f.Severity() == Error {
			return true
		}
	}
	return false
}

// Lines joins the error lines.
func Lines(fs []Finding) string {
	var b strings.Builder
	for _, f := range fs {
		if f.Severity() == Error {
			b.WriteString(f.Line())
			b.WriteByte('\n')
		}
	}
	return b.String()
}
