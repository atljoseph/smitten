package ordjson

import (
	"encoding/json"
	"testing"
)

func TestSet(t *testing.T) {
	for _, tc := range []struct{ name, in, val, want string }{
		{"add", "{\n  // mine\n  \"a\": {\"b\": 1}, /* two */\n  \"c\": 2 // tail\n}\n", `"x"`, "{\n  // mine\n  \"a\": {\"b\": 1}, /* two */\n  \"c\": 2, // tail\n  \"open\": \"x\"\n}\n"},
		{"add, four spaces", "{\n    \"a\": 1\n}\n", `"x"`, "{\n    \"a\": 1,\n    \"open\": \"x\"\n}\n"},
		{"add, Windows lines", "{\r\n  \"a\": 1\r\n}\r\n", `"x"`, "{\r\n  \"a\": 1,\r\n  \"open\": \"x\"\r\n}\r\n"},
		{"add, comment before }", "{\n  \"a\": 1\n  // \"open\": \"old\"\n}", `"x"`, "{\n  \"a\": 1,\n  // \"open\": \"old\"\n  \"open\": \"x\"\n}"},
		{"add on one line", `{"a": "// no"}`, `"x"`, `{"a": "// no", "open": "x"}`},
		{"add to nothing", "{}\n", `"x"`, "{\n  \"open\": \"x\"\n}\n"},
		{"add to a comment", "{\n  // mine\n}\n", `"x"`, "{\n  // mine\n  \"open\": \"x\"\n}\n"},
		{"change", "\xef\xbb\xbf{\n  \"open\": /* was */ \"y\", // why\n  \"a\": 1\n}\n", `"x"`, "\xef\xbb\xbf{\n  \"open\": /* was */ \"x\", // why\n  \"a\": 1\n}\n"},
		{"not a nested one", `{"a": {"open": 1}}`, `"x"`, `{"a": {"open": 1}, "open": "x"}`},
		{"take out the first", "{\n  \"open\": \"y\",\n  // mine\n  \"a\": 1\n}\n", "", "{\n  // mine\n  \"a\": 1\n}\n"},
		{"take out the last", "{\n  \"a\": 1, // mine\n  \"open\": \"y\" // why\n}\n", "", "{\n  \"a\": 1 // mine\n   // why\n}\n"},
		{"take out the only one", "{\n  \"open\": \"y\"\n}\n", "", "{\n}\n"},
		{"take out one that is not there", "{\"a\": 1}", "", "{\"a\": 1}"},
	} {
		var val json.RawMessage
		if tc.val != "" {
			val = json.RawMessage(tc.val)
		}
		got, err := Set([]byte(tc.in), "open", val)
		if err != nil || string(got) != tc.want {
			t.Errorf("%s: %v, got\n%q\nwant\n%q", tc.name, err, got, tc.want)
			continue
		}
		ms, err := Members(got)
		if i := Find(ms, "open"); err != nil || (i >= 0) != (val != nil) {
			t.Errorf("%s: reads back as %v, %v", tc.name, ms, err)
		}
	}
	for _, bad := range []string{"", "[1]", `{"a": 1`, `{"a": 1,}`, `{"a": 1} {}`} {
		if got, err := Set([]byte(bad), "open", json.RawMessage(`"x"`)); err == nil {
			t.Errorf("%q: no error, got %q", bad, got)
		}
	}
}
