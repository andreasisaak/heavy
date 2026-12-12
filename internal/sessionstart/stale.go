package sessionstart

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/andreasisaak/heavy/internal/current"
	"github.com/andreasisaak/heavy/internal/detect"
	"github.com/andreasisaak/heavy/internal/shell"
)

const (
	pathStart    = `case "$PATH" in `
	pathMiddle   = `:*) ;; *) export PATH=`
	pathEnd      = `:"$PATH" ;; esac`
	retiredStart = `# heavy, stale: `
)

// `claude --resume` applies the env files of all earlier session starts again, and the number in the name of a
// file changes with the hooks of the installed plugins, so a file next to CLAUDE_ENV_FILE may hold the lines of
// another plugin. Other hooks of this session start append to these files while the hook runs, so a line is
// overwritten in place and a file is never rewritten.
func retireEarlierShims(deps Dependencies, stderr io.Writer) bool {
	if deps.EnvFile == "" {
		return true
	}
	directory := filepath.Dir(deps.EnvFile)
	entries, err := os.ReadDir(directory)
	if err != nil {
		fmt.Fprintf(stderr, "heavy: reading the env files of the session in %s: %v\n", directory, err)
		return false
	}
	cleaned := true
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".sh") {
			continue
		}
		file := filepath.Join(directory, entry.Name())
		folders, err := retireIn(file, current.Shims(deps.StateDirectory))
		if err != nil {
			fmt.Fprintf(stderr, "heavy: taking the shims of an earlier heavy off PATH in %s: %v\n", file, err)
			cleaned = false
		}
		for _, folder := range folders {
			fmt.Fprintf(stderr, "heavy: took the shims of an earlier heavy off PATH: %s in %s\n", folder, file)
		}
	}
	return cleaned
}

func retireIn(file, kept string) ([]string, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var folders []string
	var offsets []int64
	offset := 0
	for _, line := range strings.SplitAfter(string(content), "\n") {
		folder, found := folderOfPathLine(strings.TrimSuffix(line, "\n"))
		if found && folder != kept && detect.ShimFolder(folder) {
			folders, offsets = append(folders, folder), append(offsets, int64(offset))
		}
		offset += len(line)
	}
	if len(offsets) == 0 {
		return nil, nil
	}
	handle, err := os.OpenFile(file, os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}
	for _, at := range offsets {
		if _, err := handle.WriteAt([]byte(retiredStart), at); err != nil {
			handle.Close()
			return nil, err
		}
	}
	if err := handle.Close(); err != nil {
		return nil, err
	}
	return folders, nil
}

func folderOfPathLine(line string) (string, bool) {
	rest, found := strings.CutPrefix(line, pathStart)
	if !found {
		return "", false
	}
	quoted, second, found := strings.Cut(rest, pathMiddle)
	if !found || second != quoted+pathEnd {
		return "", false
	}
	folder := quoted
	if strings.HasPrefix(quoted, "'") && strings.HasSuffix(quoted, "'") && len(quoted) >= 2 {
		folder = strings.ReplaceAll(quoted[1:len(quoted)-1], `'"'"'`, "'")
	}
	return folder, shell.Quote(folder) == quoted
}
