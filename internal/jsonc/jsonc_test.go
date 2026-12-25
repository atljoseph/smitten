package jsonc

import "testing"

// The comments become spaces, so an offset in the cleaned text is the same place in the file.
func TestCleanKeepsPlaces(t *testing.T) {
	for in, want := range map[string]string{
		"\xef\xbb\xbf{} // x\r\n1": "   {}     \r\n1",
		`{"a//\\": 1/*é*/}`:        `{"a//\\": 1      }`,
		"1 /* open":                "1        ",
		"/*/ 1 */2":                "         2"[1:],
	} {
		if got := string(Clean([]byte(in))); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestCleanAndStrict(t *testing.T) {
	src := []byte("\xef\xbb\xbf{\n // a comment\n \"a\": \"x // not a comment\", /* block */\n \"b\": [1, 2]\n}\n")
	var v struct {
		A string `json:"a"`
		B []int  `json:"b"`
	}
	if err := Unmarshal(src, &v); err != nil {
		t.Fatal(err)
	}
	if v.A != "x // not a comment" || len(v.B) != 2 {
		t.Fatalf("got %+v", v)
	}
	if err := Unmarshal([]byte(`{"b":[1, 2,]}`), &v); err == nil {
		t.Fatal("a trailing comma must be an error")
	}
	err := Unmarshal([]byte(`{"a":"x","zzz":1}`), &v)
	if !IsUnknownField(err) {
		t.Fatalf("want unknown field, got %v", err)
	}
}
