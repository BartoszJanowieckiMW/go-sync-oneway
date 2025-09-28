package fsutil

import (
	"os"
)

// IsDir checks whether the given path points to an existing directory.
// It returns false if the path does not exist or is not a directory.
func IsDir(path string) bool {
	st, err := os.Stat(path)
	if err != nil {
		return false
	}
	return st.IsDir()
}
