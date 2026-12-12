package lists

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Checkout struct {
	Toplevel string
	Main     string
}

func FindCheckout(directory string) (checkout Checkout, found bool, err error) {
	if information, err := os.Stat(directory); err != nil || !information.IsDir() {
		return Checkout{}, false, nil
	}
	command := exec.Command("git", "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir")
	command.Dir = directory
	output, err := command.Output()
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return Checkout{}, false, nil
	}
	if err != nil {
		return Checkout{}, false, failure("git failed in %s: %v", directory, err)
	}
	lines := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
	if len(lines) != 2 {
		return Checkout{}, false, failure("git rev-parse in %s printed %q, expected the toplevel and the common directory", directory, output)
	}
	return Checkout{Toplevel: realPath(lines[0]), Main: realPath(filepath.Dir(lines[1]))}, true, nil
}

func realPath(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	var missing []string
	for current := absolute; ; current = filepath.Dir(current) {
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			return filepath.Join(append([]string{resolved}, missing...)...)
		}
		if filepath.Dir(current) == current {
			return absolute
		}
		missing = append([]string{filepath.Base(current)}, missing...)
	}
}
