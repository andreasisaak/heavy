package procfs

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	firstFieldAfterName = 3
	parentField         = 4
	processGroupField   = 5
	startTicksField     = 22
)

type Stat struct {
	Name            string
	path            string
	raw             string
	fieldsAfterName []string
}

// The name may hold spaces and parentheses, so it ends at the last closing parenthesis.
func ReadStat(root string, pid int) (Stat, error) {
	path := filepath.Join(root, strconv.Itoa(pid), "stat")
	content, err := os.ReadFile(path)
	if err != nil {
		return Stat{}, err
	}
	stat := Stat{path: path, raw: string(content)}
	open, end := strings.IndexByte(stat.raw, '('), strings.LastIndexByte(stat.raw, ')')
	if open >= 0 && end > open {
		stat.Name, stat.fieldsAfterName = stat.raw[open+1:end], strings.Fields(stat.raw[end+1:])
	}
	return stat, nil
}

func (stat Stat) Parent() (int, error) {
	parent, err := stat.integer(parentField, "the parent", strconv.IntSize)
	return int(parent), err
}

func (stat Stat) ProcessGroup() (int, error) {
	group, err := stat.integer(processGroupField, "the process group", strconv.IntSize)
	return int(group), err
}

func (stat Stat) StartTicksSinceBoot() (int64, error) {
	return stat.integer(startTicksField, "the start in ticks since boot", 64)
}

func (stat Stat) integer(field int, meaning string, bits int) (int64, error) {
	if index := field - firstFieldAfterName; index < len(stat.fieldsAfterName) {
		if value, err := strconv.ParseInt(stat.fieldsAfterName[index], 10, bits); err == nil {
			return value, nil
		}
	}
	return 0, fmt.Errorf("heavy: %s: expected %s as field %d of proc(5), got %q", stat.path, meaning, field, stat.raw)
}
