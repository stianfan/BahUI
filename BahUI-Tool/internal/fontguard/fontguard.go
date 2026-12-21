// Package fontguard keeps a target font file identical to a custom copy,
// restoring it whenever something (such as a game launcher) replaces it.
package fontguard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"time"

	"bahui/internal/files"
)

// Event reports the outcome of one check that found the target changed.
type Event struct {
	Restored bool  // the target was replaced with the source
	Err      error // the check or copy failed; it is retried on the next tick
}

// Run checks dst every interval, and whenever check receives, until ctx ends.
// It restores dst from src when their contents differ and reports each
// check that did work to onEvent (which may be nil).
func Run(ctx context.Context, src, dst string, interval time.Duration, check <-chan struct{}, onEvent func(Event)) {
	t := time.NewTicker(interval)
	defer t.Stop()

	var last os.FileInfo
	force := true // check once at start
	for {
		if force || changed(dst, last) {
			restored, err := Sync(src, dst)
			if err != nil {
				last = nil // retry next tick (the file may be locked)
			} else if st, statErr := os.Stat(dst); statErr == nil {
				last = st
			}
			if onEvent != nil && (restored || err != nil) {
				onEvent(Event{Restored: restored, Err: err})
			}
		}
		force = false
		select {
		case <-ctx.Done():
			return
		case <-check:
			force = true
		case <-t.C:
		}
	}
}

// changed reports whether dst's size or modification time differ from last,
// so the file is only hashed when something happened to it.
func changed(dst string, last os.FileInfo) bool {
	st, err := os.Stat(dst)
	if err != nil || last == nil {
		return true
	}
	return st.Size() != last.Size() || !st.ModTime().Equal(last.ModTime())
}

// Sync copies src over dst when their contents differ, and reports whether it did.
func Sync(src, dst string) (bool, error) {
	srcHash, err := hashFile(src)
	if err != nil {
		return false, fmt.Errorf("reading source: %w", err)
	}
	if dstHash, err := hashFile(dst); err == nil && bytes.Equal(srcHash, dstHash) {
		return false, nil
	}

	if err := files.CopyFile(src, dst); err != nil {
		return false, err
	}
	return true, nil
}

func hashFile(path string) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // paths are the user's own font files
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read-only file; close error carries no data loss
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, fmt.Errorf("hashing %s: %w", path, err)
	}
	return h.Sum(nil), nil
}
