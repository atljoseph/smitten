package docsmith

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"docsmith/cmd/docsmith/gendocs"
	"docsmith/internal/manual"
	"docsmith/internal/testutil"
	"docsmith/skills"
)

// TestPayloadBudget: the always-visible payload — the docsmith block of the agent file
// and the name and description of each skill, what every session of the tool carries
// before it does anything — stays within gendocs.PayloadBudget, and llm-budget.md carries
// the measured numbers in the units the page reads, KB and tokens, so the docs cannot
// drift from what they measure. The pieces are recomputed here from the files
// themselves, not read back from the gendocs code path.
func TestPayloadBudget(t *testing.T) {
	var names, bodies int
	all := skills.All()
	if len(all) == 0 {
		t.Fatal("no skills")
	}
	for _, s := range all {
		names += len(s.Name) + len(s.Description)
		bodies += len(s.Text)
	}
	agent := len(manual.AgentBlock())
	guide := len(manual.FirstRun())
	wantVisible := agent + names

	var visible int
	for _, r := range gendocs.Payload() {
		if r.When == "every session" {
			visible += r.Bytes
		}
	}
	if visible != wantVisible {
		t.Errorf("Payload() counts %d always-visible bytes, the files give %d", visible, wantVisible)
	}
	if visible > gendocs.PayloadBudget {
		t.Errorf("the always-visible payload is %d bytes, over the %d-byte budget: trim the agent block or a skill description, or raise the budget as a decision", visible, gendocs.PayloadBudget)
	}

	// llm-budget.md carries the measured numbers, in KB and tokens.
	out := t.TempDir()
	if code, _, e := runDocs(t, testutil.Home(t), "--out", out); code != 0 {
		t.Fatal(e)
	}
	page, docs := "", 0
	ents, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		b, err := os.ReadFile(filepath.Join(out, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if e.Name() == "llm-budget.md" {
			page = string(b)
			continue
		}
		docs += len(b)
	}
	if page == "" {
		t.Fatal("gendocs did not write llm-budget.md")
	}
	for _, n := range []int{agent, names, bodies, guide, docs, visible, gendocs.PayloadBudget} {
		for _, unit := range []string{gendocs.PayloadSize(n), gendocs.PayloadTokens(n)} {
			if !strings.Contains(page, unit) {
				t.Errorf("llm-budget.md does not carry the measured %d bytes as %q", n, unit)
			}
		}
	}
	// The table names where each row's bytes come from: the file that holds them, the
	// skills folder, or the command that builds them.
	for _, want := range []string{
		"| What the model sees | Source | When a model loads it | Size | Est. tokens |",
		"`internal/manual/agent.go`",
		"`internal/manual/first-run.md`",
		"`skills/*.md`",
		"`docsmith gendocs`",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("llm-budget.md does not carry %q", want)
		}
	}
}

// TestPayloadPageAssemblesEverySession: llm-payload.md assembles the verbatim text of the
// always-visible payload — the agent block word for word as install agent writes it, and
// the name and description of each skill, one per line — so the every-session rows of the
// budget table can be read as words, not only bytes.
func TestPayloadPageAssemblesEverySession(t *testing.T) {
	page := docsPage(t, "llm-payload.md")
	if !strings.Contains(page, manual.AgentBlock()) {
		t.Error("llm-payload.md does not carry the agent block verbatim")
	}
	for _, s := range skills.All() {
		line := "- " + s.Name + ": " + s.Description
		if !strings.Contains(page, line) {
			t.Errorf("llm-payload.md lacks the line %q", s.Name)
		}
	}
}
