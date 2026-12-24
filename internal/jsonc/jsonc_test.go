package jsonc

import "testing"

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
