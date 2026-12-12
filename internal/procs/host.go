package procs

import (
	"fmt"
	"syscall"
)

var signalNames = map[syscall.Signal]string{syscall.SIGSTOP: "SIGSTOP", syscall.SIGCONT: "SIGCONT", syscall.SIGTERM: "SIGTERM", syscall.SIGKILL: "SIGKILL"}

type SystemHost struct{}

func (SystemHost) Signal(group int, signal syscall.Signal) error {
	if err := syscall.Kill(-group, signal); err != nil {
		return fmt.Errorf("heavy: sending %s to process group %d: %w", signalNames[signal], group, err)
	}
	return nil
}

// macOS answers EPERM for a group of zombies, which no signal reaches either.
func (SystemHost) Alive(group int) bool {
	return syscall.Kill(-group, 0) == nil
}

func (SystemHost) OwnGroup() int {
	return syscall.Getpgrp()
}
