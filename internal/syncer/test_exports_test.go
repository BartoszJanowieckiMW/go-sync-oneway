//go:build test
// +build test

package syncer

import "time"

type FileMetaAlias = fileMeta
type ActionAlias = action

func TestCollectFiles(root string) (map[string]fileMeta, []error) { return collectFiles(root) }
func TestPlanDiff(s *Syncer, src, dst map[string]fileMeta) ([]action, []error) {
	return s.planDiff(src, dst)
}
func CopyAtomic(srcPath, dstPath string, mode os.FileMode, modTime time.Time) error {
	return copyAtomic(srcPath, dstPath, mode, modTime)
}
