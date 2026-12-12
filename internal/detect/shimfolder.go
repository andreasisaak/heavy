package detect

import (
	"os"
	"path/filepath"
)

func ShimFolder(directory string) bool {
	if _, err := os.Stat(filepath.Join(directory, zeroShimScript)); err == nil {
		return true
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink == 0 {
			continue
		}
		if target, err := os.Readlink(filepath.Join(directory, entry.Name())); err == nil && filepath.Base(target) == "heavy" {
			return true
		}
	}
	return false
}
