package daemon

import (
	"time"

	"github.com/andreasisaak/heavy/internal/history"
	"github.com/andreasisaak/heavy/internal/protocol"
)

const recentResults = 5

const foreignFresh = 2 * foreignEvery

func (s *server) machineStatus(now time.Time, recent []history.Record) *protocol.Machine {
	measurements := s.machine.Measurements(s.load)
	if measurements.Cores < 1 {
		return nil
	}
	machine := &protocol.Machine{
		Cores: measurements.Cores, VMMeasured: measurements.VMMeasured, VMAvailableBytes: measurements.VMAvailableBytes,
		SwapOutBytesPer2s: measurements.SwapOutBytesPer2s, Load1: measurements.Load1, HostFreePercent: measurements.HostFreePercent,
		FreeSeries: s.machine.FreeSeries(now), Foreign: []protocol.ForeignContainer{}, Recent: []protocol.Result{},
	}
	if now.Sub(s.biggestAt) <= foreignFresh {
		machine.Foreign = s.biggest
	}
	for _, record := range recent {
		machine.Recent = append(machine.Recent, protocol.Result{
			Label: record.Label, Checkout: record.Checkout, ExitStatus: record.ExitStatus, Reason: record.Reason,
			Started: record.Started, Ended: record.Ended,
		})
	}
	return machine
}
