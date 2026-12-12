package detect

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	composeLabel   = `{{index .Config.Labels "com.docker.compose.project.working_dir"}}`
	inspectTimeout = 10 * time.Second
)

func ContainerLookup(path string, logger *slog.Logger) ContainerDirectory {
	return func(name string) (string, bool) {
		docker, found := RealProgram("docker", path)
		if !found {
			logger.Warn("found no docker on PATH, so the container names no compose project", "container", name)
			return "", false
		}
		deadline, cancel := context.WithTimeout(context.Background(), inspectTimeout)
		defer cancel()
		var stdout, stderr bytes.Buffer
		command := exec.CommandContext(deadline, docker, "inspect", "--format", composeLabel, name)
		command.Stdout, command.Stderr = &stdout, &stderr
		if err := command.Run(); err != nil {
			logger.Warn("docker inspect failed, so the container names no compose project",
				"container", name, "docker", docker, "error", err.Error(), "stderr", strings.TrimSpace(stderr.String()))
			return "", false
		}
		directory := strings.TrimSpace(stdout.String())
		return directory, directory != ""
	}
}

const zeroShimScript = "heavy-shim"

func RealProgram(name, path string) (string, bool) {
	return RealProgramExcept(name, path, nil)
}

func RealProgramExcept(name, path string, except []string) (string, bool) {
	for _, directory := range filepath.SplitList(path) {
		if directory == "" {
			continue
		}
		candidate := filepath.Join(directory, name)
		if slices.Contains(except, candidate) {
			continue
		}
		information, err := os.Stat(candidate)
		if err != nil || information.IsDir() || information.Mode()&0o111 == 0 {
			continue
		}
		if target, err := filepath.EvalSymlinks(candidate); err == nil && filepath.Base(target) == "heavy" {
			continue
		}
		if _, err := os.Stat(filepath.Join(directory, zeroShimScript)); err == nil {
			continue
		}
		return candidate, true
	}
	return "", false
}
