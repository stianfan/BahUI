// Package files copies files safely: each copy goes to a temp file first and
// is renamed into place, so a reader never sees a half-written file.
package files

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// CopyFile copies src over dst, replacing it atomically.
func CopyFile(src, dst string) error {
	tmp := dst + ".bahui.tmp"
	if err := copyTo(src, tmp); err != nil {
		return fmt.Errorf("copying %s: %w", src, removeAlso(tmp, err))
	}
	if err := os.Rename(tmp, dst); err != nil {
		return fmt.Errorf("replacing %s: %w", dst, removeAlso(tmp, err))
	}
	return nil
}

// CopyDir copies the regular files directly in srcDir into dstDir,
// replacing files of the same name. It returns how many it copied.
func CopyDir(srcDir, dstDir string) (int, error) {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return 0, fmt.Errorf("reading %s: %w", srcDir, err)
	}
	n := 0
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		if err := CopyFile(filepath.Join(srcDir, e.Name()), filepath.Join(dstDir, e.Name())); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// removeAlso deletes a leftover temp file, keeping err as the cause.
func removeAlso(path string, err error) error {
	if rmErr := os.Remove(path); rmErr != nil && !os.IsNotExist(rmErr) {
		return fmt.Errorf("%w (and removing %s: %w)", err, path, rmErr)
	}
	return err
}

func copyTo(src, dst string) error {
	in, err := os.Open(src) //nolint:gosec // paths are the user's own mod files
	if err != nil {
		return err
	}
	defer in.Close()           //nolint:errcheck // read-only file; close error carries no data loss
	out, err := os.Create(dst) //nolint:gosec // temp file beside the user's own target
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		if closeErr := out.Close(); closeErr != nil {
			return fmt.Errorf("%w (and closing: %w)", err, closeErr)
		}
		return err
	}
	return out.Close()
}
