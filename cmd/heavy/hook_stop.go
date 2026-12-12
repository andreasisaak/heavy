package main

import (
	"fmt"
	"io"
	"time"

	"github.com/andreasisaak/heavy/internal/client"
	"github.com/andreasisaak/heavy/internal/daemon"
	"github.com/andreasisaak/heavy/internal/protocol"
	"github.com/andreasisaak/heavy/internal/stophook"
)

// Claude Code blocks a PreToolUse tool call on exit status 2 and shows stderr as the reason.
const exitBlock = 2

func runStopHook(stdin io.Reader, stdout, stderr io.Writer) int {
	state, err := daemon.StateDirectory()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitBlock
	}
	deps := stophook.Dependencies{StateDirectory: state, Queue: runningQueue, Now: time.Now}
	if err := stophook.Run(stdin, stdout, deps); err != nil {
		fmt.Fprintln(stderr, err)
		return exitBlock
	}
	return 0
}

func runningQueue() ([]protocol.RunStatus, error) {
	connect, err := connectOptions()
	if err != nil {
		return nil, err
	}
	status, _, err := client.StatusIfRunning(connect)
	return status.Runs, err
}
