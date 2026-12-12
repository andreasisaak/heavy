package sampler

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/scheduler"
)

type HostSample struct {
	Time          time.Time
	FreePercent   int
	MemoryBytes   int64
	Cores         int
	Load1         float64
	SwapUsedBytes int64
	PageSize      int64
	SwapOutPages  uint64
}

func SwapOutPer2s(previous, current HostSample) int64 {
	if !current.Time.After(previous.Time) {
		panic(fmt.Sprintf("sampler: sample at %s does not follow the one at %s", current.Time, previous.Time))
	}
	if current.SwapOutPages < previous.SwapOutPages {
		panic(fmt.Sprintf("sampler: swapouts fell from %d to %d", previous.SwapOutPages, current.SwapOutPages))
	}
	swapped := float64(current.SwapOutPages-previous.SwapOutPages) * float64(current.PageSize)
	return int64(swapped * float64(2*time.Second) / float64(current.Time.Sub(previous.Time)))
}

var (
	vmStatPageSize = regexp.MustCompile(`page size of ([0-9]+) bytes`)
	vmStatSwapouts = regexp.MustCompile(`(?m)^Swapouts:\s+([0-9]+)\.$`)
)

func ParseVMStat(output string) (pageSize int64, swapouts uint64, err error) {
	size := vmStatPageSize.FindStringSubmatch(output)
	if size == nil {
		return 0, 0, fmt.Errorf("heavy: vm_stat printed no page size, got %q", output)
	}
	count := vmStatSwapouts.FindStringSubmatch(output)
	if count == nil {
		return 0, 0, fmt.Errorf("heavy: vm_stat printed no Swapouts line, got %q", output)
	}
	pageSize, err = strconv.ParseInt(size[1], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("heavy: vm_stat page size %s: %w", size[1], err)
	}
	swapouts, err = strconv.ParseUint(count[1], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("heavy: vm_stat swapouts %s: %w", count[1], err)
	}
	return pageSize, swapouts, nil
}

type Host struct {
	free    Series
	swap    Series
	last    HostSample
	sampled bool
}

func NewHost() *Host {
	return &Host{}
}

func (h *Host) Add(sample HostSample) {
	if h.sampled {
		h.swap.Add(sample.Time, float64(SwapOutPer2s(h.last, sample)))
	}
	h.free.Add(sample.Time, float64(sample.FreePercent))
	h.last, h.sampled = sample, true
}

func (h *Host) Measurements(load lists.Load) scheduler.Measurements {
	if !h.sampled {
		return scheduler.Measurements{}
	}
	return scheduler.Measurements{
		Cores:             h.last.Cores,
		Load1:             h.last.Load1,
		HostFreePercent:   h.last.FreePercent,
		HostMemoryBytes:   h.last.MemoryBytes,
		SwapOutBytesPer2s: int64(h.swap.Mean(30 * time.Second)),
		PressureFor:       h.free.HeldFor(func(level float64) bool { return level < float64(load.HostPressurePercent) }),
		RecoveredFor:      h.free.HeldFor(func(level float64) bool { return level >= float64(load.HostRecoveredPercent) }),
	}
}
