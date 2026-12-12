package testkit

import (
	"os"
	"path/filepath"
	"testing"
)

func FakeProgram(t *testing.T, directory, name, script string) string {
	t.Helper()
	path := filepath.Join(directory, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatalf("writing fake program %s: %v", path, err)
	}
	return path
}
