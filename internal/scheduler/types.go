package scheduler

import (
	"time"

	"github.com/andreasisaak/heavy/internal/lists"
)

type Status int

const (
	Waiting Status = iota
	Running
	Paused
)

type PauseReason string

const (
	NotPaused       PauseReason = ""
	PausedForMemory PauseReason = "memory"
	PausedByUser    PauseReason = "user"
)

type Run struct {
	ID             string
	Checkout       string
	Status         Status
	Order          float64
	Arrived        time.Time
	Started        time.Time
	Predicted      bool
	PredictedBytes int64
	PeakBytes      int64
	Exclusive      bool
	Restart        bool
	PausedReason   PauseReason
	PausedAt       time.Time
}

type State struct {
	Runs        []Run
	LastResume  time.Time
	LastRestart time.Time
}

type Measurements struct {
	Cores             int
	Load1             float64
	VMMeasured        bool
	VMAvailableBytes  int64
	HostFreePercent   int
	HostMemoryBytes   int64
	SwapOutBytesPer2s int64
	PressureFor       time.Duration
	RecoveredFor      time.Duration
	OtherActive       int
}

type Config struct {
	Load         lists.Load
	PressureHold time.Duration
	RecoveryHold time.Duration
	RestartAfter time.Duration
	BackfillFor  time.Duration
}

func DefaultConfig(load lists.Load) Config {
	return Config{Load: load, PressureHold: 10 * time.Second, RecoveryHold: 30 * time.Second, RestartAfter: 60 * time.Second,
		BackfillFor: 15 * time.Minute}
}

type Kind string

const (
	Start     Kind = "start"
	Pause     Kind = "pause"
	Resume    Kind = "resume"
	Terminate Kind = "terminate"
	Requeue   Kind = "requeue"
)

type Action struct {
	Kind   Kind
	ID     string
	Cores  int
	Reason PauseReason
	Order  float64
}
