package docsmith

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"docsmith/internal/manual"
)

// TestNewWorkspaceInstallFlags covers the install flags: --install-agent writes
// what "docsmith install agent claude" writes; --install-skills is gone and its flag with it.
func TestNewWorkspaceInstallFlags(t *testing.T) {
	e := newEnv(t)
	// --install-skills no longer exists: the flag is refused and nothing is written
	sOnly := filepath.Join(e.work, "s")
	if code, _, _ := e.run("workspaces", "new", sOnly, "--install-skills", "--config", e.config); code == 0 {
		t.Error("--install-skills is still accepted")
	}
	if _, err := os.Stat(filepath.Join(sOnly, ".claude")); !os.IsNotExist(err) {
		t.Errorf("--install-skills wrote .claude: %v", err)
	}
	// --install-agent alone: the block in CLAUDE.md, no .claude/
	aOnly := filepath.Join(e.work, "a")
	if code, _, errOut := e.run("workspaces", "new", aOnly, "--install-agent", "--config", e.config); code != 0 {
		t.Fatalf("--install-agent: %d %s", code, errOut)
	}
	if b, err := os.ReadFile(filepath.Join(aOnly, "CLAUDE.md")); err != nil || string(b) != manual.AgentBlock() {
		t.Errorf("CLAUDE.md: %v\n%q", err, b)
	}
	if _, err := os.Stat(filepath.Join(aOnly, ".claude")); !os.IsNotExist(err) {
		t.Errorf("--install-agent wrote .claude: %v", err)
	}
	// the same into a folder with a rules file of its own: the text stays, the block is appended
	both := filepath.Join(e.work, "both")
	os.MkdirAll(both, 0o755)
	os.WriteFile(filepath.Join(both, "CLAUDE.md"), []byte("# My project\n"), 0o644)
	if code, _, errOut := e.run("workspaces", "new", both, "--install-agent", "--config", e.config); code != 0 {
		t.Fatalf("--install-agent into an existing rules file: %d %s", code, errOut)
	}
	if b, _ := os.ReadFile(filepath.Join(both, "CLAUDE.md")); string(b) != "# My project\n\n"+manual.AgentBlock() {
		t.Errorf("appended block:\n%q", b)
	}
	if _, err := os.Stat(filepath.Join(both, ".claude")); !os.IsNotExist(err) {
		t.Errorf("--install-agent wrote .claude: %v", err)
	}
	// every one of them is registered like any other workspace
	raw, _ := os.ReadFile(e.config)
	var cfg struct {
		Default    string
		Workspaces map[string]string
	}
	if err := json.Unmarshal(raw, &cfg); err != nil || len(cfg.Workspaces) != 2 || cfg.Workspaces["a"] != filepath.ToSlash(aOnly) {
		t.Fatalf("config: %s (%v)", raw, err)
	}
	// neither flag: nothing of the install is written
	plain := filepath.Join(e.work, "plain")
	if code, _, errOut := e.run("workspaces", "new", plain, "--config", e.config); code != 0 {
		t.Fatal(errOut)
	}
	if _, err := os.Stat(filepath.Join(plain, ".claude")); !os.IsNotExist(err) {
		t.Errorf("workspaces new without the flags wrote .claude: %v", err)
	}
	if _, err := os.Stat(filepath.Join(plain, "CLAUDE.md")); !os.IsNotExist(err) {
		t.Errorf("workspaces new without the flags wrote CLAUDE.md: %v", err)
	}
}
