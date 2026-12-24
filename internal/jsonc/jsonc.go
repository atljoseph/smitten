// Package jsonc is the one config reader: JSON that may carry // and /* */ comments,
// decoded strictly so an unknown key is an error.
package jsonc

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Clean removes comments from b and drops a leading byte-order mark.
func Clean(b []byte) []byte {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	out := make([]byte, 0, len(b))
	inStr := false
	for i := 0; i < len(b); i++ {
		c := b[i]
		if inStr {
			out = append(out, c)
			if c == '\\' && i+1 < len(b) {
				i++
				out = append(out, b[i])
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch {
		case c == '"':
			inStr = true
			out = append(out, c)
		case c == '/' && i+1 < len(b) && b[i+1] == '/':
			for i < len(b) && b[i] != '\n' {
				i++
			}
			if i < len(b) {
				out = append(out, '\n')
			}
		case c == '/' && i+1 < len(b) && b[i+1] == '*':
			i += 2
			for i+1 < len(b) && !(b[i] == '*' && b[i+1] == '/') {
				i++
			}
			i++
			out = append(out, ' ')
		default:
			out = append(out, c)
		}
	}
	return out
}

// Unmarshal decodes b into v and rejects any key v does not have, nested ones included.
func Unmarshal(b []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(Clean(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if dec.More() {
		return errTrailing
	}
	return nil
}

type trailingErr struct{}

func (trailingErr) Error() string { return "unexpected data after the JSON value" }

var errTrailing error = trailingErr{}

// IsUnknownField reports whether err came from a key the struct does not have.
func IsUnknownField(err error) bool {
	return err != nil && strings.HasPrefix(err.Error(), "json: unknown field")
}
