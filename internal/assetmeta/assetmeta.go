// Package assetmeta reads assets.smith.json, the image metadata kept in each assets folder,
// strictly, so vet and export find the same problems.
package assetmeta

import (
	"fmt"
	"os"
	"sort"

	"docsmith/internal/jsonc"
	"docsmith/internal/rules"
	"docsmith/internal/settings"
)

// File is the name of the metadata file, the same in every assets folder.
const File = "assets.smith.json"

// Generated is the object a generated image carries.
type Generated struct {
	Brief       string `json:"brief"`
	Render      string `json:"render"`
	BriefHash   string `json:"briefHash"`
	GeneratedAt string `json:"generatedAt"`
}

// Entry is one image's metadata. Alt is a pointer so a missing key can be told from an empty one.
type Entry struct {
	Alt         *string    `json:"alt"`
	Caption     string     `json:"caption"`
	CaptionLong string     `json:"captionLong"`
	Source      string     `json:"source"`
	License     string     `json:"license"`
	Comment     string     `json:"comment"`
	Generated   *Generated `json:"generated"`
}

// Load reads the file at path. A missing file reads as empty with no findings. A file that
// does not parse is bad-json, an unknown field is unknown-field, and an entry with no alt key
// is bad-option. label names the file in findings.
func Load(path, label string) (map[string]Entry, []rules.Finding) {
	m := map[string]Entry{}
	b, err := os.ReadFile(path)
	if err != nil {
		return m, nil
	}
	if err := jsonc.Unmarshal(b, &m); err != nil {
		return map[string]Entry{}, []rules.Finding{settings.DecodeFinding(err, label)}
	}
	var fs []rules.Finding
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if m[k].Alt == nil {
			fs = append(fs, rules.Finding{Rule: rules.BadOption, File: label, Message: fmt.Sprintf("the entry %q has no alt, which is required", k)})
		}
	}
	return m, fs
}
