// Package journal is the shape of the files a version keeps about its own review and iteration:
// the findings each reader saved in reviews/<run>/<reviewer>.json, the run.json that says whether
// a run is closed, and the round files in iterations/<run>.json. The schema is one table per file
// so a command can read a file, check it and say every way it does not fit.
package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"smitten/internal/cli"
	"smitten/internal/settings"
)

const (
	// Reviews is the folder of a version's review runs and Iterations the folder of its rounds.
	Reviews    = "reviews"
	Iterations = "iterations"
	// RunFile is the status file inside a run folder: {"closed": true, "closedOn": "2026-12-21"}.
	RunFile = "run.json"
	// RunLayout and DateLayout are the run name and the date, as config's nextRun prints them.
	RunLayout  = "2006-01-02-150405"
	DateLayout = "2006-01-02"
)

// Problem is one way a file does not fit its schema: the key it is about and what is wrong with
// it. A key is written as it sits in the file, such as "findings[0].severity".
type Problem struct {
	Key string
	Msg string
}

// String is the key and the problem, as one line.
func (p Problem) String() string {
	if p.Key == "" {
		return p.Msg
	}
	return p.Key + ": " + p.Msg
}

// Lines is the problems of one file, each with the file's name in front of it, for printing.
func Lines(file string, ps []Problem) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, file+": "+p.String())
	}
	return out
}

// Key is one key of a schema: whether the file must hold it and what it may hold.
type Key struct {
	Name     string
	Required bool
	// Kinds are the JSON kinds the value may be: "string", "bool", "int", "number", "object",
	// "array" or "any". "number" also takes a whole number.
	Kinds []string
	// OneOf are the words a string may be, and NonEmpty says a string may not be "".
	OneOf    []string
	NonEmpty bool
	// Date says a string must be a date, YYYY-MM-DD.
	Date bool
	// Keys are the keys of an object value, in the order they are written; Item is the schema of
	// each element of a list value.
	Keys []Key
	Item *Key
}

// Schema is one file's shape: what the file is, for a message, and the keys it may hold. A key the
// table does not name is an error, so a file cannot grow a field nobody reads.
type Schema struct {
	What string
	Keys []Key
}

// FindingsSchema is the shape of reviews/<run>/<reviewer>.json: what one reader found in one
// finished version.
var FindingsSchema = Schema{
	What: "findings file",
	Keys: []Key{
		{Name: "reviewer", Required: true, Kinds: []string{"string"}, NonEmpty: true},
		{Name: "manuscriptHash", Required: true, Kinds: []string{"string"}, NonEmpty: true},
		{Name: "from", Required: true, Kinds: []string{"string"}, OneOf: []string{"manuscript", "workspace", "iterate"}},
		{Name: "reads", Required: true, Kinds: []string{"string"}, NonEmpty: true},
		{Name: "summary", Kinds: []string{"string"}, NonEmpty: true},
		{Name: "findings", Required: true, Kinds: []string{"array"}, Item: &Key{
			Kinds: []string{"object"},
			Keys: []Key{
				{Name: "where", Required: true, Kinds: []string{"string"}, NonEmpty: true},
				{Name: "quote", Required: true, Kinds: []string{"string"}, NonEmpty: true},
				{Name: "issue", Required: true, Kinds: []string{"string"}, NonEmpty: true},
				{Name: "fix", Required: true, Kinds: []string{"string"}, NonEmpty: true},
				{Name: "severity", Required: true, Kinds: []string{"string"}, OneOf: []string{"must", "should", "could"}},
				{Name: "hat", Kinds: []string{"string"}},
				{Name: "result", Kinds: []string{"string"}, OneOf: []string{"done", "failed"}},
				{Name: "decision", Kinds: []string{"string"}, OneOf: []string{"accept", "reject", "later"}},
			},
		}},
	},
}

