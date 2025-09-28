package tests

import (
	"go-sync-oneway/internal/syncer"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCopyAtomic(t *testing.T) {
	// create temp sandbox
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "out", "dst.txt")

	// write source file with known content
	content := []byte("hello world")
	if err := os.WriteFile(src, content, 0o644); err != nil {
		t.Fatal(err)
	}

	// set deterministic modTime
	mod := time.Unix(1234, 0)
	if err := os.Chtimes(src, time.Now(), mod); err != nil {
		t.Fatal(err)
	}

	// copy file atomically
	if err := syncer.CopyAtomic(src, dst, 0o644, mod); err != nil {
		t.Fatalf("CopyAtomic failed: %v", err)
	}

	// verify content
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(content) {
		t.Fatalf("content mismatch: got %q, want %q", string(got), string(content))
	}

	// verify modTime
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if info.ModTime().Unix() != mod.Unix() {
		t.Fatalf("modtime not preserved: got %v, want %v", info.ModTime().Unix(), mod.Unix())
	}
}
