package monitor

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/andreasisaak/heavy/internal/procfs"
)

// ticksPerSecond is USER_HZ, the unit of the times in /proc/<pid>/stat: 100 on every Linux architecture.
const ticksPerSecond = 100

// Fields 4 and 22 of proc(5) are the parent and the start in ticks since boot. The kernel names the native Claude
// Code after its version file, so only argv[0] tells it; a kernel thread has no arguments and keeps the kernel's
// name.
func ReadProcProcess(root string, pid int) (Process, error) {
	stat, err := procfs.ReadStat(root, pid)
	if errors.Is(err, fs.ErrNotExist) {
		return Process{}, fmt.Errorf("heavy: found no process with pid %d", pid)
	}
	if err != nil {
		return Process{}, fmt.Errorf("heavy: reading process %d: %w", pid, err)
	}
	parent, err := stat.Parent()
	if err != nil {
		return Process{}, err
	}
	ticks, err := stat.StartTicksSinceBoot()
	if err != nil {
		return Process{}, err
	}
	boot, err := bootTime(filepath.Join(root, "stat"))
	if err != nil {
		return Process{}, err
	}
	program := stat.Name
	if arguments, err := os.ReadFile(filepath.Join(root, strconv.Itoa(pid), "cmdline")); err == nil {
		if first, _, _ := strings.Cut(string(arguments), "\x00"); first != "" {
			program = first
		}
	}
	started := time.Unix(boot+ticks/ticksPerSecond, ticks%ticksPerSecond*int64(time.Second/ticksPerSecond))
	return Process{Parent: parent, Program: program, Started: started}, nil
}

func bootTime(path string) (int64, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("heavy: reading %s: %w", path, err)
	}
	for _, line := range strings.Split(string(content), "\n") {
		words := strings.Fields(line)
		if len(words) == 2 && words[0] == "btime" {
			seconds, err := strconv.ParseInt(words[1], 10, 64)
			if err != nil {
				return 0, fmt.Errorf("heavy: %s: expected a line btime <seconds>, got %q", path, line)
			}
			return seconds, nil
		}
	}
	return 0, fmt.Errorf("heavy: %s: expected a line btime <seconds>, found none", path)
}
