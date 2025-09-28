package tests

import (
	"go-sync-oneway/internal/syncer"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, p, content string, m time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, time.Now(), m); err != nil {
		t.Fatal(err)
	}
}

func TestPlanDiff_SizeMtime_RunSummary(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}

	m1 := time.Unix(1000, 0)
	m2 := time.Unix(2000, 0)

	// a.txt identical in both → should not be touched
	writeFile(t, filepath.Join(src, "a.txt"), "A", m1)
	writeFile(t, filepath.Join(dst, "a.txt"), "A", m1)

	// b.txt only in src → should be copied (Copied++)
	writeFile(t, filepath.Join(src, "b.txt"), "B", m2)

	// c.txt differs in size → should be overwritten (Overwritten++)
	writeFile(t, filepath.Join(src, "c.txt"), "C1", m1)
	writeFile(t, filepath.Join(dst, "c.txt"), "C2", m2)

	s, err := syncer.New(syncer.Options{
		SourceDir: src,
		TargetDir: dst,
		Strategy:  "size-mtime",
		Workers:   2,
		Quiet:     true,
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	sum := s.Run()

	if sum.ErrCount != 0 {
		t.Fatalf("unexpected errors: got %d", sum.ErrCount)
	}
	if sum.Copied != 1 {
		t.Fatalf("expected Copied=1 (b.txt), got %d", sum.Copied)
	}
	if sum.Overwritten != 1 {
		t.Fatalf("expected Overwritten=1 (c.txt), got %d", sum.Overwritten)
	}
	if sum.Deleted != 0 {
		t.Fatalf("expected Deleted=0, got %d", sum.Deleted)
	}

	// verify that b.txt was copied
	if _, err := os.Stat(filepath.Join(dst, "b.txt")); err != nil {
		t.Fatalf("b.txt not copied: %v", err)
	}

	// verify that c.txt was overwritten
	data, err := os.ReadFile(filepath.Join(dst, "c.txt"))
	if err != nil {
		t.Fatalf("failed to read c.txt: %v", err)
	}
	if string(data) != "C1" {
		t.Fatalf("c.txt content mismatch: got %q, want %q", string(data), "C1")
	}
}

func TestRun_WithDeleteMissing(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}

	m := time.Unix(3000, 0)
	// orphan.txt only in dst → should be deleted when --delete-missing is enabled
	writeFile(t, filepath.Join(dst, "orphan.txt"), "X", m)
	// keep.txt only in src → should be copied
	writeFile(t, filepath.Join(src, "keep.txt"), "K", m)

	s, err := syncer.New(syncer.Options{
		SourceDir:     src,
		TargetDir:     dst,
		DeleteMissing: true,
		Strategy:      "size-mtime",
		Quiet:         true,
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	sum := s.Run()

	if sum.ErrCount != 0 {
		t.Fatalf("unexpected errors: got %d", sum.ErrCount)
	}
	if sum.Copied != 1 {
		t.Fatalf("expected Copied=1 (keep.txt), got %d", sum.Copied)
	}
	if sum.Deleted != 1 {
		t.Fatalf("expected Deleted=1 (orphan.txt), got %d", sum.Deleted)
	}

	// verify orphan.txt was deleted
	if _, err := os.Stat(filepath.Join(dst, "orphan.txt")); !os.IsNotExist(err) {
		t.Fatalf("orphan.txt was not deleted")
	}

	// verify keep.txt was copied
	if _, err := os.Stat(filepath.Join(dst, "keep.txt")); err != nil {
		t.Fatalf("keep.txt not copied: %v", err)
	}
}
