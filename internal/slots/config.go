package slots

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

const form = `{"max_parallel": 8, "slots": "/var/lib/heavy/slots"} with both keys, "max_parallel" a whole number from 1 and "slots" an absolute folder`

type Config struct {
	Path        string
	MaxParallel int
	Folder      string
}

func ConfigPath() string {
	if path := os.Getenv("HEAVY_MACHINE_CONFIG"); path != "" {
		return path
	}
	return "/etc/heavy/config.json"
}

func Load(path string) (config Config, found bool, err error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, false, nil
	}
	if err != nil {
		return Config{}, false, fmt.Errorf("heavy: reading the machine configuration %s: %w", path, err)
	}
	var document struct {
		MaxParallel *int    `json:"max_parallel"`
		Slots       *string `json:"slots"`
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	shape := fmt.Errorf("heavy: %s: expected %s, got %s", path, form, bytes.TrimSpace(content))
	if err := decoder.Decode(&document); err != nil {
		return Config{}, false, shape
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return Config{}, false, shape
	}
	if document.MaxParallel == nil || *document.MaxParallel < 1 || document.Slots == nil || !filepath.IsAbs(*document.Slots) {
		return Config{}, false, shape
	}
	return Config{Path: path, MaxParallel: *document.MaxParallel, Folder: *document.Slots}, true, nil
}
