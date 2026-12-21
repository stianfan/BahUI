package fontguard

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckTrueType(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]struct {
		head string
		ok   bool
	}{
		"ttf":     {"\x00\x01\x00\x00rest", true},
		"apple":   {"truerest", true},
		"otf":     {"OTTOrest", false},
		"ttc":     {"ttcfrest", false},
		"short":   {"\x00\x01", false},
		"garbage": {"PK\x03\x04", false},
	}
	for name, c := range cases {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(c.head), 0o600); err != nil {
			t.Fatal(err)
		}
		err := CheckTrueType(p)
		if c.ok && err != nil {
			t.Errorf("%s: got %v, want nil", name, err)
		}
		if !c.ok && !errors.Is(err, ErrNotTrueType) {
			t.Errorf("%s: got %v, want ErrNotTrueType", name, err)
		}
	}
}
