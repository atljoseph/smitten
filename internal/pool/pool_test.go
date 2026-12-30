package pool

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"smitten/internal/rules"
)

const weightBody = `{"type": "reviewer", "description": "d", "who": "w", "caresAbout": "c", "check": [], "outOfScope": "o", "alwaysMust": []WEIGHT}`

func loadWeight(t *testing.T, extra string) (*Reviewer, []rules.Finding) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "r.json")
	if err := os.WriteFile(path, []byte(strings.Replace(weightBody, "WEIGHT", extra, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	return LoadReviewer(path, "reviewers/r.json", "r")
}

func TestReviewerWeight(t *testing.T) {
	for _, c := range []struct{ extra, want string }{
		{``, ""}, // left to the settings
		{`, "weight": "light"`, WeightLight},
		{`, "weight": "standard"`, WeightStandard},
		{`, "weight": "heavy"`, WeightHeavy},
	} {
		r, fs := loadWeight(t, c.extra)
		if len(fs) != 0 || r.Weight != c.want {
			t.Errorf("%q: weight %q, findings %v; want %q", c.extra, r.Weight, fs, c.want)
		}
	}
}

func TestReviewerBadWeight(t *testing.T) {
	for _, extra := range []string{`, "weight": "opus"`, `, "weight": "Light"`, `, "weight": ""`, `, "weight": 3`} {
		_, fs := loadWeight(t, extra)
		if len(fs) != 1 || fs[0].Rule != rules.BadOption || fs[0].File != "reviewers/r.json" || !strings.Contains(fs[0].Message, "weight") {
			t.Errorf("%q: findings %v", extra, fs)
		}
	}
}

// The old baseline field is gone: it is an unknown field, and the message says why.
func TestReviewerBaselineFieldIsRefused(t *testing.T) {
	_, fs := loadWeight(t, `, "baseline": true`)
	if len(fs) != 1 || fs[0].Rule != rules.UnknownField || !strings.Contains(fs[0].Message, "baseline") || !strings.Contains(fs[0].Message, "built into iterate") {
		t.Errorf("findings %v", fs)
	}
}

// Every json tag of a reviewer file has a row in FieldDocs, and every row names a tag.
func TestFieldDocsCoverTheCode(t *testing.T) {
	rt := reflect.TypeOf(reviewerFile{})
	tags := map[string]bool{}
	for i := 0; i < rt.NumField(); i++ {
		tag, _, _ := strings.Cut(rt.Field(i).Tag.Get("json"), ",")
		tags[tag] = true
	}
	rows := map[string]bool{}
	for _, d := range FieldDocs {
		rows[d.Name] = true
		if !tags[d.Name] {
			t.Errorf("FieldDocs describes %q, which a reviewer file does not take", d.Name)
		}
		if d.Text == "" || d.Example == "" {
			t.Errorf("FieldDocs row %q lacks text or example", d.Name)
		}
	}
	for tag := range tags {
		if !rows[tag] {
			t.Errorf("a reviewer file takes %q, which FieldDocs does not describe", tag)
		}
	}
}

// A built-in reviewer needs no file in the workspace: export's CheckUsed finds it, and a
// workspace file of the same name is read in its place.
func TestCheckUsedFindsBuiltInReviewers(t *testing.T) {
	ws := t.TempDir()
	label := func(p string) string { return p }
	if fs := CheckUsed(ws, "", label, []string{"smith-fact-checker"}); len(fs) != 0 {
		t.Errorf("a built-in reviewer: %v", fs)
	}
	fs := CheckUsed(ws, "", label, []string{"nope"})
	if len(fs) != 1 || fs[0].Rule != rules.UnknownReviewer {
		t.Errorf("a name in neither place: %v", fs)
	}
	if err := os.MkdirAll(filepath.Join(ws, "roles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws, "roles", "smith-fact-checker.json"), []byte(`{"type": "reviewer", "who": "only a bad file"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if fs := CheckUsed(ws, "", label, []string{"smith-fact-checker"}); len(fs) == 0 {
		t.Error("the workspace file must win over the built-in, so its errors show")
	}
}

// A reference outside the workspace is never read, so its text cannot reach a reviewer's prompt.
func TestReferenceTextStaysInTheWorkspace(t *testing.T) {
	dir := t.TempDir()
	ws := filepath.Join(dir, "ws")
	if err := os.MkdirAll(filepath.Join(ws, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	for p, text := range map[string]string{filepath.Join(dir, "outside.txt"): "outside", filepath.Join(ws, "notes", "in.txt"): "inside"} {
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := ReferenceText(ws, "notes/in.txt"); err != nil || got != "inside" {
		t.Errorf("notes/in.txt: %q %v", got, err)
	}
	for _, ref := range []string{"../outside.txt", "notes/../../outside.txt"} {
		if got, err := ReferenceText(ws, ref); err == nil || got != "" {
			t.Errorf("%s: %q %v, want an error and no text", ref, got, err)
		}
	}
}
