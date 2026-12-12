package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Root(folder string) (string, error) {
	output, err := exec.Command("git", "-C", folder, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse in %s: %w", folder, err)
	}
	return strings.TrimSpace(string(output)), nil
}

func Files(root string) ([]string, error) {
	output, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.md").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files in %s: %w", root, err)
	}
	files := []string{}
	for _, file := range strings.Split(strings.TrimRight(string(output), "\x00"), "\x00") {
		if _, err := os.Stat(filepath.Join(root, file)); file != "" && err == nil {
			files = append(files, file)
		}
	}
	return files, nil
}

func CheckFiles(root string, files []string) []Problem {
	problems := []Problem{}
	for _, file := range files {
		content, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			problems = append(problems, Problem{Path: file, Line: 1, Rule: "read", Text: err.Error()})
			continue
		}
		problems = append(problems, Check(root, file, content)...)
	}
	return problems
}

type hookInput struct {
	ToolInput struct {
		FilePath string `json:"file_path"`
	} `json:"tool_input"`
}

// Exit 2 hands the report to Claude Code's agent as a PostToolUse hook result.
func RunHook(root string, input io.Reader, report io.Writer) int {
	var hook hookInput
	if err := json.NewDecoder(input).Decode(&hook); err != nil {
		fmt.Fprintf(report, "doccheck: hook input is no JSON with tool_input.file_path: %v\n", err)
		return 1
	}
	written := hook.ToolInput.FilePath
	if !strings.HasSuffix(written, ".md") || !filepath.IsAbs(written) {
		return 0
	}
	file, err := filepath.Rel(root, written)
	if err != nil || strings.HasPrefix(file, "..") {
		return 0
	}
	if exec.Command("git", "-C", root, "check-ignore", "-q", "--", file).Run() == nil {
		return 0
	}
	problems := CheckFiles(root, []string{filepath.ToSlash(file)})
	if len(problems) == 0 {
		return 0
	}
	var lines bytes.Buffer
	for _, problem := range problems {
		fmt.Fprintln(&lines, problem)
	}
	fmt.Fprint(report, lines.String())
	return 2
}
