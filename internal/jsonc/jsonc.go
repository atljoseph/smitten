// Package jsonc is the one config reader: JSON that may carry // and /* */ comments,
// decoded strictly so an unknown key is an error.
package jsonc

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Clean blanks the comments in b and a leading byte-order mark with spaces, so every other byte
// stays where it was.
func Clean(b []byte) []byte {
	out := bytes.Clone(b)
	blank := func(from, to int) {
		for i := from; i < min(to, len(out)); i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = ' '
			}
		}
	}
	if bytes.HasPrefix(b, []byte("\xef\xbb\xbf")) {
		blank(0, 3)
	}
	inStr := false
	for i := 0; i < len(b); i++ {
		switch {
		case inStr && b[i] == '\\':
			i++
		case b[i] == '"':
			inStr = !inStr
		case inStr:
		case bytes.HasPrefix(b[i:], []byte("//")):
			end := len(b)
			if n := bytes.IndexByte(b[i:], '\n'); n >= 0 {
				end = i + n
			}
			blank(i, end)
			i = end
		case bytes.HasPrefix(b[i:], []byte("/*")):
			end := len(b)
			if n := bytes.Index(b[i+2:], []byte("*/")); n >= 0 {
				end = i + n + 4
			}
			blank(i, end)
			i = end - 1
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
