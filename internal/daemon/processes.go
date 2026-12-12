package daemon

import (
	"errors"
	"time"

	"github.com/andreasisaak/heavy/internal/helper"
	"github.com/andreasisaak/heavy/internal/procs"
	"github.com/andreasisaak/heavy/internal/sampler"
)

type afterClock struct{}

func (afterClock) After(wait time.Duration) <-chan time.Time { return time.After(wait) }

type absentVM struct{}

func (absentVM) Find(string) ([]helper.Process, error)   { return nil, nil }
func (absentVM) Containers() ([]helper.Container, error) { return nil, nil }
func (absentVM) Signal(string, string, []int) (helper.Signaled, error) {
	return helper.Signaled{Sent: []int{}, Skipped: []int{}}, nil
}

type absentDocker struct{}

func (absentDocker) Containers() ([]procs.Container, error) { return nil, nil }
func (absentDocker) Pause(string) error                     { return nil }
func (absentDocker) Unpause(string) error                   { return nil }

type machineHelper interface {
	procs.VM
	Sample() (helper.Sample, error)
	Close() error
}

func (s *server) tracker() procs.Tracker {
	tracker := procs.Tracker{Host: procs.SystemHost{}, VM: absentVM{}, Docker: absentDocker{}, Clock: afterClock{}, Logger: s.logger}
	if _, measured := s.machine.VMStatus(); s.vm != nil && measured {
		tracker.VM = s.vm
		if s.docker != nil {
			tracker.Docker = s.docker
		}
	}
	return tracker
}

func processRun(current *run) procs.Run {
	return procs.Run{ID: current.id, ProcessGroup: current.processGroup, Worktree: current.register.Worktree, Started: current.started}
}

func (s *server) work() {
	for job := range s.jobs {
		job()
	}
	close(s.worked)
}

func (s *server) queueJob(job func() error) <-chan error {
	result := make(chan error, 1)
	s.jobs <- func() { result <- job() }
	return result
}

func reportable(err error) error {
	if err == nil {
		return nil
	}
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		if errors.Is(err, sampler.ErrNotReachable) {
			return nil
		}
		return err
	}
	var kept []error
	for _, part := range joined.Unwrap() {
		if part := reportable(part); part != nil {
			kept = append(kept, part)
		}
	}
	return errors.Join(kept...)
}

func (s *server) report(current *run, action string, err error) {
	if err == nil {
		return
	}
	if kept := reportable(err); kept != nil {
		s.logger.Warn("acting on the processes of a run failed", "id", current.id, "action", action, "error", kept.Error())
		s.tell(current, kept.Error())
		return
	}
	s.logger.Info("the VM processes of a run were out of reach", "id", current.id, "action", action, "error", err.Error())
}
