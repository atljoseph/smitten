package rules

import (
	"fmt"
	"sort"
	"strings"
)

// ImageStatus says how an image source resolved.
type ImageStatus int

const (
	ImageOK         ImageStatus = iota // found in a declared alias folder
	ImageWeb                           // http:// or https://
	ImageAbsolute                      // an absolute path
	ImageDotPath                       // starts with a dot, or has an empty, . or .. part
	ImageNotAlias                      // starts with a folder that is not a declared alias
	ImageNotFound                      // a valid source that no alias folder holds
	ImageNotPicture                    // a file that is there, of a kind or a name no export takes
)

// ImageRef is one Image node found in the Pandoc JSON, as the Image edit resolved it.
type ImageRef struct {
	Src    string
	Abs    string // absolute path when Status is ImageOK
	Status ImageStatus
	File   string // the file that holds the image: manuscript.typ
}

// CheckImages gives undeclared-asset and the image half of broken-link.
func CheckImages(images []ImageRef) []Finding {
	var out []Finding
	for _, im := range images {
		switch im.Status {
		case ImageWeb:
			out = append(out, Finding{UndeclaredAsset, im.File, fmt.Sprintf("image %q is a web address; smitten sends nothing anywhere, so save the file and use a declared alias", im.Src)})
		case ImageAbsolute:
			out = append(out, Finding{UndeclaredAsset, im.File, fmt.Sprintf("image %q is an absolute path; use a bare file name or a path that starts with a declared alias", im.Src)})
		case ImageDotPath:
			out = append(out, Finding{UndeclaredAsset, im.File, fmt.Sprintf("image %q starts with a dot or has //, . or .. in its path; use a bare file name or a path that starts with a declared alias", im.Src)})
		case ImageNotAlias:
			out = append(out, Finding{UndeclaredAsset, im.File, fmt.Sprintf("image %q starts with a folder that is not a declared alias", im.Src)})
		case ImageNotFound:
			out = append(out, Finding{BrokenLink, im.File, fmt.Sprintf("image %q is not in any declared asset folder (letter case must match)", im.Src)})
		case ImageNotPicture:
			out = append(out, Finding{BadOption, im.File, fmt.Sprintf("image %q cannot be placed: a picture is a png, jpg, jpeg, gif, svg or webp file, and its name does not start with a dot", im.Src)})
		}
	}
	return out
}

// CheckLinks gives the link half of broken-link, read from Pandoc's JSON: a link must go to
// a heading that exists, a web address or mailto:. Anything else is an error, since the
// assembled text has no file for a link to be relative to.
func CheckLinks(doc any, file string) []Finding {
	ids := map[string]bool{}
	var links []string
	Walk(doc, func(m map[string]any) {
		switch m["t"] {
		case "Header":
			if c, ok := m["c"].([]any); ok && len(c) == 3 {
				if attr, ok := c[1].([]any); ok && len(attr) > 0 {
					if id, ok := attr[0].(string); ok && id != "" {
						ids[id] = true
					}
				}
			}
		case "Span":
			// Pandoc's Typst reader turns a label written on the heading's own line into an empty span
			if c, ok := m["c"].([]any); ok && len(c) == 2 {
				if attr, ok := c[0].([]any); ok && len(attr) > 0 {
					if id, ok := attr[0].(string); ok && id != "" {
						ids[id] = true
					}
				}
			}
		case "Link":
			if c, ok := m["c"].([]any); ok && len(c) == 3 {
				if tgt, ok := c[2].([]any); ok && len(tgt) > 0 {
					if u, ok := tgt[0].(string); ok {
						links = append(links, u)
					}
				}
			}
		}
	})
	var out []Finding
	for _, u := range links {
		lower := strings.ToLower(u)
		switch {
		case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"), strings.HasPrefix(lower, "mailto:"):
		case strings.HasPrefix(u, "#"):
			if !ids[u[1:]] {
				out = append(out, Finding{BrokenLink, file, fmt.Sprintf("link %q goes to a heading that does not exist", u)})
			}
		default:
			out = append(out, Finding{BrokenLink, file, fmt.Sprintf("link %q is not a heading, a web address or mailto:", u)})
		}
	}
	return out
}

// Walk calls fn for every JSON object in the tree, parents before children.
func Walk(v any, fn func(map[string]any)) {
	switch t := v.(type) {
	case map[string]any:
		fn(t)
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			Walk(t[k], fn)
		}
	case []any:
		for _, c := range t {
			Walk(c, fn)
		}
	}
}
