package proofread

import (
	"reflect"
	"strings"
	"testing"
)

func TestEveryKindHasABuiltInWithBothSlots(t *testing.T) {
	seen := map[string]bool{}
	for _, k := range Kinds {
		p, err := Load(t.TempDir(), "", k)
		if err != nil || p.Kind != k || p.From != "built-in" || p.Description == "" {
			t.Fatalf("built-in %s: %v %+v", k, err, p)
		}
		pr := p.Prompt()
		if !strings.Contains(pr, "The old file:\n{{oldFile}}") || !strings.Contains(pr, "{{context}}") || strings.Contains(strings.ToLower(pr), "baseline") {
			t.Errorf("%s prompt:\n%s", k, pr)
		}
		if seen[pr] {
			t.Errorf("%s repeats another kind's prompt", k)
		}
		seen[pr] = true
	}
	if _, err := Load(t.TempDir(), "", "rewrite"); err == nil {
		t.Error("an unknown name loads")
	}
}

// Every json tag of a proofreader file has a row in FieldDocs, and every row names a tag.
func TestFieldDocsCoverTheCode(t *testing.T) {
	rt := reflect.TypeOf(proofreaderFile{})
	tags := map[string]bool{}
	for i := 0; i < rt.NumField(); i++ {
		tag, _, _ := strings.Cut(rt.Field(i).Tag.Get("json"), ",")
		tags[tag] = true
	}
	if len(tags) == 0 {
		t.Fatal("a proofreader file takes no field")
	}
	rows := map[string]bool{}
	for _, d := range FieldDocs {
		rows[d.Name] = true
		if !tags[d.Name] {
			t.Errorf("FieldDocs describes %q, which a proofreader file does not take", d.Name)
		}
		if d.Text == "" || d.Example == "" {
			t.Errorf("FieldDocs row %q lacks text or example", d.Name)
		}
	}
	for tag := range tags {
		if !rows[tag] {
			t.Errorf("a proofreader file takes %q, which FieldDocs does not describe", tag)
		}
	}
	if !rows["kind"] {
		t.Error("kind is the field that makes a proofreader; it needs a row")
	}
}
