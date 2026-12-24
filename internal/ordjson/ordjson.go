// Package ordjson edits a JSON object without disturbing it: keys stay in file order with their
// values as written. themes colors new and themes layouts new use it to add to work.smith.json.
package ordjson

import (
	"bytes"
	"encoding/json"
	"fmt"

	"docsmith/internal/jsonc"
)

// Member is one key of a JSON object with its value as written.
type Member struct {
	Key string
	Val json.RawMessage
}

// Members reads a JSON object (comments allowed) as its keys in order.
func Members(b []byte) ([]Member, error) {
	dec := json.NewDecoder(bytes.NewReader(jsonc.Clean(b)))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, fmt.Errorf("not a JSON object")
	}
	var out []Member
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		out = append(out, Member{k.(string), v})
	}
	return out, nil
}

// Object writes members back as indented JSON, keys in the order given. indent is the indent of
// the line the object starts on.
func Object(ms []Member, indent string) (json.RawMessage, error) {
	var b bytes.Buffer
	b.WriteString("{")
	for i, m := range ms {
		k, _ := json.Marshal(m.Key)
		var v bytes.Buffer
		if err := json.Indent(&v, m.Val, indent+"  ", "  "); err != nil {
			return nil, err
		}
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n" + indent + "  " + string(k) + ": " + v.String())
	}
	if len(ms) > 0 {
		b.WriteString("\n" + indent)
	}
	b.WriteString("}")
	return b.Bytes(), nil
}

// Find is the index of key in ms, or -1.
func Find(ms []Member, key string) int {
	for i, m := range ms {
		if m.Key == key {
			return i
		}
	}
	return -1
}
