package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyDirReplaces(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for name, data := range map[string]string{"a.tga": "full-a", "b.tga": "full-b"} {
		if err := os.WriteFile(filepath.Join(src, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(src, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "a.tga"), []byte("min-a"), 0o600); err != nil {
		t.Fatal(err)
	}

	n, err := CopyDir(src, dst)
	if err != nil || n != 2 {
		t.Fatalf("CopyDir = %d, %v; want 2, nil", n, err)
	}
	for name, want := range map[string]string{"a.tga": "full-a", "b.tga": "full-b"} {
		got, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, %v; want %q", name, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, "sub")); !os.IsNotExist(err) {
		t.Fatalf("sub dir copied: %v", err)
	}
}
