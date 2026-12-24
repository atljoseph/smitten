package docsmith

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"docsmith/internal/intake"
	"docsmith/internal/journal"
)

// The three save files a person writes by hand — the intake record, a findings file and an
// iteration round — each show a whole file in the man that owns them. A cold reader must not have to
// learn a shape by failing to write it, so each man holds a complete example, and each example is
// checked against the schema that reads it: the intake record by intake.Load, the other two by
// journal.ValidateFindings and journal.ValidateRound.
//
// The intake example must name every key of intake.Record, read off the struct, so a key added to the
// struct without a place in the man fails here.

var jsonFence = regexp.MustCompile("(?s)```json\n(.*?)```")

// jsonBlocks are the fenced json blocks of a text, in order; none is an empty list.
func jsonBlocks(t *testing.T, text string) []string {
	t.Helper()
	ms := jsonFence.FindAllStringSubmatch(text, -1)
	out := make([]string, 0, len(ms))
	for _, m := range ms {
		out = append(out, m[1])
	}
	return out
}

// recordKeys are the json key names of intake.Record, in the order the struct holds them.
func recordKeys(t *testing.T) []string {
	t.Helper()
	rt := reflect.TypeOf(intake.Record{})
	var out []string
	for i := range rt.NumField() {
		name, _, _ := strings.Cut(rt.Field(i).Tag.Get("json"), ",")
		out = append(out, name)
	}
	return out
}

// intake is a topic of the manual even though no command is named intake, the way settings is.
func TestIntakeIsAManTopic(t *testing.T) {
	e := newEnv(t)
	if !slices.Contains(topics(), "intake") {
		t.Fatalf("intake is not a topic; topics() is %v", topics())
	}
	if _, ok := commands["intake"]; ok {
		t.Error("intake is a command; it is meant to be a man topic with no command")
	}
	code, out, se := e.run("man", "show", "intake")
	if code != 0 {
		t.Fatalf("man show intake: exit %d %s", code, se)
	}
	if len(out) < 500 {
		t.Errorf("man show intake is %d bytes, too short to hold a schema:\n%s", len(out), out)
	}
}

// man show intake names every key of the record and holds a complete example that intake.Load reads
// with no findings, so the example is the shape vet accepts and not a plausible guess.
func TestIntakeManHoldsEveryKeyAndAWholeFile(t *testing.T) {
	e := newEnv(t)
	_, out, se := e.run("man", "show", "intake")
	if se != "" {
		t.Fatalf("man show intake: %s", se)
	}
	for _, k := range recordKeys(t) {
		if !strings.Contains(out, k) {
			t.Errorf("man show intake never names the record key %q", k)
		}
	}
	blocks := jsonBlocks(t, out)
	if len(blocks) == 0 {
		t.Fatalf("man show intake holds no ```json example:\n%s", out)
	}
	var loaded bool
	for i, b := range blocks {
		dir := t.TempDir()
		p := filepath.Join(dir, intake.File)
		if err := os.WriteFile(p, []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
		rec, fs := intake.Load(p, intake.File)
		if len(fs) > 0 {
			t.Errorf("intake example %d does not load: %v", i+1, fs)
			continue
		}
		if rec == nil {
			t.Errorf("intake example %d loaded as no record", i+1)
			continue
		}
		loaded = true
	}
	if !loaded {
		t.Errorf("no intake example loads cleanly; %d block(s)", len(blocks))
	}
}

// reviews man and iterations man each hold a whole file of their own, checked against the schema
// `reviews save` and `iterations save` enforce.
func TestReviewsAndIterationsManHoldAWholeFile(t *testing.T) {
	for _, tc := range []struct {
		topic  string
		what   string
		check  func([]byte) []journal.Problem
		need   []string
		absent func([]byte) bool
	}{
		{"reviews", "findings file", journal.ValidateFindings,
			[]string{"reviewer", "manuscriptHash", "from", "reads", "findings"},
			func(b []byte) bool { return strings.Contains(string(b), "\"severity\"") }},
		{"iterations", "round file", journal.ValidateRound,
			[]string{"round", "intended", "clean"},
			func(b []byte) bool { return strings.Contains(string(b), "\"fixes\"") }},
	} {
		e := newEnv(t)
		_, out, se := e.run(tc.topic, "man")
		if se != "" {
			t.Fatalf("%s man: %s", tc.topic, se)
		}
		var ok bool
		for i, b := range jsonBlocks(t, out) {
			var m map[string]any
			if err := json.Unmarshal([]byte(b), &m); err != nil {
				continue
			}
			miss := false
			for _, k := range tc.need {
				if _, has := m[k]; !has {
					miss = true
				}
			}
			if miss {
				continue
			}
			if ps := tc.check([]byte(b)); len(ps) > 0 {
				t.Errorf("%s man example %d does not fit the %s schema: %v", tc.topic, i+1, tc.what, ps)
				continue
			}
			if !tc.absent([]byte(b)) {
				t.Errorf("%s man example %d leaves out the part that matters", tc.topic, i+1)
				continue
			}
			ok = true
		}
		if !ok {
			t.Errorf("%s man holds no whole %s example that fits the schema:\n%.400s", tc.topic, tc.what, out)
		}
	}
}
