package syncer

import (
	"os"
	"path/filepath"
)

// planDiff calculates the actions required to synchronize src → dst.
// If Strategy == "checksum", it compares SHA256 when the file exists on both sides.
func (s *Syncer) planDiff(src, dst map[string]fileMeta) ([]action, []error) {
	var actions []action
	var errs []error

	// 1) New files or files that need to be overwritten
	for rel, sm := range src {
		dm, ok := dst[rel]
		if !ok {
			// File exists only in src → copy to dst
			actions = append(actions, action{Type: actCopyNew, Rel: rel})
			continue
		}

		// File exists in both src and dst → check for differences
		different := false
		switch s.opts.Strategy {
		case "checksum":
			srcHash, err1 := hashFile(filepath.Join(s.opts.SourceDir, rel))
			dstHash, err2 := hashFile(filepath.Join(s.opts.TargetDir, rel))
			if err1 != nil {
				errs = append(errs, err1)
			}
			if err2 != nil {
				errs = append(errs, err2)
			}
			different = (srcHash != dstHash) && err1 == nil && err2 == nil
		default: // size-mtime
			if sm.Size != dm.Size || !sm.ModTime.Equal(dm.ModTime) {
				different = true
			}
		}
		if different {
			actions = append(actions, action{Type: actOverwrite, Rel: rel})
		}
	}

	// 2) Files to delete (optional)
	if s.opts.DeleteMissing {
		for rel := range dst {
			if _, ok := src[rel]; !ok {
				actions = append(actions, action{Type: actDelete, Rel: rel})
			}
		}
	}

	return actions, errs
}

// ensureDir makes sure the target directory for the given file exists.
func ensureDir(base, rel string) error {
	dir := filepath.Dir(filepath.Join(base, rel))
	return os.MkdirAll(dir, 0o755)
}
