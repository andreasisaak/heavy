package stophook

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const repeatWindow = 600 * time.Second

func repeatedStop(stops, task string, now time.Time) (bool, error) {
	if err := os.MkdirAll(stops, 0o700); err != nil {
		return false, fmt.Errorf("heavy: creating the stop markers directory: %w", err)
	}
	marker := filepath.Join(stops, task)
	content, err := os.ReadFile(marker)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return false, fmt.Errorf("heavy: reading the stop marker: %w", err)
	default:
		denied, err := strconv.ParseInt(string(content), 10, 64)
		if err != nil {
			return false, fmt.Errorf("heavy: %s: expected the Unix time of the denied stop, got %q; remove the file to reset it", marker, content)
		}
		if now.Sub(time.Unix(denied, 0)) <= repeatWindow {
			if err := os.Remove(marker); err != nil {
				return false, fmt.Errorf("heavy: removing the stop marker: %w", err)
			}
			return true, nil
		}
	}
	if err := os.WriteFile(marker, []byte(strconv.FormatInt(now.Unix(), 10)), 0o600); err != nil {
		return false, fmt.Errorf("heavy: writing the stop marker: %w", err)
	}
	return false, nil
}
