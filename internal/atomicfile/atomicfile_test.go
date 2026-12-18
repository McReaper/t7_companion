package atomicfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// tempsIn are the temp files Write left in dir.
func tempsIn(t *testing.T, dir string) []string {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(dir, ".*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	return left
}

// Processes saving one cache at once each write a whole file: the one left is
// one of theirs, never a mix, and no temp file stays.
func TestWritersAtOnce(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.gob")
	errs := make(chan error)
	const writers = 8
	for i := range writers {
		go func() { errs <- Write(path, []byte(strings.Repeat(string(rune('a'+i)), 1<<16))) }()
	}
	for range writers {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) != 1<<16 || strings.Count(string(b), string(b[:1])) != len(b) {
		t.Errorf("%d bytes, not one writer's whole file: %v", len(b), err)
	}
	if left := tempsIn(t, dir); len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
}

// A path held for a moment (a reader on Windows) is written once free; one
// that stays taken is an error, with no temp file left.
func TestWriteTriesAgainWhileThePathIsTaken(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "s.json")
	taken := func() {
		if err := os.MkdirAll(filepath.Join(path, "x"), 0o755); err != nil { // a rename onto a folder fails on every OS
			t.Fatal(err)
		}
	}
	taken()
	go func() { time.Sleep(100 * time.Millisecond); _ = os.RemoveAll(path) }()
	if err := Write(path, []byte("new")); err != nil {
		t.Fatalf("written once the path was free: %v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "new" {
		t.Errorf("got %q", b)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	taken()
	if err := Write(path, []byte("new")); err == nil {
		t.Error("a path that stays taken, and no error")
	}
	if left := tempsIn(t, dir); len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
}
