package monitor

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/andreasisaak/heavy/internal/sessions"
)

var claudePrograms = map[string]bool{"claude": true, "node": true}

// In the experimental code mode the native Claude Code restarts itself as a child that runs its version file under
// ~/.local/share/claude/versions, and that child holds the session.
func isClaudeCode(program string) bool {
	if claudePrograms[filepath.Base(program)] {
		return true
	}
	versions := filepath.Dir(program)
	return filepath.Base(versions) == "versions" && filepath.Base(filepath.Dir(versions)) == "claude"
}

func locate(ctx context.Context, deps Dependencies) (target, error) {
	if deps.Session != "" {
		return target{session: deps.Session}, nil
	}
	deadline := time.Now().Add(deps.FindFor)
	for {
		pid, err := registeredClaude(deps)
		if err != nil {
			return target{}, err
		}
		if pid > 0 {
			return target{claudePID: pid}, nil
		}
		if !time.Now().Before(deadline) {
			return target{}, fmt.Errorf("heavy: found no registered Claude Code session among the ancestors of pid %d", deps.PID)
		}
		if !pause(ctx, deps.RetryPause) {
			return target{}, ctx.Err()
		}
	}
}

func registeredClaude(deps Dependencies) (int, error) {
	pid, claude, err := nearestClaude(deps)
	if err != nil || pid == 0 {
		return 0, err
	}
	registration, err := sessions.Read(deps.StateDirectory, pid)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if registration.Time < claude.Started.Unix()-startRounding {
		return 0, nil
	}
	return pid, nil
}

const startRounding = 1

func nearestClaude(deps Dependencies) (int, Process, error) {
	process, err := deps.Process(deps.PID)
	for err == nil && process.Parent > 1 {
		pid := process.Parent
		process, err = deps.Process(pid)
		if err == nil && isClaudeCode(process.Program) {
			return pid, process, nil
		}
	}
	return 0, Process{}, err
}
