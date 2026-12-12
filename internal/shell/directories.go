package shell

import (
	"os"
	"path/filepath"
	"strings"
)

func (s Script) Directories(cwd string) []string {
	directories := make([]string, 0, len(s.Commands))
	directory := cwd
	for _, command := range s.Commands {
		directories = append(directories, directory)
		if len(command.Argv) > 1 && filepath.Base(command.Argv[0]) == "cd" {
			directory = DirectoryOrCurrent(command.Argv[1], directory)
		}
	}
	return directories
}

func DirectoryOrCurrent(path, current string) string {
	if directory, known := literalDirectory(path, current); known {
		return directory
	}
	return current
}

func literalDirectory(path, current string) (directory string, known bool) {
	if stillToExpand(path) {
		return "", false
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		path = os.Getenv("HOME") + path[1:]
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path), true
	}
	return filepath.Join(current, path), true
}

func stillToExpand(path string) bool {
	otherUsersHome := strings.HasPrefix(path, "~") && path != "~" && !strings.HasPrefix(path, "~/")
	return strings.ContainsAny(path, "$`") || otherUsersHome
}
