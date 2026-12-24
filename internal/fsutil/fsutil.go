// Package fsutil holds the small file helpers the commands share: temporary names, atomic
// writes and copies that never follow a symlink.
package fsutil

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Suffix is a short random string for temporary names.
func Suffix() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// TmpName is ".smith-tmp-<random>" plus ext. It starts with a dot, so it is never taken for a
// doc, a version or an export.
func TmpName(ext string) string { return ".smith-tmp-" + Suffix() + ext }

// WriteAtomic writes data to a temporary file beside path and renames it into place, so a
// crash never leaves a half-written file. The temporary name keeps path's extension.
func WriteAtomic(path string, data []byte) error {
	tmp := filepath.Join(filepath.Dir(path), TmpName(filepath.Ext(path)))
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// WriteVia writes data to a temporary file named .smith-tmp-<random> in tmpDir (the workspace
// root, where tidy looks for a leftover) and renames it into place at path.
func WriteVia(tmpDir, path string, data []byte) error {
	tmp := filepath.Join(tmpDir, TmpName(""))
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// CopyFile copies one regular file.
func CopyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// CopyTree copies the folder from into to (which may exist). A symlink is skipped, never
// followed. skipTop names entries directly inside from that are left out.
func CopyTree(from, to string, skipTop map[string]bool) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(to, 0o755)
		}
		if skipTop[rel] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		dst := filepath.Join(to, rel)
		switch {
		case d.IsDir():
			return os.MkdirAll(dst, 0o755)
		case d.Type().IsRegular():
			return CopyFile(p, dst)
		}
		return nil
	})
}