// RunSchema is the shape of reviews/<run>/run.json: whether the run is closed. A version with no
// run.json has an open run.
var RunSchema = Schema{
	What: "run status",
	Keys: []Key{
		{Name: "closed", Required: true, Kinds: []string{"bool"}},
		{Name: "closedOn", Kinds: []string{"string"}, NonEmpty: true, Date: true},
	},
}

// RoundSchema is the shape of iterations/<run>.json: one round of iterate. Most keys are optional
// because a round says only what it did: the clawd-and-smol-fry rounds are written in the older
// shape, with "intended" as a list and "proofreader" as a line of text.
var RoundSchema = Schema{
	What: "round file",
	Keys: []Key{
		{Name: "round", Required: true, Kinds: []string{"int"}},
		{Name: "intended", Required: true, Kinds: []string{"string", "array"}, NonEmpty: true,
			Item: &Key{Kinds: []string{"string"}, NonEmpty: true}},
		{Name: "clean", Required: true, Kinds: []string{"bool"}},
		{Name: "oldFile", Kinds: []string{"string"}, NonEmpty: true},
		{Name: "oldFileNote", Kinds: []string{"string"}},
		{Name: "review", Kinds: []string{"string"}, NonEmpty: true},
		{Name: "vet", Kinds: []string{"string"}, NonEmpty: true},
		{Name: "compare", Kinds: []string{"object"}, Keys: []Key{
			{Name: "oldFile", Kinds: []string{"string"}, NonEmpty: true},
			{Name: "newFile", Kinds: []string{"string"}, NonEmpty: true},
			{Name: "lostPercent", Kinds: []string{"number"}},
			{Name: "lostWords", Kinds: []string{"array"}, Item: &Key{Kinds: []string{"string"}}},
			{Name: "note", Kinds: []string{"string"}},
		}},
		{Name: "proofreader", Kinds: []string{"string", "object"}, NonEmpty: true, Keys: []Key{
			{Name: "name", Kinds: []string{"string"}, NonEmpty: true},
			{Name: "from", Kinds: []string{"string"}, NonEmpty: true},
			{Name: "findings", Kinds: []string{"int"}},
		}},
		{Name: "findings", Kinds: []string{"object"}, Keys: []Key{
			{Name: "lostPercent", Kinds: []string{"number"}},
			{Name: "diffs", Kinds: []string{"int"}},
			{Name: "lost", Kinds: []string{"string"}},
		}},
		{Name: "whatChanged", Kinds: []string{"array"}, Item: &Key{Kinds: []string{"string"}, NonEmpty: true}},
		{Name: "changed", Kinds: []string{"array"}, Item: &Key{Kinds: []string{"string"}, NonEmpty: true}},
		{Name: "feedbackEntriesUsed", Kinds: []string{"array"}, Item: &Key{Kinds: []string{"string"}}},
		{Name: "feedbackUsed", Kinds: []string{"array"}, Item: &Key{Kinds: []string{"string"}}},
		{Name: "whyNotClean", Kinds: []string{"string"}},
		{Name: "fixes", Kinds: []string{"array"}, Item: &Key{
			Kinds: []string{"object"},
			Keys: []Key{
				{Name: "reviewers", Required: true, Kinds: []string{"array"}, Item: &Key{Kinds: []string{"string"}, NonEmpty: true}},
				{Name: "request", Required: true, Kinds: []string{"string"}, NonEmpty: true},
				{Name: "done", Required: true, Kinds: []string{"string"}, NonEmpty: true},
			},
		}},
	},
}

// Finding is one finding of a findings file, as the schema says it.
type Finding struct {
	Where    string `json:"where"`
	Quote    string `json:"quote"`
	Issue    string `json:"issue"`
	Fix      string `json:"fix"`
	Severity string `json:"severity"`
	Hat      string `json:"hat,omitempty"`
	Result   string `json:"result,omitempty"`
	Decision string `json:"decision,omitempty"`
}

