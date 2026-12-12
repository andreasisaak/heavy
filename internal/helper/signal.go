package helper

import (
	"errors"
	"fmt"
	"syscall"
)

var signals = map[string]syscall.Signal{"STOP": syscall.SIGSTOP, "CONT": syscall.SIGCONT, "TERM": syscall.SIGTERM, "KILL": syscall.SIGKILL}

const initProcess = 1

// kill(2) sends to the process group of the caller for 0, to every process it may signal for -1, and to the
// process group -pid below that.
func killSendsToMany(pid int) bool {
	return pid <= 0
}

func SignalTagged(options Options, request Request) (Signaled, error) {
	if request.Tag == "" {
		return Signaled{}, errors.New("heavy: signal needs a tag")
	}
	number, known := signals[request.Signal]
	if !known {
		return Signaled{}, fmt.Errorf("heavy: unknown signal %q, expected STOP, CONT, TERM or KILL", request.Signal)
	}
	signaled := Signaled{Sent: []int{}, Skipped: []int{}}
	for _, pid := range request.PIDs {
		if pid == initProcess || killSendsToMany(pid) {
			signaled.Skipped = append(signaled.Skipped, pid)
			continue
		}
		carries, err := tagged(options.Root, pid, request.Tag)
		if err != nil && !vanished(err) && !options.Mode.outOfReach(err) {
			return Signaled{}, fmt.Errorf("heavy: reading process %d: %w", pid, err)
		}
		if !carries {
			signaled.Skipped = append(signaled.Skipped, pid)
			continue
		}
		if err := options.Kill(pid, number); errors.Is(err, syscall.ESRCH) {
			signaled.Skipped = append(signaled.Skipped, pid)
			continue
		} else if err != nil {
			return Signaled{}, fmt.Errorf("heavy: sending %s to process %d: %w", request.Signal, pid, err)
		}
		signaled.Sent = append(signaled.Sent, pid)
	}
	return signaled, nil
}
