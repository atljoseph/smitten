package settings

import (
	"path/filepath"
	"testing"
)

// Each key of text is replaced on its own: the font of the workspace stays under a doc that sets only a size.
func TestTextMergesKeyByKey(t *testing.T) {
	p := func(s string) *string { return &s }
	s := Merge(&Layer{Text: &TextStyle{Font: p("Inter"), Size: p("11pt"), H1: p("24pt")}}, &Layer{}, &Layer{Text: &TextStyle{Size: p("13pt")}})
	if t2 := s.Text; *t2.Font != "Inter" || *t2.Size != "13pt" || *t2.H1 != "24pt" || t2.H2 != nil {
		t.Errorf("merged: %+v", t2)
	}
}

// Every level with a file of its own takes text, with every size unit.
func TestTextIsTakenAtEveryLevel(t *testing.T) {
	for level, head := range map[Level]string{User: "", Workspace: "", Doc: "", Manuscript: `"title":"T",`} {
		p := filepath.Join(t.TempDir(), "f.json")
		write(t, p, `{`+head+`"text":{"font":"Atkinson Hyperlegible","size":"11pt","h1":"9mm","h2":".6cm","h3":"0.2in"}}`)
		if l, fs := Read(p, level, "f.json"); len(fs) > 0 || l.Text == nil {
			t.Errorf("%s: %v", level, fs)
		}
	}
}