// Findings is a findings file, as the schema says it.
type Findings struct {
	Reviewer       string    `json:"reviewer"`
	ManuscriptHash string    `json:"manuscriptHash"`
	From           string    `json:"from"`
	Reads          string    `json:"reads"`
	Summary        string    `json:"summary,omitempty"`
	Findings       []Finding `json:"findings"`
}

// DecodeFindings reads a findings file that already passed ValidateFindings.
func DecodeFindings(b []byte) (Findings, error) {
	var f Findings
	if err := json.Unmarshal(b, &f); err != nil {
		return f, err
	}
	return f, nil
}

// ValidateFindings returns every way b does not fit the findings schema.
func ValidateFindings(b []byte) []Problem {
	out := FindingsSchema.Validate(b)
	// A reader who found nothing says the verdict in words, so an empty list never looks like a read that did not happen.
	var v struct {
		Findings *[]any  `json:"findings"`
		Summary  *string `json:"summary"`
	}
	if json.Unmarshal(b, &v) == nil && v.Findings != nil && len(*v.Findings) == 0 && (v.Summary == nil || *v.Summary == "") {
		out = append(out, Problem{Key: "summary", Msg: "is missing: a findings file with no findings says the verdict in words"})
	}
	return out
}

// ValidateRun returns every way b does not fit the run status schema. A run that is closed says
// the day it was closed: without it the close-out loses the date.
func ValidateRun(b []byte) []Problem {
	out := RunSchema.Validate(b)
	var v struct {
		Closed   *bool   `json:"closed"`
		ClosedOn *string `json:"closedOn"`
	}
	if json.Unmarshal(b, &v) == nil && v.Closed != nil && *v.Closed && (v.ClosedOn == nil || *v.ClosedOn == "") {
		out = append(out, Problem{Key: "closedOn", Msg: "is missing: a closed run says the day it was closed"})
	}
	return out
}

// ValidateRound returns every way b does not fit the round file schema.
func ValidateRound(b []byte) []Problem { return RoundSchema.Validate(b) }

// Validate is every way the bytes do not fit the schema: unknown keys first in name order, then
// the keys the schema requires and the keys it holds, in the order they are written.
func (s Schema) Validate(b []byte) []Problem {
	var out []Problem
	v, err := parse(b)
	if err != nil {
		return append(out, Problem{Msg: err.Error()})
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return append(out, Problem{Msg: "is not a JSON object"})
	}
	checkObject("", obj, s.Keys, "a "+s.What, &out)
	return out
}

// parse reads one JSON document, keeping numbers as they were written so a whole number stays one.
func parse(b []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("is empty")
		}
		return nil, fmt.Errorf("is not valid JSON: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("is not one JSON document")
	}
	return v, nil
}

func checkObject(path string, m map[string]any, keys []Key, what string, out *[]Problem) {
	var unknown []string
	for k := range m {
		if _, ok := find(keys, k); !ok {
			unknown = append(unknown, k)
		}
	}
	sort.Strings(unknown)
	for _, k := range unknown {
		*out = append(*out, Problem{Key: join(path, k), Msg: "unknown key; " + what + " holds " + names(keys)})
	}
	for _, key := range keys {
		v, ok := m[key.Name]
		if !ok {
			if key.Required {
				*out = append(*out, Problem{Key: join(path, key.Name), Msg: "is missing"})
			}
			continue
		}
		checkValue(join(path, key.Name), v, key, out)
	}
}

