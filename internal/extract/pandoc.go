package extract

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// pandoc reads a DOCX, PPTX or HTML source: one Pandoc run to JSON (links, the image list and
// the saved media), then one to GFM from that JSON with each Image target set to the saved
// file's name, so a chunk shows where each picture sits.
func (b *builder) pandoc(ext string) error {
	if b.tl.Pandoc == "" {
		return fmt.Errorf("pandoc is needed to read %s and was not found", ext)
	}
	if err := b.ck.tick(); err != nil {
		return err
	}
	srcAbs, err := filepath.Abs(b.src)
	if err != nil {
		return err
	}
	work := filepath.Join(b.dst, ".work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(work)
	out, err := b.runPandoc(work, nil, "--from", fmtName(ext), "--to", "json", "--extract-media=media", srcAbs)
	if err != nil {
		return err
	}
	var doc any
	if err := json.Unmarshal(out, &doc); err != nil {
		return fmt.Errorf("pandoc gave JSON smitten cannot read: %v", err)
	}
	var walkErr error
	n := 0
	walk(doc, func(m map[string]any) {
		if walkErr != nil {
			return
		}
		c, _ := m["c"].([]any)
		if len(c) < 3 {
			return
		}
		tgt, _ := c[2].([]any)
		if len(tgt) < 1 {
			return
		}
		u, _ := tgt[0].(string)
		switch m["t"] {
		case "Link":
			if u != "" && !strings.HasPrefix(u, "#") {
				b.addLink(0, u, "link")
			}
		case "Image":
			if alt := strings.TrimSpace(inlineText(c[1])); alt != "" {
				b.m.Hidden = append(b.m.Hidden, Hidden{Kind: "alt-text", Text: alt})
			}
			n++
			data := b.imageFile(ext, srcAbs, work, u)
			if data == nil {
				b.m.Flags = append(b.m.Flags, Flag{Issue: "image not saved: " + u})
				return
			}
			pngData, lim := decodeImage(data, b.o.Limits.MaxPixels)
			if lim != nil {
				walkErr = lim
				return
			}
			if pngData == nil {
				b.m.Flags = append(b.m.Flags, Flag{Issue: "image not saved: " + u})
				return
			}
			name := fmt.Sprintf("image-%d.png", n)
			rel, err := b.saveImage(name, pngData, 0)
			if err != nil {
				walkErr = err
				return
			}
			tgt[0] = rel
		}
	})
	if walkErr != nil {
		return walkErr
	}
	if err := b.ck.tick(); err != nil {
		return err
	}
	edited, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	md, err := b.runPandoc(work, edited, "--from", "json", "--to", "gfm", "--wrap=none")
	if err != nil {
		return err
	}
	if root, _ := doc.(map[string]any); root != nil {
		blocks, _ := root["blocks"].([]any)
		liftAnchors([]part{{blocks: blocks}})
	}
	if edited, err = json.Marshal(doc); err != nil {
		return err
	}
	typ, err := b.runPandoc(work, edited, "--from", "json", "--to", "typst", "--wrap=none")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(b.dst, "draft.typ"), []byte(localPics(string(typ))), 0o644); err != nil {
		return err
	}
	if err := b.writeSections(work, doc); err != nil {
		return err
	}
	text := strings.ReplaceAll(string(md), "\r\n", "\n")
	b.personalText(0, text)
	for _, u := range urlRe.FindAllString(text, -1) {
		b.addLink(0, strings.TrimRight(u, ".,;:!?"), "text")
	}
	b.m.Flags = append(b.m.Flags, Flag{Issue: "hidden text not checked in " + fmtName(ext)})
	for i, c := range splitWords(text, b.o.ChunkWords) {
		name := fmt.Sprintf("chunk-%02d.md", i+1)
		b.m.Chunks = append(b.m.Chunks, Chunk{File: name})
		b.m.texts = append(b.m.texts, chunkText{name, c})
	}
	return nil
}

// walk calls f on every JSON object that has a "t" key, in document order.
func walk(v any, f func(map[string]any)) {
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			walk(e, f)
		}
	case map[string]any:
		if _, ok := x["t"]; ok {
			f(x)
		}
		if _, ok := x["blocks"]; ok {
			walk(x["blocks"], f)
		}
		if c, ok := x["c"]; ok {
			walk(c, f)
		}
	}
}

// inlineText is the plain words of a list of inlines.
func inlineText(v any) string {
	var sb strings.Builder
	var rec func(any)
	rec = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, e := range x {
				rec(e)
			}
		case map[string]any:
			switch x["t"] {
			case "Str":
				s, _ := x["c"].(string)
				sb.WriteString(s)
			case "Space", "SoftBreak", "LineBreak":
				sb.WriteByte(' ')
			default:
				if c, ok := x["c"]; ok {
					rec(c)
				}
			}
		}
	}
	rec(v)
	return sb.String()
}

// imageFile returns the bytes of the image an Image node points to, or nil when there is none
// to read. For DOCX and PPTX it is the media Pandoc saved in the work folder; for HTML it is a
// file the page names as a local path, inside the page's own folder, never a web address.
func (b *builder) imageFile(ext, srcAbs, work, target string) []byte {
	if target == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "//") || strings.HasPrefix(target, "data:") {
		return nil
	}
	if p, err := url.PathUnescape(target); err == nil {
		target = p
	}
	base := work
	if ext == ".html" || ext == ".htm" {
		base = filepath.Dir(srcAbs)
	}
	p := filepath.Join(base, filepath.FromSlash(target))
	if filepath.IsAbs(target) {
		return nil
	}
	if rel, err := filepath.Rel(base, p); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil
	}
	st, err := os.Lstat(p)
	if err != nil || !st.Mode().IsRegular() {
		return nil
	}
	if b.o.Limits.MaxBytes > 0 && st.Size() > b.o.Limits.MaxBytes {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	return data
}

// splitWords cuts text at the first paragraph break after n words, so every chunk but the
// last holds at least n words. n of 0 or less gives one chunk.
func splitWords(text string, n int) []string {
	if n <= 0 {
		return []string{text}
	}
	paras := strings.SplitAfter(text, "\n\n")
	var out []string
	var cur strings.Builder
	words := 0
	for _, p := range paras {
		cur.WriteString(p)
		words += len(strings.Fields(p))
		if words >= n {
			out = append(out, cur.String())
			cur.Reset()
			words = 0
		}
	}
	if cur.Len() > 0 || len(out) == 0 {
		out = append(out, cur.String())
	}
	return out
}
