package procs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/andreasisaak/heavy/internal/procfs"
)

// A process of another user under hidepid cannot be read.
func unreadable(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ESRCH) || errors.Is(err, fs.ErrPermission)
}

func GroupRSS(root string, group int) (int64, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0, fmt.Errorf("heavy: reading %s: %w", root, err)
	}
	var total int64
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || !entry.IsDir() {
			continue
		}
		stat, err := procfs.ReadStat(root, pid)
		if unreadable(err) {
			continue
		}
		if err != nil {
			return 0, fmt.Errorf("heavy: reading the stat of process %d: %w", pid, err)
		}
		processGroup, err := stat.ProcessGroup()
		if err != nil {
			return 0, err
		}
		if processGroup != group {
			continue
		}
		bytes, err := residentBytes(filepath.Join(root, entry.Name(), "status"))
		if unreadable(err) {
			continue
		}
		if err != nil {
			return 0, err
		}
		total += bytes
	}
	return total, nil
}

func residentBytes(path string) (int64, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(content), "\n") {
		words := strings.Fields(line)
		if len(words) == 3 && words[0] == "VmRSS:" && words[2] == "kB" {
			kilobytes, err := strconv.ParseInt(words[1], 10, 64)
			if err != nil {
				return 0, fmt.Errorf("heavy: %s: expected VmRSS: <n> kB, got %q", path, line)
			}
			return kilobytes * 1024, nil
		}
	}
	return 0, nil
}
