package scheduler

import (
	"math"
	"sort"
	"time"
)

func admit(state State, m Measurements, cfg Config, now time.Time) (Action, bool) {
	var active, waiting []Run
	checkouts := map[string]bool{}
	for _, run := range state.Runs {
		switch run.Status {
		case Waiting:
			waiting = append(waiting, run)
		default:
			active = append(active, run)
			checkouts[run.Checkout] = true
		}
	}
	if len(active) >= cfg.Load.ParallelLimit() {
		return Action{}, false
	}
	for _, run := range active {
		if run.Exclusive || pausedForMemory(run) {
			return Action{}, false
		}
	}
	sort.SliceStable(waiting, func(left, right int) bool {
		if waiting[left].Order != waiting[right].Order {
			return waiting[left].Order < waiting[right].Order
		}
		return waiting[left].Arrived.Before(waiting[right].Arrived)
	})
	for _, run := range waiting {
		if checkouts[run.Checkout] {
			continue
		}
		if fits(run, active, m, cfg) {
			return Action{Kind: Start, ID: run.ID, Cores: cores(aloneOnTheMachine(active, m), m)}, true
		}
		if keepsTheRunsBehindWaiting(run, cfg, now) {
			return Action{}, false
		}
	}
	return Action{}, false
}

func keepsTheRunsBehindWaiting(run Run, cfg Config, now time.Time) bool {
	return now.Sub(run.Arrived) >= cfg.BackfillFor
}

func fits(run Run, active []Run, m Measurements, cfg Config) bool {
	return len(shortfalls(run, active, m, cfg)) == 0
}

func aloneOnTheMachine(active []Run, m Measurements) bool {
	return len(active) == 0 && m.OtherActive == 0
}

func expectedPeak(run Run, cfg Config) (bytes int64, known bool) {
	if run.Predicted {
		return run.PredictedBytes, true
	}
	return cfg.Load.UnpredictedPeakBytes, cfg.Load.UnpredictedPeakBytes > 0
}

func claimed(active []Run, cfg Config) int64 {
	var total int64
	for _, run := range active {
		if !run.Predicted {
			total += max(0, cfg.Load.UnpredictedPeakBytes-run.PeakBytes)
		}
	}
	return total
}

func available(m Measurements) int64 {
	if m.VMMeasured {
		return m.VMAvailableBytes
	}
	return m.HostMemoryBytes * int64(m.HostFreePercent) / 100
}

func cores(alone bool, m Measurements) int {
	if alone {
		return m.Cores
	}
	return max(1, int(math.Floor(float64(m.Cores)-m.Load1)))
}
