package shim

import (
	"github.com/andreasisaak/heavy/internal/client"
	"github.com/andreasisaak/heavy/internal/daemon"
	"github.com/andreasisaak/heavy/internal/protocol"
)

func activeRun(connect func() (daemon.ConnectOptions, error), id string) (run protocol.RunStatus, active, reached bool, err error) {
	options, err := connect()
	if err != nil {
		return protocol.RunStatus{}, false, false, err
	}
	status, found, err := client.StatusIfRunning(options)
	if err != nil || !found {
		return protocol.RunStatus{}, false, found, err
	}
	for _, run := range status.Runs {
		if run.ID == id && (run.State == "running" || run.State == "paused") {
			return run, true, true, nil
		}
	}
	return protocol.RunStatus{}, false, true, nil
}
