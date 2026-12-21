package fontguard

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSync(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src.ttf"), filepath.Join(dir, "dst.ttf")
	write(t, src, "custom")
	write(t, dst, "patched")

	restored, err := Sync(src, dst)
	if err != nil || !restored {
		t.Fatalf("first Sync = %v, %v; want true, nil", restored, err)
	}
	if got := read(t, dst); !bytes.Equal(got, []byte("custom")) {
		t.Fatalf("dst = %q, want custom", got)
	}
	restored, err = Sync(src, dst)
	if err != nil || restored {
		t.Fatalf("second Sync = %v, %v; want false, nil", restored, err)
	}
}

func TestSyncMissingSource(t *testing.T) {
	dir := t.TempDir()
	if _, err := Sync(filepath.Join(dir, "nope"), filepath.Join(dir, "dst")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want not-exist", err)
	}
}

func TestRunRestoresAfterPatch(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src.ttf"), filepath.Join(dir, "dst.ttf")
	write(t, src, "custom")
	write(t, dst, "original")

	events := make(chan Event, 10)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		Run(ctx, src, dst, 20*time.Millisecond, nil, func(e Event) { events <- e })
	}()
	defer func() { cancel(); <-done }()

	waitRestored := func() {
		t.Helper()
		select {
		case e := <-events:
			if e.Err != nil || !e.Restored {
				t.Fatalf("event = %+v, want restored", e)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("no restore event")
		}
	}
	waitRestored() // at start
	write(t, dst, "patched by launcher")
	waitRestored()
	if got := read(t, dst); !bytes.Equal(got, []byte("custom")) {
		t.Fatalf("dst = %q, want custom", got)
	}
}
