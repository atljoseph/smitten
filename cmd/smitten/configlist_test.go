package smitten

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestConfigListIsTrue: what config list says about a setting is what config set does with it. A
// setting it calls no is refused, and one it calls yes is refused only at a level it does not name.
func TestConfigListIsTrue(t *testing.T) {
	e := newEnv(t)
	code, out, se := e.run("config", "list", "--json")
	var rows []struct {
		Name      string
		ConfigSet bool
		Levels    []string
		Holds     string
	}
	if err := json.Unmarshal([]byte(out), &rows); code != 0 || err != nil || len(rows) == 0 {
		t.Fatalf("exit %d, %v: %s", code, err, se)
	}
	ws := filepath.Join(e.work, "ws")
	fresh := func() { // each setting is tried on files no other one has changed
		for name, body := range map[string]string{e.config: "{}\n", filepath.Join(ws, "work.smit.json"): "{\"srcDir\": \"documents\"}\n",
			filepath.Join(ws, "documents", "guide", "doc.smit.json"): "{\"current\": \"v1\"}\n", filepath.Join(ws, "documents", "guide", "v1", "manuscript.smit.json"): "{}\n"} {
			if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	flags := map[string][]string{"user": nil, "workspace": {"--workspace", ws}, "doc": {"--workspace", ws, "--doc", "guide"}, "manuscript": {"--workspace", ws, "--doc", "guide/v1"}}
	for _, r := range rows {
		if len(r.Levels) == 0 || r.Holds == "" {
			t.Errorf("%s: no level or nothing to hold: %+v", r.Name, r)
		}
		for level, f := range flags {
			fresh()
			_, _, se := e.run(append([]string{"config", "set", r.Name, "x", "--config", e.config}, f...)...)
			more, wrong := strings.Contains(se, "holds more than one value"), strings.Contains(se, "is not a setting of")
			if more == r.ConfigSet {
				t.Errorf("%s: the list says configSet %v, and config set says: %s", r.Name, r.ConfigSet, se)
			}
			if r.ConfigSet && wrong == strings.Contains(strings.Join(r.Levels, " "), level) {
				t.Errorf("%s at %s: the list says %v, and config set says: %s", r.Name, level, r.Levels, se)
			}
		}
	}
	_, out, _ = e.run("config", "list")
	for _, want := range []string{"CONFIG SET", "GOES IN", "--doc <doc>/<version>", "smitten config show <setting>"} {
		if !strings.Contains(out, want) {
			t.Errorf("config list does not say %q", want)
		}
	}
}