func checkValue(path string, v any, key Key, out *[]Problem) {
	got := kindOf(v)
	for _, want := range key.Kinds {
		if !kindMatches(want, got) {
			continue
		}
		switch want {
		case "string":
			s, _ := v.(string)
			if key.NonEmpty && s == "" {
				*out = append(*out, Problem{Key: path, Msg: "is empty"})
			}
			if len(key.OneOf) > 0 && !slices.Contains(key.OneOf, s) {
				*out = append(*out, Problem{Key: path, Msg: strconv.Quote(s) + " is not one of " + strings.Join(key.OneOf, ", ")})
			}
			if key.Date {
				if _, err := time.Parse(DateLayout, s); err != nil {
					*out = append(*out, Problem{Key: path, Msg: "is not a date (" + DateLayout + ")"})
				}
			}
		case "array":
			if key.Item != nil {
				for i, item := range v.([]any) {
					checkValue(fmt.Sprintf("%s[%d]", path, i), item, *key.Item, out)
				}
			}
		case "object":
			if len(key.Keys) > 0 {
				checkObject(path, v.(map[string]any), key.Keys, key.Name, out)
			}
		}
		return
	}
	*out = append(*out, Problem{Key: path, Msg: "is not " + human(key.Kinds)})
}

func find(keys []Key, name string) (Key, bool) {
	for _, k := range keys {
		if k.Name == name {
			return k, true
		}
	}
	return Key{}, false
}

func names(keys []Key) string {
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, k.Name)
	}
	return strings.Join(out, ", ")
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

func kindOf(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return "bool"
	case json.Number:
		if _, err := x.Int64(); err == nil {
			return "int"
		}
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "any"
}

func kindMatches(want, got string) bool {
	if want == got {
		return true
	}
	return want == "number" && got == "int"
}

func human(kinds []string) string {
	out := make([]string, 0, len(kinds))
	for _, k := range kinds {
		switch k {
		case "string":
			out = append(out, "a string")
		case "bool":
			out = append(out, "true or false")
		case "int":
			out = append(out, "a whole number")
		case "number":
			out = append(out, "a number")
		case "object":
			out = append(out, "an object")
		case "array":
			out = append(out, "a list")
		default:
			out = append(out, "anything")
		}
	}
	return strings.Join(out, " or ")
}

// CompactObject is the bytes of a JSON object with its own whitespace gone, for printing a file
// inside another document. The keys keep the order the file wrote them in. ok is false when the
// bytes are not one JSON object.
func CompactObject(b []byte) (string, bool) {
	v, err := parse(b)
	if err != nil {
		return "", false
	}
	if _, ok := v.(map[string]any); !ok {
		return "", false
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, b); err != nil {
		return "", false
	}
	return buf.String(), true
}

// Status is reviews/<run>/run.json: whether the run is closed and the day it was closed.
type Status struct {
	Closed   bool   `json:"closed"`
	ClosedOn string `json:"closedOn,omitempty"`
}

// ReadStatus reads the run.json of a run folder. A folder with no run.json is an open run. The
// problems are the ways the file does not fit the schema, or why it cannot be read; such a file is
// read as open, and the command says so.
func ReadStatus(runDir string) (Status, []Problem) {
	b, err := os.ReadFile(filepath.Join(runDir, RunFile))
	if errors.Is(err, os.ErrNotExist) {
		return Status{}, nil
	}
	if err != nil {
		return Status{}, []Problem{{Msg: "cannot be read: " + err.Error()}}
	}
	probs := ValidateRun(b)
	if len(probs) > 0 {
		return Status{}, probs
	}
	var st Status
	if err := json.Unmarshal(b, &st); err != nil {
		return Status{}, []Problem{{Msg: "is not valid JSON: " + err.Error()}}
	}
	return st, nil
}

// StatusJSON is what reviews close and reopen write to run.json: closed and closedOn, the day
// smitten acted. An open run keeps only "closed": false.
func StatusJSON(c cli.IO, closed bool) []byte {
	st := Status{Closed: closed}
	if closed {
		st.ClosedOn = Date(c)
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return []byte("{}\n")
	}
	return append(b, '\n')
}

// RunInfo is one review run folder of a version.
type RunInfo struct {
	Name   string // the folder name, such as 2026-12-21-195743
	Path   string
	Status Status
	Files  []string // the findings file names, run.json left out, in name order
}

