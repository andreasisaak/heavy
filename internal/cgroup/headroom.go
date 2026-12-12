package cgroup

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// memory.current counts the file cache, which the kernel gives back before a limit holds anything up.
func Headroom(procRoot, cgroupRoot string) (headroom int64, limited bool, err error) {
	path := filepath.Join(procRoot, "self", "cgroup")
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, false, fmt.Errorf("heavy: reading %s: %w", path, err)
	}
	group, found := "", false
	for _, line := range strings.Split(string(content), "\n") {
		if rest, isUnified := strings.CutPrefix(line, "0::"); isUnified {
			group, found = filepath.Clean("/"+rest), true
		}
	}
	if !found {
		return 0, false, nil
	}
	for ; group != "/"; group = filepath.Dir(group) {
		folder := filepath.Join(cgroupRoot, group)
		limit, set, err := lowestLimit(folder)
		if err != nil {
			return 0, false, err
		}
		if !set {
			continue
		}
		current, err := readUsage(filepath.Join(folder, "memory.current"))
		if err != nil {
			return 0, false, err
		}
		cache, err := fileCache(filepath.Join(folder, "memory.stat"))
		if err != nil {
			return 0, false, err
		}
		if left := max(0, limit-max(0, current-cache)); !limited || left < headroom {
			headroom, limited = left, true
		}
	}
	return headroom, limited, nil
}

func lowestLimit(folder string) (limit int64, set bool, err error) {
	for _, name := range []string{"memory.high", "memory.max"} {
		value, limited, err := readLimit(filepath.Join(folder, name))
		if err != nil {
			return 0, false, err
		}
		if limited && (!set || value < limit) {
			limit, set = value, true
		}
	}
	return limit, set, nil
}

func fileCache(path string) (int64, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("heavy: reading %s: %w", path, err)
	}
	var cache int64
	for _, line := range strings.Split(string(content), "\n") {
		words := strings.Fields(line)
		if len(words) != 2 || (words[0] != "inactive_file" && words[0] != "active_file") {
			continue
		}
		value, err := strconv.ParseInt(words[1], 10, 64)
		if err != nil || value < 0 {
			return 0, fmt.Errorf("heavy: %s: expected %s <bytes>, got %q", path, words[0], line)
		}
		cache += value
	}
	return cache, nil
}

const noLimit = "max"

// A group without the memory controller has no memory.high or memory.max file.
func readLimit(path string) (bytes int64, limited bool, err error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("heavy: reading %s: %w", path, err)
	}
	if strings.TrimSpace(string(content)) == noLimit {
		return 0, false, nil
	}
	bytes, err = parseBytes(path, content, "bytes or "+noLimit)
	return bytes, err == nil, err
}

func readUsage(path string) (int64, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("heavy: reading %s: %w", path, err)
	}
	return parseBytes(path, content, "bytes")
}

func parseBytes(path string, content []byte, expected string) (int64, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(string(content)), 10, 64)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("heavy: %s: expected %s, got %q", path, expected, content)
	}
	return value, nil
}
