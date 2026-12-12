package sampler

import (
	"syscall"

	"github.com/andreasisaak/heavy/internal/cgroup"
	"github.com/andreasisaak/heavy/internal/helper"
)

type LocalOptions struct {
	ProcRoot   string
	CgroupRoot string
	PageSize   int64
	Kill       func(pid int, signal syscall.Signal) error
}

type Local struct {
	helper     helper.Options
	cgroupRoot string
}

func NewLocal(options LocalOptions) *Local {
	return &Local{
		helper:     helper.Options{Root: options.ProcRoot, PageSize: options.PageSize, Kill: options.Kill, Mode: helper.AsTheUserOfTheDaemon},
		cgroupRoot: options.CgroupRoot,
	}
}

func (l *Local) Sample() (helper.Sample, error) {
	sample, err := helper.ReadSample(l.helper)
	if err != nil {
		return helper.Sample{}, err
	}
	headroom, limited, err := cgroup.Headroom(l.helper.Root, l.cgroupRoot)
	if err != nil {
		return helper.Sample{}, err
	}
	if limited {
		sample.MemAvailableBytes = min(sample.MemAvailableBytes, headroom)
	}
	return sample, nil
}

func (l *Local) Find(tag string) ([]helper.Process, error) {
	return helper.Find(l.helper, tag)
}

func (l *Local) Containers() ([]helper.Container, error) {
	return helper.ContainerUsage(l.helper)
}

func (l *Local) Signal(tag, signal string, pids []int) (helper.Signaled, error) {
	return helper.SignalTagged(l.helper, helper.Request{Type: "signal", Tag: tag, Signal: signal, PIDs: pids})
}

func (l *Local) Close() error {
	return nil
}
