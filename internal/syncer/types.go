package syncer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Options defines configuration for the synchronization run.
type Options struct {
	SourceDir     string // path to the source directory
	TargetDir     string // path to the target directory
	DeleteMissing bool   // delete files in target if missing in source
	Workers       int    // number of concurrent workers
	Strategy      string // "size-mtime" (default) | "checksum"
	Quiet         bool   // suppress detailed logs
	Logger        Logger // optional logger
}

// Logger defines the minimal logging interface used by Syncer.
type Logger interface {
	Printf(format string, v ...any)
}

// fileMeta stores metadata about a file used for comparison.
type fileMeta struct {
	RelPath string
	Size    int64
	ModTime time.Time
	Mode    os.FileMode
}

type actionType int

const (
	actCopyNew actionType = iota
	actOverwrite
	actDelete
)

// action represents a single sync operation.
type action struct {
	Type actionType
	Rel  string
}

// Summary holds counters from a synchronization run.
type Summary struct {
	Copied, Overwritten, Deleted, ErrCount int
}

// hashFile computes SHA-256 for a file (used only when Strategy == "checksum").
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open for hashing %q: %w", path, err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("failed to hash file %q: %w", path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// collectFiles walks the given root and returns a map of relative path → fileMeta.
// Directories are ignored, only regular files are included.
// Any errors are accumulated and returned for the caller to log.
func collectFiles(root string) (map[string]fileMeta, []error) {
	out := make(map[string]fileMeta, 1024)
	var errs []error

	absRoot, err := filepath.Abs(root)
	if err != nil {
		// Return early, but still return an empty map for safety.
		errs = append(errs, fmt.Errorf("failed to resolve absolute path for root %q: %w", root, err))
		return out, errs
	}

	filepath.WalkDir(absRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			errs = append(errs, fmt.Errorf("walk error at %q: %w", path, walkErr))
			return nil // continue walking
		}
		if d.IsDir() {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to stat %q: %w", path, err))
			return nil
		}

		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to compute relative path for %q (root=%q): %w", path, absRoot, err))
			return nil
		}

		out[filepath.ToSlash(rel)] = fileMeta{
			RelPath: filepath.ToSlash(rel),
			Size:    info.Size(),
			ModTime: info.ModTime().UTC().Truncate(time.Second),
			Mode:    info.Mode(),
		}
		return nil
	})
	return out, errs
}
