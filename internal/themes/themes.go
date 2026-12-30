// Package themes holds the built-in themes inside the binary. Typst and Pandoc read the
// themes folder from disk, so Extract writes the embedded files to a cache folder.
package themes

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

//go:embed all:smit-default all:smit-booklet all:smit-brochure all:smit-card all:smit-program all:smit-slides
var files embed.FS

// Extract writes the embedded themes to <cacheRoot>/smitten/themes-<hash>/themes and returns
// that folder. The hash covers every embedded path and byte, so a new build never reuses stale
// files. The files go to a temp folder first and are renamed into place, so two runs at once
// never see a half-written folder.
func Extract(cacheRoot string) (string, error) {
	sum := sha256.New()
	err := fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := files.ReadFile(p)
		if err != nil {
			return err
		}
		fmt.Fprintf(sum, "%s\x00%d\x00", p, len(b))
		sum.Write(b)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("themes: hash: %w", err)
	}
	base := filepath.Join(cacheRoot, "smitten", "themes-"+hex.EncodeToString(sum.Sum(nil))[:12])
	final := filepath.Join(base, "themes")
	if whole(final) {
		return final, nil
	}
	_ = os.RemoveAll(base) // a cleaner took some of its files, or it is not there
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		return "", fmt.Errorf("themes: %w", err)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(base), "themes-tmp-")
	if err != nil {
		return "", fmt.Errorf("themes: %w", err)
	}
	defer os.RemoveAll(tmp)
	err = fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(tmp, "themes", filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		b, err := files.ReadFile(path.Clean(p))
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
	if err != nil {
		return "", fmt.Errorf("themes: write: %w", err)
	}
	if err := os.Rename(tmp, base); err != nil {
		// Another run won the race; its folder is complete.
		if whole(final) {
			return final, nil
		}
		return "", fmt.Errorf("themes: %w", err)
	}
	return final, nil
}

// whole reports whether dir holds every embedded file at its full size: a temp folder is cleaned file by file.
func whole(dir string) bool {
	return fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		want, err := d.Info()
		if err != nil {
			return err
		}
		got, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p)))
		if err == nil && got.Size() != want.Size() {
			err = fs.ErrNotExist
		}
		return err
	}) == nil
}
