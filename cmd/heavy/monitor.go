package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andreasisaak/heavy/internal/daemon"
	"github.com/andreasisaak/heavy/internal/monitor"
)

const (
	monitorFindFor      = 30 * time.Second
	monitorRetryPause   = time.Second
	monitorOutageNotice = time.Minute
)

func runMonitor(arguments []string, stdout, stderr io.Writer) int {
	session := ""
	switch {
	case len(arguments) == 0:
	case arguments[0] == "--session" && (len(arguments) < 2 || arguments[1] == ""):
		fmt.Fprintf(stderr, "heavy: --session needs a session id. %s\n", usage)
		return exitUsage
	case arguments[0] == "--session" && len(arguments) == 2:
		session = arguments[1]
	default:
		unexpected := arguments[0]
		if unexpected == "--session" {
			unexpected = arguments[2]
		}
		fmt.Fprintf(stderr, "heavy: --monitor takes only --session <id>, got %s. %s\n", unexpected, usage)
		return exitUsage
	}
	connect, err := connectOptions()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	err = monitor.Run(ctx, monitor.Dependencies{
		StateDirectory: connect.StateDirectory,
		Connect:        func() (*daemon.Connection, error) { return daemon.Connect(connect) },
		Process:        monitor.ReadProcess, PID: os.Getpid(), Session: session, Stdout: stdout, Stderr: stderr,
		FindFor: monitorFindFor, RetryPause: monitorRetryPause, Now: time.Now, OutageNotice: monitorOutageNotice,
	})
	if err != nil {
		fmt.Fprintln(stdout, "heavy: the session monitor stopped: "+err.Error())
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
