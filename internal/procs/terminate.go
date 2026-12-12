package procs

import (
	"errors"
	"fmt"
	"syscall"
)

func (t Tracker) Terminate(run Run) (<-chan struct{}, error) {
	if err := t.refuse(run.ProcessGroup); err != nil {
		return nil, err
	}
	termErr := t.Host.Signal(run.ProcessGroup, syscall.SIGTERM)
	failures := []error{ended(termErr)}
	pids, err := t.vmPIDs(run)
	if err != nil {
		failures = append(failures, fmt.Errorf("heavy: VM processes of run %s not terminated: %w", run.ID, err))
	}
	failures = append(failures, t.sendVM(run, "TERM", "terminated", pids))
	contErr := t.Host.Signal(run.ProcessGroup, syscall.SIGCONT)
	if termErr == nil && errors.Is(contErr, syscall.EPERM) && !t.Host.Alive(run.ProcessGroup) {
		t.Logger.Info("the group of a run ended on SIGTERM before SIGCONT", "id", run.ID, "process_group", run.ProcessGroup)
		contErr = nil
	}
	failures = append(failures, ended(contErr), t.sendVM(run, "CONT", "continued", pids), t.unpause(run))
	t.Logger.Info("terminated the processes of a run", "id", run.ID, "process_group", run.ProcessGroup)
	done := make(chan struct{})
	wait := t.Clock.After(KillAfter)
	go func() {
		defer close(done)
		<-wait
		t.kill(run)
	}()
	return done, errors.Join(failures...)
}

func ended(err error) error {
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}

func (t Tracker) kill(run Run) {
	if t.Host.Alive(run.ProcessGroup) {
		t.Logger.Info("killing what is left of a run", "id", run.ID, "process_group", run.ProcessGroup)
		if err := t.Host.Signal(run.ProcessGroup, syscall.SIGKILL); err != nil {
			t.Logger.Warn("killing the process group of a run failed", "id", run.ID, "error", err.Error())
		}
	}
	if err := t.signalVM(run, "KILL", "killed"); err != nil {
		t.Logger.Warn("killing the VM processes of a run failed", "id", run.ID, "error", err.Error())
	}
}

func (t Tracker) RSS(run Run) (int64, error) {
	host, err := t.Host.RSS(run.ProcessGroup)
	if err != nil {
		return 0, fmt.Errorf("heavy: measuring the process group of run %s: %w", run.ID, err)
	}
	vm, err := t.vmRSS(run)
	if err != nil {
		return host, fmt.Errorf("heavy: VM processes of run %s not measured: %w", run.ID, err)
	}
	return host + vm, nil
}

func (t Tracker) vmRSS(run Run) (int64, error) {
	processes, err := t.VM.Find(run.ID)
	if err != nil {
		return 0, err
	}
	usage, err := t.VM.Containers()
	if err != nil {
		return 0, err
	}
	containers, err := t.CoStarted(run)
	if err != nil {
		return 0, err
	}
	own := map[string]bool{}
	for _, container := range containers {
		own[container.ID] = true
	}
	var total int64
	for _, process := range processes {
		if !own[process.Container] {
			total += process.RSSBytes
		}
	}
	for _, container := range usage {
		if own[container.ID] {
			total += container.RSSBytes
		}
	}
	return total, nil
}
