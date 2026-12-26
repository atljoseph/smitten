package imageedit

import (
	"bytes"
	"encoding/json"
	"image"
	_ "image/gif"  // the formats whose size is read
	_ "image/jpeg" // the formats whose size is read
	_ "image/png"  // the formats whose size is read
	"os"
	"path/filepath"
	"strings"

	"smitten/internal/cli"
	"smitten/internal/fsutil"
	"smitten/internal/ordjson"
	"smitten/internal/settings"
)

// findFile finds file in dir, matching every letter's case, or "".
func findFile(dir, file string) string {
	p, _ := settings.ExactPath(dir, file)
	return p
}

// RunShow is image show: the entry and the file's info.
func RunShow(args []string, c cli.IO) int {
	r, pos, code := start("image show", ShowFlags, args, c)
	if r == nil {
		return code
	}
	if len(pos) != 1 {
		c.Errf("%s: give one <alias>/<file>; use %s <alias>/<file> [--doc <doc>[/<version>]]", r.cmd, r.cmd)
		return 2
	}
	alias, file, ok := r.picture(pos[0])
	if !ok {
		return 2
	}
	dir, code := r.open(alias)
	if code != 0 {
		return code
	}
	in, name, ok := r.folder(dir, file)
	if !ok {
		return 1
	}
	path := findFile(dir, file)
	if path == "" {
		c.Errf("%s: there is no file %q in %s", r.cmd, file, dir)
		return 1
	}
	st, err := os.Stat(path)
	if err != nil {
		c.Errf("%s: %v", r.cmd, err)
		return 1
	}
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	if format == "jpg" {
		format = "jpeg"
	}
	var w, h int
	if f, err := os.Open(path); err == nil {
		if cfg, name, err := image.DecodeConfig(f); err == nil {
			w, h, format = cfg.Width, cfg.Height, name
		}
		f.Close()
	}
	ms, err := readMeta(metaPath(in))
	if err != nil {
		c.Errf("%s: cannot read %s: %v", r.cmd, metaPath(in), err)
		return 2
	}
	var entry []ordjson.Member
	if i := ordjson.Find(ms, name); i >= 0 {
		if entry, err = ordjson.Members(ms[i].Val); err != nil {
			c.Errf("%s: the entry %q is not an object: %v", r.cmd, file, err)
			return 2
		}
	}
	if r.str("json") == "true" {
		out := map[string]any{"alias": alias, "file": file, "path": path, "bytes": st.Size(), "format": format, "entry": nil}
		if w > 0 {
			out["width"], out["height"] = w, h
		}
		if entry != nil {
			var e map[string]json.RawMessage
			json.Unmarshal(ms[ordjson.Find(ms, name)].Val, &e)
			out["entry"] = e
		}
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.Encode(out)
		c.Stdout.Write(b.Bytes())
		return 0
	}
	c.Outf("%s/%s", alias, file)
	if entry == nil {
		c.Outf("  entry: none in %s", filepath.Base(metaPath(in)))
	}
	for _, m := range entry {
		var v any
		json.Unmarshal(m.Val, &v)
		if s, ok := v.(string); ok {
			c.Outf("  %s: %s", m.Key, s)
		} else {
			c.Outf("  %s: %s", m.Key, m.Val)
		}
	}
	c.Outf("  path: %s", path)
	c.Outf("  bytes: %d", st.Size())
	if w > 0 {
		c.Outf("  size: %d x %d pixels", w, h)
	}
	c.Outf("  format: %s", format)
	return 0
}

// RunAdd is image add: copy the file into the alias's folder and write its entry.
func RunAdd(args []string, c cli.IO) int {
	r, pos, code := start("image add", AddFlags, args, c)
	if r == nil {
		return code
	}
	if len(pos) != 2 {
		c.Errf("%s: give <file> and <alias>; use %s <file> <alias> --alt \"<text>\" [--doc <doc>[/<version>]]", r.cmd, r.cmd)
		return 2
	}
	if !r.given("alt") {
		c.Errf("%s: --alt \"<text>\" is required: an entry with no alt is a bad-option in vet", r.cmd)
		return 2
	}
	src := settings.AbsFrom(c.HomeDir, c.WorkDir, pos[0])
	body, err := os.ReadFile(src)
	if err != nil || filepath.Base(src) == "" {
		c.Errf("%s: cannot read %s", r.cmd, src)
		return 2
	}
	name := filepath.Base(src)
	if !imageExt[strings.ToLower(filepath.Ext(name))] {
		c.Errf("%s: %s is not an image file (png, jpg, jpeg, gif, svg or webp)", r.cmd, name)
		return 2
	}
	dir, code := r.open(pos[1])
	if code != 0 {
		return code
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.Errf("%s: %v", r.cmd, err)
		return 2
	}
	unlock, ok := r.lock(dir)
	if !ok {
		return 2
	}
	defer unlock()
	meta := metaPath(dir)
	ms, err := readMeta(meta)
	if err != nil {
		c.Errf("%s: cannot read %s: %v", r.cmd, meta, err)
		return 2
	}
	if _, err := os.Stat(filepath.Join(dir, name)); err == nil || findFile(dir, name) != "" {
		c.Errf("%s: %s is already in %s; nothing was changed", r.cmd, name, dir)
		return 1
	}
	if ordjson.Find(ms, name) >= 0 {
		c.Errf("%s: %s is already in %s; nothing was changed", r.cmd, name, filepath.Base(meta))
		return 1
	}
	ev, err := entryJSON(r.entryMembers())
	if err != nil {
		c.Errf("%s: %v", r.cmd, err)
		return 2
	}
	dst := filepath.Join(dir, name)
	if err := fsutil.WriteAtomic(dst, body); err != nil {
		c.Errf("%s: %v", r.cmd, err)
		return 2
	}
	if err := writeMeta(meta, append(ms, ordjson.Member{Key: name, Val: ev})); err != nil {
		os.Remove(dst)
		c.Errf("%s: cannot change %s: %v", r.cmd, meta, err)
		return 2
	}
	c.Outf("%s/%s in %s", pos[1], name, dst)
	return 0
}

var imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true}

// RunUpdate is image update: change the fields given.
func RunUpdate(args []string, c cli.IO) int {
	r, pos, code := start("image update", UpdateFlags, args, c)
	if r == nil {
		return code
	}
	if len(pos) != 1 {
		c.Errf("%s: give one <alias>/<file>; use %s <alias>/<file> [--alt <text>] [--caption <text>] ...", r.cmd, r.cmd)
		return 2
	}
	var changed [][2]string
	for _, f := range fields {
		if r.given(f[0]) {
			changed = append(changed, f)
		}
	}
	if len(changed) == 0 {
		c.Errf("%s: give at least one of --alt, --caption, --caption-long, --source, --license, --comment", r.cmd)
		return 2
	}
	alias, file, ok := r.picture(pos[0])
	if !ok {
		return 2
	}
	dir, code := r.open(alias)
	if code != 0 {
		return code
	}
	in, name, ok := r.folder(dir, file)
	if !ok {
		return 1
	}
	unlock, ok := r.lock(in)
	if !ok {
		return 2
	}
	defer unlock()
	meta := metaPath(in)
	ms, err := readMeta(meta)
	if err != nil {
		c.Errf("%s: cannot read %s: %v", r.cmd, meta, err)
		return 2
	}
	i := ordjson.Find(ms, name)
	if i < 0 {
		c.Errf("%s: %s/%s has no entry in %s; image add writes one with the file", r.cmd, alias, file, filepath.Base(meta))
		return 1
	}
	entry, err := ordjson.Members(ms[i].Val)
	if err != nil {
		c.Errf("%s: the entry %q is not an object: %v", r.cmd, file, err)
		return 2
	}
	for _, f := range changed {
		v := r.str(f[0])
		at := ordjson.Find(entry, f[1])
		switch {
		case v == "" && f[0] != "alt":
			if at >= 0 {
				entry = append(entry[:at], entry[at+1:]...)
			}
		case at >= 0:
			entry[at].Val = quote(v)
		default:
			entry = append(entry, ordjson.Member{Key: f[1], Val: quote(v)})
		}
	}
	ev, err := entryJSON(entry)
	if err != nil {
		c.Errf("%s: %v", r.cmd, err)
		return 2
	}
	ms[i].Val = ev
	if err := writeMeta(meta, ms); err != nil {
		c.Errf("%s: cannot change %s: %v", r.cmd, meta, err)
		return 2
	}
	c.Outf("%s/%s in %s", alias, file, meta)
	return 0
}

// RunRemove is image remove: delete the file and its entry, unless a #pic draws it.
func RunRemove(args []string, c cli.IO) int {
	r, pos, code := start("image remove", RemoveFlags, args, c)
	if r == nil {
		return code
	}
	if len(pos) != 1 {
		c.Errf("%s: give one <alias>/<file>; use %s <alias>/<file> [--doc <doc>[/<version>]]", r.cmd, r.cmd)
		return 2
	}
	alias, file, ok := r.picture(pos[0])
	if !ok {
		return 2
	}
	dir, code := r.open(alias)
	if code != 0 {
		return code
	}
	in, name, ok := r.folder(dir, file)
	if !ok {
		return 1
	}
	unlock, ok := r.lock(in)
	if !ok {
		return 2
	}
	defer unlock()
	path := findFile(dir, file)
	if path != "" && !imageExt[strings.ToLower(filepath.Ext(path))] {
		c.Errf("%s: %s is not an image file (png, jpg, jpeg, gif, svg or webp); nothing was changed", r.cmd, file)
		return 2
	}
	meta := metaPath(in)
	ms, err := readMeta(meta)
	if err != nil {
		c.Errf("%s: cannot read %s: %v", r.cmd, meta, err)
		return 2
	}
	i := ordjson.Find(ms, name)
	if path == "" && i < 0 {
		c.Errf("%s: there is no file %q in %s and no entry for it", r.cmd, file, dir)
		return 1
	}
	if path != "" {
		if uses := r.used(path); len(uses) > 0 {
			c.Errf("%s: %s/%s is drawn by #pic in:\n  %s\nnothing was changed; take the #pic out first", r.cmd, alias, file, strings.Join(uses, "\n  "))
			return 1
		}
	}
	if i >= 0 {
		if err := writeMeta(meta, append(ms[:i:i], ms[i+1:]...)); err != nil {
			c.Errf("%s: cannot change %s: %v", r.cmd, meta, err)
			return 2
		}
	}
	if path != "" {
		if err := os.Remove(path); err != nil {
			c.Errf("%s: %v", r.cmd, err)
			return 2
		}
	}
	c.Outf("removed %s/%s", alias, file)
	return 0
}
