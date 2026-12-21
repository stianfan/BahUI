package fontguard

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

// ErrNotTrueType is returned for files that are not TrueType (.ttf) fonts,
// including OpenType fonts with CFF outlines (.otf) and font collections.
var ErrNotTrueType = errors.New("not a TrueType (.ttf) font")

// CheckTrueType reports whether the file at path starts like a TrueType font.
func CheckTrueType(path string) error {
	f, err := os.Open(path) //nolint:gosec // a font file the user picked
	if err != nil {
		return fmt.Errorf("opening font: %w", err)
	}
	defer f.Close() //nolint:errcheck // read-only file; close error carries no data loss
	head := make([]byte, 4)
	if _, err := io.ReadFull(f, head); err != nil {
		return fmt.Errorf("%w: file too short", ErrNotTrueType)
	}
	// 0x00010000 is TrueType outlines; "true" is the old Apple TrueType tag.
	if bytes.Equal(head, []byte{0, 1, 0, 0}) || bytes.Equal(head, []byte("true")) {
		return nil
	}
	return ErrNotTrueType
}
