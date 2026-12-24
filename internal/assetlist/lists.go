package assetlist

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"docsmith/internal/assemble"
	"docsmith/internal/assetmeta"
	"docsmith/internal/cli"
	"docsmith/internal/settings"
)

var imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true}

// tiers are the tiers of an assets folder in the order they print, with their headings.
var tiers = []struct{ name, heading string }{
	{"built-in", "built-in"}, {"global", "global (user.smith.json)"}, {"workspace", "workspace (work.smith.json)"},
	{"doc", "doc (doc.smith.json)"}, {"manuscript", "manuscript (manuscript.smith.json)"},
}

func tierIndex(name string) int {
	for i, t := range tiers {
		if t.name == name {
			return i
		}
	}
	return len(tiers)
}

func tierOf(l settings.Level) string {
	switch l {
	case settings.BuiltIn:
		return "built-in"
	case settings.User:
		return "global"
	case settings.Workspace:
		return "workspace"
	case settings.Doc:
		return "doc"
	}
	return "manuscript"
}

// imageFiles lists the image files of a folder, sorted.
func imageFiles(dir string) []string {
	var out []string
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if !e.IsDir() && imageExt[strings.ToLower(filepath.Ext(e.Name()))] {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// rel is dir relative to the workspace, with forward slashes.
func rel(ws, dir string) string {
	if r, err := filepath.Rel(ws, dir); err == nil {
		return filepath.ToSlash(r)
	}
	return filepath.ToSlash(dir)
}

// FolderRow is one assets folder in assets list.
type FolderRow struct {
	Workspace string `json:"workspace,omitempty"`
	Alias     string `json:"alias"`
	Folder    string `json:"folder"`
	Tier      string `json:"tier"`
	Images    int    `json:"images"`
	Entries   int    `json:"entries"`
	// Doc and Version say which doc or version declares it, for the doc and manuscript tiers.
	Doc     string `json:"doc,omitempty"`
	Version string `json:"version,omitempty"`
}

// RunAssets is assets list: the assets folders by tier (global, workspace, doc, manuscript), each
// with its alias, folder, image count and entry count; only a tier that holds something prints.
func RunAssets(args []string, c cli.IO) int {
	sc, code := open("assets list", args, c, false)
	if sc == nil {
		return code
	}
	rows := func(ws string) ([]FolderRow, int) {
		vs, rc := sc.versions(ws)
		if rc != 0 {
			return nil, rc
		}
		seen := map[string]bool{}
		var out []FolderRow
		for _, res := range vs {
			for _, a := range res.Aliases {
				r := FolderRow{Alias: a.Name, Folder: rel(ws, a.Dir), Tier: tierOf(a.Level)}
				switch a.Level {
				case settings.Doc:
					r.Doc = res.Doc
				case settings.Manuscript:
					r.Doc, r.Version = res.Doc, res.Version
				case settings.BuiltIn:
					r.Folder = "built-in"
				}
				key := r.Tier + "|" + r.Alias + "|" + a.Dir + "|" + r.Doc + "|" + r.Version
				if seen[key] {
					continue
				}
				seen[key] = true
				r.Images = len(imageFiles(a.Dir))
				if r.Tier == "built-in" && r.Images == 0 {
					continue // a built-in folder that holds no image is not worth a line
				}
				m, _ := assetmeta.Load(filepath.Join(a.Dir, assetmeta.File), assetmeta.File)
				r.Entries = len(m)
				out = append(out, r)
			}
		}
		sort.SliceStable(out, func(i, j int) bool { return tierIndex(out[i].Tier) < tierIndex(out[j].Tier) })
		return out, 0
	}
	return run(sc, rows, func(r *FolderRow, n string) { r.Workspace = n }, func(rs []FolderRow) {
		first := true
		for _, t := range tiers {
			var in []FolderRow
			for _, r := range rs {
				if r.Tier == t.name {
					in = append(in, r)
				}
			}
			if len(in) == 0 {
				continue
			}
			if !first {
				c.Outf("")
			}
			first = false
			c.Outf("%s", t.heading)
			for _, r := range in {
				line := r.Alias + "  " + r.Folder + "  " + count(r.Images, "image", "images") + "  " + count(r.Entries, "entry", "entries")
				if r.Version != "" {
					line += "  " + r.Doc + "/" + r.Version
				} else if r.Doc != "" {
					line += "  " + r.Doc
				}
				c.Outf("  %s", line)
			}
		}
	}, func() { c.Outf(""); c.Outf("Run docsmith image list for the pictures in them.") })
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// PictureRow is one picture in image list.
type PictureRow struct {
	Workspace   string `json:"workspace,omitempty"`
	Doc         string `json:"doc"`
	Version     string `json:"version"`
	Alias       string `json:"alias"`
	File        string `json:"file"`
	Alt         string `json:"alt,omitempty"`
	Caption     string `json:"caption,omitempty"`
	CaptionLong string `json:"captionLong,omitempty"`
	Source      string `json:"source,omitempty"`
	License     string `json:"license,omitempty"`
	Comment     string `json:"comment,omitempty"`
	// Entry is false for a picture with no entry in assets.smith.json.
	Entry bool `json:"entry"`
}

// RunImages is image list: one line per picture of every assets folder a version uses, filtered by
// words that must all be in its file name, alt, caption, captionLong, source or license.
func RunImages(args []string, c cli.IO) int {
	sc, code := open("image list", args, c, true)
	if sc == nil {
		return code
	}
	rows := func(ws string) ([]PictureRow, int) {
		vs, rc := sc.versions(ws)
		if rc != 0 {
			return nil, rc
		}
		var out []PictureRow
		for _, res := range vs {
			done := map[string]bool{}
			for _, a := range res.Aliases {
				if done[a.Name+"|"+a.Dir] {
					continue
				}
				done[a.Name+"|"+a.Dir] = true
				m, _ := assetmeta.Load(filepath.Join(a.Dir, assetmeta.File), assetmeta.File)
				for _, f := range imageFiles(a.Dir) {
					e, has := m[f]
					r := PictureRow{Doc: res.Doc, Version: res.Version, Alias: a.Name, File: f, Entry: has,
						Caption: e.Caption, CaptionLong: e.CaptionLong, Source: e.Source, License: e.License, Comment: e.Comment}
					if e.Alt != nil {
						r.Alt = *e.Alt
					}
					if sc.matches(strings.Join([]string{f, r.Alt, r.Caption, r.CaptionLong, r.Source, r.License}, "\n")) {
						out = append(out, r)
					}
				}
			}
		}
		return out, 0
	}
	return run(sc, rows, func(r *PictureRow, n string) { r.Workspace = n }, func(rs []PictureRow) {
		for _, r := range rs {
			alt := r.Alt
			if !r.Entry {
				alt = "(no entry in assets.smith.json)"
			}
			c.Outf("%s/%s  %s/%s  %s", r.Doc, r.Version, r.Alias, r.File, alt)
		}
	}, nil)
}

// QRRow is one QR code in qr list.
type QRRow struct {
	Workspace string `json:"workspace,omitempty"`
	Doc       string `json:"doc"`
	Version   string `json:"version"`
	// Name is the link name the call gives; empty when it writes the URL itself.
	Name string `json:"name,omitempty"`
	// URL is the address the code encodes; empty when the name is in no links.
	URL  string `json:"url"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// RunQR is qr list: every QR code in the manuscripts, with the link name, the URL and where the
// call is, filtered by words that must all be in the name or the URL.
func RunQR(args []string, c cli.IO) int {
	sc, code := open("qr list", args, c, true)
	if sc == nil {
		return code
	}
	rows := func(ws string) ([]QRRow, int) {
		vs, rc := sc.versions(ws)
		if rc != 0 {
			return nil, rc
		}
		var out []QRRow
		for _, res := range vs {
			_, _, files := assemble.AssembleFiles(filepath.Join(res.VersionDir, assemble.Manuscript), func(p string) string { return p })
			for _, f := range files {
				text, err := assemble.ReadText(f)
				if err != nil {
					continue
				}
				for _, u := range assemble.QRUses(text) {
					r := QRRow{Doc: res.Doc, Version: res.Version, File: rel(res.VersionDir, f), Line: u.Line}
					if strings.Contains(u.Value, "://") {
						r.URL = u.Value
					} else {
						r.Name, r.URL = u.Value, res.Settings.Links[u.Value]
					}
					if sc.matches(r.Name + "\n" + r.URL) {
						out = append(out, r)
					}
				}
			}
		}
		return out, 0
	}
	return run(sc, rows, func(r *QRRow, n string) { r.Workspace = n }, func(rs []QRRow) {
		for _, r := range rs {
			line := r.Doc + "/" + r.Version + "  "
			switch {
			case r.Name != "" && r.URL == "":
				line += r.Name + "  (not in links)"
			case r.Name != "":
				line += r.Name + "  " + r.URL
			default:
				line += r.URL
			}
			c.Outf("%s  %s:%d", line, r.File, r.Line)
		}
	}, nil)
}
