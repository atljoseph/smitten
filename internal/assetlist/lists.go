package assetlist

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"smitten/internal/assemble"
	"smitten/internal/assetmeta"
	"smitten/internal/cli"
	"smitten/internal/settings"
)

var imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true}

// tiers are the tiers of an assets folder in the order they print.
var tiers = []string{"built-in", "global", "workspace", "doc", "manuscript"}

// tierFile is the settings file each tier is set in.
var tierFile = map[string]string{"built-in": "built-in", "global": "user.smit.json", "workspace": "work.smit.json", "doc": "doc.smit.json", "manuscript": "manuscript.smit.json"}

func tierIndex(name string) int {
	for i, t := range tiers {
		if t == name {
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
		t := cli.Table{Head: []string{"ALIAS", "SET BY", "SET IN", "IMAGES", "ENTRIES", "FOLDER"}}
		for _, r := range rs {
			by := r.Doc
			if r.Version != "" {
				by += "/" + r.Version
			}
			t.Rows = append(t.Rows, []string{r.Alias, by, tierFile[r.Tier], strconv.Itoa(r.Images), strconv.Itoa(r.Entries), r.Folder})
		}
		c.Table(t)
	}, func() { c.Outf(""); c.Outf("Run smitten image list for the pictures in them.") })
}

// PictureRow is one picture in image list.
type PictureRow struct {
	Workspace string `json:"workspace,omitempty"`
	Alias     string `json:"alias"`
	File      string `json:"file"`
	// Docs are the versions that can use the picture, each as doc/version.
	Docs        []string `json:"docs"`
	Alt         string   `json:"alt,omitempty"`
	Caption     string   `json:"caption,omitempty"`
	CaptionLong string   `json:"captionLong,omitempty"`
	Source      string   `json:"source,omitempty"`
	License     string   `json:"license,omitempty"`
	Comment     string   `json:"comment,omitempty"`
	// Entry is false for a picture with no entry in assets.smit.json.
	Entry bool `json:"entry"`
}

// altLen is how much of the alt text image list prints; image show and --json have all of it.
const altLen = 80

// RunImages is image list: one line per picture of the assets folders the versions use, a folder
// several versions share listed once, filtered by words that must all be in its file name, alt,
// caption, captionLong, source or license.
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
		type folder struct{ alias, dir string }
		users := map[folder][]string{}
		var folders []folder
		for _, res := range vs {
			for _, a := range res.Aliases {
				k, v := folder{a.Name, a.Dir}, res.Doc+"/"+res.Version
				if users[k] == nil {
					folders = append(folders, k)
				}
				if !slices.Contains(users[k], v) {
					users[k] = append(users[k], v)
				}
			}
		}
		var out []PictureRow
		for _, a := range folders {
			m, _ := assetmeta.Load(filepath.Join(a.dir, assetmeta.File), assetmeta.File)
			for _, f := range imageFiles(a.dir) {
				e, has := m[f]
				r := PictureRow{Alias: a.alias, File: f, Docs: users[a], Entry: has,
					Caption: e.Caption, CaptionLong: e.CaptionLong, Source: e.Source, License: e.License, Comment: e.Comment}
				if e.Alt != nil {
					r.Alt = *e.Alt
				}
				if sc.matches(strings.Join([]string{f, r.Alt, r.Caption, r.CaptionLong, r.Source, r.License}, "\n")) {
					out = append(out, r)
				}
			}
		}
		return out, 0
	}
	return run(sc, rows, func(r *PictureRow, n string) { r.Workspace = n }, func(rs []PictureRow) {
		t := cli.Table{Head: []string{"DOC", "PICTURE", "ALT TEXT"}, Cut: true}
		var shared []string // one line per folder that several versions use
		for _, r := range rs {
			alt := cli.Shorten(strings.Join(strings.Fields(r.Alt), " "), altLen)
			doc := r.Docs[0]
			if n := len(r.Docs) - 1; n > 0 {
				line := r.Alias + " of " + doc + " is also in " + strings.Join(r.Docs[1:], ", ")
				if !slices.Contains(shared, line) {
					shared = append(shared, line)
				}
				doc += " and " + strconv.Itoa(n) + " more"
			}
			if !r.Entry {
				alt = "(no entry in assets.smit.json)"
			}
			t.Rows = append(t.Rows, []string{doc, r.Alias + "/" + r.File, alt})
		}
		c.Table(t)
		if len(shared) > 0 {
			c.Outf("")
		}
		for _, l := range shared {
			c.Outf("%s", l)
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
		t := cli.Table{Head: []string{"DOC", "WHERE", "NAME", "LINK"}}
		for _, r := range rs {
			link := r.URL
			if link == "" {
				link = "(not in links)"
			}
			t.Rows = append(t.Rows, []string{r.Doc + "/" + r.Version, r.File + ":" + strconv.Itoa(r.Line), r.Name, link})
		}
		c.Table(t)
	}, nil)
}
