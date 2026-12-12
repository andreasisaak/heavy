package procs

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/andreasisaak/heavy/internal/helper"
)

const KillAfter = 10 * time.Second

type Run struct {
	ID           string
	ProcessGroup int
	Worktree     string
	Started      time.Time
}

type Container struct {
	ID               string
	Name             string
	WorkingDirectory string
	Started          time.Time
	Paused           bool
}

type Host interface {
	Signal(group int, signal syscall.Signal) error
	Alive(group int) bool
	RSS(group int) (int64, error)
	OwnGroup() int
}

type VM interface {
	Find(tag string) ([]helper.Process, error)
	Containers() ([]helper.Container, error)
	Signal(tag, signal string, pids []int) (helper.Signaled, error)
}

type Docker interface {
	Containers() ([]Container, error)
	Pause(name string) error
	Unpause(name string) error
}

type Clock interface {
	After(time.Duration) <-chan time.Time
}

type Tracker struct {
	Host   Host
	VM     VM
	Docker Docker
	Clock  Clock
	Logger *slog.Logger
}

func (t Tracker) refuse(group int) error {
	if group <= 1 {
		return fmt.Errorf("heavy: refusing to signal process group %d", group)
	}
	if group == t.Host.OwnGroup() {
		return fmt.Errorf("heavy: refusing to signal process group %d: it is the daemon's own group", group)
	}
	return nil
}

func (t Tracker) CoStarted(run Run) ([]Container, error) {
	if !filepath.IsAbs(run.Worktree) {
		return nil, fmt.Errorf("heavy: run %s has the worktree %q, expected an absolute path, so heavy claims no container", run.ID, run.Worktree)
	}
	all, err := t.Docker.Containers()
	if err != nil {
		return nil, fmt.Errorf("heavy: listing the containers of run %s: %w", run.ID, err)
	}
	var found []Container
	worktree := filepath.Clean(run.Worktree)
	for _, container := range all {
		directory := filepath.Clean(container.WorkingDirectory)
		inside := filepath.IsAbs(directory) && (directory == worktree || strings.HasPrefix(directory, worktree+string(filepath.Separator)))
		if inside && container.Started.After(run.Started) {
			found = append(found, container)
		}
	}
	return found, nil
}

func (t Tracker) signalVM(run Run, signal, verb string) error {
	pids, err := t.vmPIDs(run)
	if err != nil {
		return fmt.Errorf("heavy: VM processes of run %s not %s: %w", run.ID, verb, err)
	}
	return t.sendVM(run, signal, verb, pids)
}

func (t Tracker) vmPIDs(run Run) ([]int, error) {
	processes, err := t.VM.Find(run.ID)
	if err != nil {
		return nil, err
	}
	pids := make([]int, len(processes))
	for index, process := range processes {
		pids[index] = process.PID
	}
	return pids, nil
}

func (t Tracker) sendVM(run Run, signal, verb string, pids []int) error {
	if len(pids) == 0 {
		return nil
	}
	signaled, err := t.VM.Signal(run.ID, signal, pids)
	if err != nil {
		return fmt.Errorf("heavy: VM processes of run %s not %s: %w", run.ID, verb, err)
	}
	t.Logger.Info("signaled the VM processes of a run", "id", run.ID, "signal", signal, "sent", signaled.Sent, "skipped", signaled.Skipped)
	return nil
}

func (t Tracker) Pause(run Run) error {
	if err := t.refuse(run.ProcessGroup); err != nil {
		return err
	}
	hostError := t.Host.Signal(run.ProcessGroup, syscall.SIGSTOP)
	vmError := t.signalVM(run, "STOP", "paused")
	return errors.Join(hostError, vmError, t.containers(run, func(container Container) error {
		if container.Paused {
			return nil
		}
		return t.Docker.Pause(container.Name)
	}))
}

func (t Tracker) Resume(run Run) error {
	if err := t.refuse(run.ProcessGroup); err != nil {
		return err
	}
	hostError := t.Host.Signal(run.ProcessGroup, syscall.SIGCONT)
	vmError := t.signalVM(run, "CONT", "resumed")
	return errors.Join(hostError, vmError, t.unpause(run))
}

func (t Tracker) unpause(run Run) error {
	return t.containers(run, func(container Container) error {
		if !container.Paused {
			return nil
		}
		return t.Docker.Unpause(container.Name)
	})
}

func (t Tracker) containers(run Run, action func(Container) error) error {
	containers, err := t.CoStarted(run)
	if err != nil {
		return err
	}
	var failures []error
	for _, container := range containers {
		if err := action(container); err != nil {
			failures = append(failures, fmt.Errorf("heavy: container %s of run %s: %w", container.Name, run.ID, err))
		}
	}
	return errors.Join(failures...)
}
