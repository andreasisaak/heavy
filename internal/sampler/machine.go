package sampler

import (
	"errors"
	"time"

	"github.com/andreasisaak/heavy/internal/helper"
	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/platform"
	"github.com/andreasisaak/heavy/internal/scheduler"
)

var errNoSampleYet = errors.New("yet")

type Machine struct {
	host    *Host
	vmFree  Series
	vmSwap  Series
	vmLast  helper.Sample
	vmAt    time.Time
	vmError error
	vmFirst bool
}

func NewMachine() *Machine {
	return &Machine{host: NewHost(), vmError: errNoSampleYet, vmFirst: true}
}

func (m *Machine) AddHost(sample HostSample) {
	m.host.Add(sample)
}

func (m *Machine) AddVM(at time.Time, sample helper.Sample) {
	if !m.vmFirst && at.After(m.vmAt) && sample.SwapOutBytes >= m.vmLast.SwapOutBytes {
		swapped := float64(sample.SwapOutBytes - m.vmLast.SwapOutBytes)
		m.vmSwap.Add(at, swapped*float64(2*time.Second)/float64(at.Sub(m.vmAt)))
	}
	m.vmFree.Add(at, float64(sample.MemAvailableBytes))
	m.vmLast, m.vmAt, m.vmError, m.vmFirst = sample, at, nil, false
}

func (m *Machine) VMFailed(err error) {
	m.vmError = err
}

func (m *Machine) VMStatus() (notMeasuredLine string, measured bool) {
	if m.vmError == nil {
		return "", true
	}
	if errors.Is(m.vmError, errNoSampleYet) {
		return platform.Docker + ": not measured yet", false
	}
	return platform.Docker + ": not measured (" + m.vmError.Error() + ")", false
}

func (m *Machine) Measurements(load lists.Load) scheduler.Measurements {
	measurements := m.host.Measurements(load)
	if m.vmError != nil || measurements.Cores < 1 {
		return measurements
	}
	measurements.VMMeasured, measurements.VMAvailableBytes = true, m.vmLast.MemAvailableBytes
	measurements.Cores, measurements.Load1 = m.vmLast.Cores, m.vmLast.Load1
	measurements.SwapOutBytesPer2s = max(measurements.SwapOutBytesPer2s, int64(m.vmSwap.Mean(30*time.Second)))
	pressure := m.vmFree.HeldFor(func(free float64) bool { return free < float64(load.VMPressureBytes) })
	recovered := m.vmFree.HeldFor(func(free float64) bool { return free >= float64(load.VMRecoveredBytes) })
	measurements.PressureFor = max(measurements.PressureFor, pressure)
	measurements.RecoveredFor = min(measurements.RecoveredFor, recovered)
	return measurements
}

func (m *Machine) FreeSeries(now time.Time) []int64 {
	series := []int64{}
	if m.vmError != nil {
		return series
	}
	for _, low := range m.vmFree.Lows(now, 3*time.Minute, 10) {
		series = append(series, int64(low))
	}
	return series
}
