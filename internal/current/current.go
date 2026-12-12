package current

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"

	"github.com/andreasisaak/heavy/internal/protocol"
)

func Shims(state string) string {
	return filepath.Join(state, "current", "shims")
}

func Point(state, root string, starting bool) error {
	if _, err := os.Stat(filepath.Join(root, "shims")); err != nil {
		return nil
	}
	link := filepath.Join(state, "current")
	linked, err := os.Readlink(link)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return replace(state, link, root)
	case errors.Is(err, syscall.EINVAL):
		return fmt.Errorf("heavy: %s is no link to a plugin folder of heavy; remove it, heavy makes the link again", link)
	case err != nil:
		return fmt.Errorf("heavy: reading the link to the plugin folder of heavy: %w", err)
	case linked == root:
		return nil
	}
	if _, err := os.Stat(filepath.Join(linked, "shims")); errors.Is(err, fs.ErrNotExist) {
		return replace(state, link, root)
	}
	mine, err := protocol.LocalIdentity(filepath.Join(root, "bin", "heavy"))
	if err != nil {
		return err
	}
	theirs, err := protocol.LocalIdentity(filepath.Join(linked, "bin", "heavy"))
	if err != nil {
		return replace(state, link, root)
	}
	if mine.NewerVersion(theirs) || (starting && mine.RebuildOf(theirs)) {
		return replace(state, link, root)
	}
	return nil
}

func replace(state, link, root string) error {
	if err := os.MkdirAll(state, 0o700); err != nil {
		return fmt.Errorf("heavy: creating the state directory %s: %w", state, err)
	}
	temporary := link + ".new." + strconv.Itoa(os.Getpid())
	if err := os.Symlink(root, temporary); err != nil {
		return fmt.Errorf("heavy: linking %s to %s: %w", temporary, root, err)
	}
	if err := os.Rename(temporary, link); err != nil {
		os.Remove(temporary)
		return fmt.Errorf("heavy: moving the link to %s into place: %w", root, err)
	}
	return nil
}
