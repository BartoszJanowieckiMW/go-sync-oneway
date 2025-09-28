package syncer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// CopyAtomic copies the source file into the target path using a temporary file
// in the same directory and then atomically renames it. This ensures that
// partially written files are never visible in the target directory.
func CopyAtomic(srcPath, dstPath string, mode os.FileMode, modTime time.Time) error {
	// Ensure the target directory exists
	dir := filepath.Dir(dstPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create destination directory %q: %w", dir, err)
	}

	// Create a temporary file in the same directory as the destination
	tmp, err := os.CreateTemp(dir, ".sync-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file in %q: %w", dir, err)
	}
	tmpPath := tmp.Name()

	// Pre-allocate buffer for efficient copy (1 MiB).
	// Portable fallocate is not available, so we rely on buffered copy.
	buf := make([]byte, 1<<20) // 1 MiB

	// Open the source file
	sf, err := os.Open(srcPath)
	if err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to open source file %q: %w", srcPath, err)
	}

	// Copy data from source → temporary target
	if _, err := io.CopyBuffer(tmp, sf, buf); err != nil {
		sf.Close()
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to copy data from %q to temp %q: %w", srcPath, tmpPath, err)
	}
	if err := sf.Close(); err != nil {
		// not critical for atomicity, but return for visibility
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to close source file %q: %w", srcPath, err)
	}

	// Set file mode (permissions)
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to chmod temp file %q (mode=%#o): %w", tmpPath, mode, err)
	}

	// Flush contents to disk
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to fsync temp file %q: %w", tmpPath, err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to close temp file %q: %w", tmpPath, err)
	}

	// Atomically replace the destination file with the temporary one
	if err := os.Rename(tmpPath, dstPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to atomically rename temp %q → %q: %w", tmpPath, dstPath, err)
	}

	// Preserve modification time from the source file.
	// This helps future comparisons using size+mtime.
	if err := os.Chtimes(dstPath, time.Now(), modTime); err != nil {
		// Not critical for correctness, but return the error for logging.
		return fmt.Errorf("failed to set modtime on %q: %w", dstPath, err)
	}
	return nil
}