// Runs lists the review run folders of a version folder in name order. A hidden folder (one whose
// name starts with a dot) is not a run.
func Runs(versionDir string) []RunInfo {
	entries, err := os.ReadDir(filepath.Join(versionDir, Reviews))
	if err != nil {
		return nil
	}
	var out []RunInfo
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dir := filepath.Join(versionDir, Reviews, e.Name())
		st, _ := ReadStatus(dir)
		info := RunInfo{Name: e.Name(), Path: dir, Status: st}
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() || strings.HasPrefix(f.Name(), ".") || f.Name() == RunFile || !strings.HasSuffix(f.Name(), ".json") {
				continue
			}
			info.Files = append(info.Files, f.Name())
		}
		out = append(out, info)
	}
	return out
}

// RoundInfo is one round file of a version's iterations folder.
type RoundInfo struct {
	File string // the file name, such as 2026-12-21-093554.json
	Path string
}

// Rounds lists the round files of a version folder in name order, oldest first.
func Rounds(versionDir string) []RoundInfo {
	entries, err := os.ReadDir(filepath.Join(versionDir, Iterations))
	if err != nil {
		return nil
	}
	var out []RoundInfo
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		out = append(out, RoundInfo{File: e.Name(), Path: filepath.Join(versionDir, Iterations, e.Name())})
	}
	return out
}

// Version is one doc version of a workspace, and the folder it keeps its files in.
type Version struct {
	Doc     string
	Version string
	Dir     string
}

// Versions lists the versions of a workspace to read: every doc's every version, or the ones --doc
// and --version name. An error is a command that cannot run, and its message names what the
// workspace does hold.
func Versions(ws, doc, version string) ([]Version, error) {
	if version != "" && doc == "" {
		return nil, errors.New("--version needs --doc")
	}
	// --doc takes <doc>/<version> too, as every other list does. Left whole, the folder of the version
	// passes for a doc that has no versions, and the list comes back empty.
	if version == "" {
		doc, version, _ = strings.Cut(doc, "/")
	}
	if doc != "" {
		docDir := settings.DocDir(ws, doc)
		if info, err := os.Stat(docDir); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("no such doc %q; the workspace holds %s", doc, orNone(settings.ListDocs(ws)))
		}
		versions := settings.ListVersions(docDir)
		if version != "" && !slices.Contains(versions, version) {
			return nil, fmt.Errorf("the doc %q has no version %q; it holds %s", doc, version, orNone(versions))
		}
		if version != "" {
			versions = []string{version}
		}
		var out []Version
		for _, v := range versions {
			out = append(out, Version{Doc: doc, Version: v, Dir: filepath.Join(docDir, v)})
		}
		return out, nil
	}
	var out []Version
	for _, d := range settings.ListDocs(ws) {
		for _, v := range settings.ListVersions(settings.DocDir(ws, d)) {
			out = append(out, Version{Doc: d, Version: v, Dir: filepath.Join(settings.DocDir(ws, d), v)})
		}
	}
	return out, nil
}

func orNone(names []string) string {
	if len(names) == 0 {
		return "no docs"
	}
	return strings.Join(names, ", ")
}

// Today is the day smitten acts on: SOURCE_DATE_EPOCH when it is set, as the tests set it, and
// now in UTC when it is not.
func Today(c cli.IO) time.Time {
	t := time.Now().UTC()
	if v := c.Getenv("SOURCE_DATE_EPOCH"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			t = time.Unix(n, 0).UTC()
		}
	}
	return t
}

// Date is Today as YYYY-MM-DD, the day a run is closed on.
func Date(c cli.IO) string { return Today(c).Format(DateLayout) }

// NextRun is the name a review run or an iteration round is named when no --run is given: the
// current day and time to the second. config <doc> <version> --json prints it as nextRun, which is
// a preview and not a promise: a save computes its own name a moment later, so the two agree only
// while no second has passed between them.
func NextRun(c cli.IO) string { return Today(c).Format(RunLayout) }
