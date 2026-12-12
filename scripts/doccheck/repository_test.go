package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRepositoryDocumentationKeepsItsRules(t *testing.T) {
	root, err := Root(".")
	if err != nil {
		t.Fatal(err)
	}
	files, err := Files(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range CheckFiles(root, files) {
		t.Error(problem)
	}
}

func exampleRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if output, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, output)
	}
	write := func(name, content string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(".gitignore", "specs/\n")
	write("README.md", "The runner calls beginTurn first.\n")
	write("specs/plan.md", "The runner calls beginTurn first.\n")
	write("main.go", "package main\n")
	return root
}

func hookPayload(file string) string {
	return `{"hook_event_name":"PostToolUse","tool_name":"Write","tool_input":{"file_path":"` + file + `"}}`
}

func TestHookRefusesAWrittenFileThatBreaksARule(t *testing.T) {
	root := exampleRepository(t)
	var report bytes.Buffer
	status := RunHook(root, strings.NewReader(hookPayload(filepath.Join(root, "README.md"))), &report)
	if status != 2 || !strings.Contains(report.String(), "README.md:1: identifier: \"beginTurn\"") {
		t.Fatalf("status %d, report %q; want 2 naming the identifier", status, report.String())
	}
}

func TestHookLetsOtherFilesPass(t *testing.T) {
	root := exampleRepository(t)
	for name, file := range map[string]string{
		"ignored":    filepath.Join(root, "specs", "plan.md"),
		"code":       filepath.Join(root, "main.go"),
		"outside":    "/tmp/elsewhere/README.md",
		"relative":   "README.md",
		"empty path": "",
	} {
		var report bytes.Buffer
		if status := RunHook(root, strings.NewReader(hookPayload(file)), &report); status != 0 || report.Len() != 0 {
			t.Errorf("%s: status %d, report %q; want 0 and silence", name, status, report.String())
		}
	}
}

func TestHookFailsOnInputItCannotRead(t *testing.T) {
	var report bytes.Buffer
	if status := RunHook(t.TempDir(), strings.NewReader("{not json"), &report); status != 1 || !strings.Contains(report.String(), "hook input") {
		t.Fatalf("status %d, report %q; want 1 naming the hook input", status, report.String())
	}
}
