package ordjson

import (
	"bytes"
	"encoding/json"
	"fmt"

	"smitten/internal/jsonc"
)

// Set gives b with key set to val, or taken out when val is nil. Only that key's text changes, so
// comments, order and spacing stay as the person wrote them.
func Set(b []byte, key string, val json.RawMessage) ([]byte, error) {
	clean := jsonc.Clean(b)
	dec := json.NewDecoder(bytes.NewReader(clean))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, fmt.Errorf("not a JSON object")
	}
	open := int(dec.InputOffset())
	at := func() int { return int(dec.InputOffset()) }
	type span struct{ key, val, end int }
	var found, last *span
	first := -1
	for dec.More() {
		from := at()
		k, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var v json.RawMessage
		m := &span{key: from + bytes.IndexByte(clean[from:], '"')}
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		m.end = at()
		m.val = m.end - len(v)
		if first < 0 {
			first = m.key
		}
		if k == key {
			found = m
		}
		last = m
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	brace := at() - 1
	if len(bytes.TrimSpace(clean[at():])) > 0 {
		return nil, fmt.Errorf("unexpected data after the JSON value")
	}
	cut := func(from, to int, with string) []byte {
		return append(append(bytes.Clone(b[:from]), with...), b[to:]...)
	}
	switch {
	case found != nil && val != nil:
		return cut(found.val, found.end, string(val)), nil
	case found != nil:
		return remove(b, clean, found.key, found.end), nil
	case val == nil:
		return b, nil
	}
	nl := "\n"
	if bytes.Contains(b, []byte("\r\n")) {
		nl = "\r\n"
	}
	name, _ := json.Marshal(key)
	entry := string(name) + ": " + string(val)
	tail := open + len(bytes.TrimRight(b[open:brace], " \t\r\n")) // the end of the last value or comment
	ownLine := bytes.IndexByte(b[tail:brace], '\n') >= 0
	if last == nil {
		if ownLine {
			return cut(tail, tail, nl+"  "+entry), nil
		}
		return cut(tail, brace, nl+"  "+entry+nl), nil
	}
	if !ownLine {
		return cut(last.end, last.end, ", "+entry), nil
	}
	indent := b[bytes.LastIndexByte(b[:first], '\n')+1 : first]
	if len(bytes.TrimSpace(indent)) > 0 {
		indent = []byte("  ")
	}
	out := append(bytes.Clone(b[:last.end]), ',')
	out = append(out, b[last.end:tail]...)
	return append(append(out, nl+string(indent)+entry...), b[tail:]...), nil
}

// remove takes out the key and value from from to to, one comma, and the line when nothing else is on it.
func remove(b, clean []byte, from, to int) []byte {
	comma := -1
	if rest := bytes.TrimLeft(clean[to:], " \t\r\n"); rest[0] == ',' {
		comma = len(clean) - len(rest)
		if len(bytes.TrimSpace(b[to:comma])) == 0 {
			to, comma = comma+1, -1
		}
	} else if before := bytes.TrimRight(clean[:from], " \t\r\n"); before[len(before)-1] == ',' {
		comma = len(before) - 1
	}
	start := bytes.LastIndexByte(b[:from], '\n') + 1
	end := len(b)
	if n := bytes.IndexByte(b[to:], '\n'); n >= 0 {
		end = to + n + 1
	}
	if start > 0 && len(bytes.TrimSpace(b[start:from])) == 0 && len(bytes.TrimSpace(b[to:end])) == 0 {
		from, to = start, end
	}
	var out []byte
	for i, c := range b {
		if i != comma && (i < from || i >= to) {
			out = append(out, c)
		}
	}
	return out
}
