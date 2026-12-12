package testkit

import (
	"os"
	"testing"
)

// macOS allows 104 bytes for socket paths, so the directory sits directly in the temporary directory.
func StateDir(t *testing.T) string {
	t.Helper()
	directory, err := os.MkdirTemp("", "heavy-state-")
	if err != nil {
		t.Fatalf("creating a state directory: %v", err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(directory); err != nil {
			t.Errorf("removing state directory %s: %v", directory, err)
		}
	})
	t.Setenv("HEAVY_STATE_DIRECTORY", directory)
	return directory
}

func Home(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	t.Setenv("HOME", directory)
	return directory
}
