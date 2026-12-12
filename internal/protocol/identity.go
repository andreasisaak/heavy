package protocol

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Identity struct {
	Version string
	Stamp   string
}

type manifest struct {
	Version string `json:"version"`
}

func LocalIdentity(executable string) (Identity, error) {
	root := filepath.Dir(filepath.Dir(executable))
	var identity Identity
	manifestPath := filepath.Join(root, ".claude-plugin", "plugin.json")
	data, err := os.ReadFile(manifestPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return Identity{}, fmt.Errorf("heavy: %w", err)
	default:
		var content manifest
		if err := json.Unmarshal(data, &content); err != nil {
			return Identity{}, fmt.Errorf("heavy: %s: expected a version string: %w", manifestPath, err)
		}
		identity.Version = content.Version
	}
	stamp, err := os.ReadFile(filepath.Join(root, "bin", ".stamp"))
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return Identity{}, fmt.Errorf("heavy: %w", err)
	default:
		identity.Stamp = strings.TrimSpace(string(stamp))
	}
	return identity, nil
}

func (i Identity) NewerVersion(other Identity) bool {
	order, comparable := compareVersions(i.Version, other.Version)
	return comparable && order > 0
}

func (i Identity) RebuildOf(other Identity) bool {
	order, comparable := compareVersions(i.Version, other.Version)
	sameVersion := comparable && order == 0
	return sameVersion && i.Stamp != "" && i.Stamp != other.Stamp
}

func (i Identity) Since(version string) bool {
	if builtOutsideAPlugin(i.Version) {
		return true
	}
	mine, dotted := versionNumbers(i.Version)
	theirs, _ := versionNumbers(version)
	return dotted && slices.Compare(mine, theirs) >= 0
}

func builtOutsideAPlugin(version string) bool {
	return version == ""
}

func compareVersions(left, right string) (order int, comparable bool) {
	leftNumbers, leftDotted := versionNumbers(left)
	rightNumbers, rightDotted := versionNumbers(right)
	return slices.Compare(leftNumbers, rightNumbers), leftDotted && rightDotted
}

func versionNumbers(version string) (numbers []int, dotted bool) {
	if builtOutsideAPlugin(version) {
		return nil, true
	}
	for _, part := range strings.Split(version, ".") {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return nil, false
		}
		numbers = append(numbers, number)
	}
	return numbers, true
}
