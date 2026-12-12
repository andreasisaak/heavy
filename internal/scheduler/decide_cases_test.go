package scheduler_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/andreasisaak/heavy/internal/lists"
	"github.com/andreasisaak/heavy/internal/scheduler"
)

const gibibyte = int64(1) << 30

var now = time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)

func ago(seconds int) time.Time { return now.Add(-time.Duration(seconds) * time.Second) }

func seconds(count int) time.Duration { return time.Duration(count) * time.Second }

func running(id, checkout string, order float64, startedSecondsAgo int) scheduler.Run {
	return scheduler.Run{ID: id, Checkout: checkout, Status: scheduler.Running, Order: order,
		Arrived: ago(startedSecondsAgo + 5), Started: ago(startedSecondsAgo)}
}

func waiting(id, checkout string, order float64, predictedBytes int64) scheduler.Run {
	return scheduler.Run{ID: id, Checkout: checkout, Status: scheduler.Waiting, Order: order, Arrived: ago(100 - int(order)),
		Predicted: predictedBytes > 0, PredictedBytes: predictedBytes}
}

func paused(id, checkout string, order float64, startedSecondsAgo, pausedSecondsAgo int, reason scheduler.PauseReason) scheduler.Run {
	run := running(id, checkout, order, startedSecondsAgo)
	run.Status = scheduler.Paused
	run.PausedReason = reason
	run.PausedAt = ago(pausedSecondsAgo)
	return run
}

func with(run scheduler.Run, change func(*scheduler.Run)) scheduler.Run {
	change(&run)
	return run
}

func exclusive(run scheduler.Run) scheduler.Run {
	return with(run, func(r *scheduler.Run) { r.Exclusive = true })
}

func restart(run scheduler.Run) scheduler.Run {
	return with(run, func(r *scheduler.Run) { r.Restart = true })
}

func neutral(change ...func(*scheduler.Measurements)) scheduler.Measurements {
	m := scheduler.Measurements{Cores: 18, Load1: 0, VMMeasured: true, VMAvailableBytes: 10 * gibibyte,
		HostFreePercent: 50, HostMemoryBytes: 48 * gibibyte}
	for _, apply := range change {
		apply(&m)
	}
	return m
}

func vm(bytes int64) func(*scheduler.Measurements) {
	return func(m *scheduler.Measurements) { m.VMAvailableBytes = bytes }
}
func load(value float64) func(*scheduler.Measurements) {
	return func(m *scheduler.Measurements) { m.Load1 = value }
}
func host(percent int) func(*scheduler.Measurements) {
	return func(m *scheduler.Measurements) { m.HostFreePercent = percent }
}
func swap(bytes int64) func(*scheduler.Measurements) {
	return func(m *scheduler.Measurements) { m.SwapOutBytesPer2s = bytes }
}
func pressure(duration time.Duration) func(*scheduler.Measurements) {
	return func(m *scheduler.Measurements) { m.PressureFor = duration }
}
func recovered(duration time.Duration) func(*scheduler.Measurements) {
	return func(m *scheduler.Measurements) { m.RecoveredFor = duration }
}

func config(change ...func(*scheduler.Config)) scheduler.Config {
	cfg := scheduler.DefaultConfig(lists.DefaultLoad())
	for _, apply := range change {
		apply(&cfg)
	}
	return cfg
}

var decideCases = []struct {
	name  string
	state scheduler.State
	m     scheduler.Measurements
	cfg   scheduler.Config
	want  []scheduler.Action
}{
	{"queue empty", scheduler.State{}, neutral(), config(), nil},
	{"lone waiting run starts with all cores",
		scheduler.State{Runs: []scheduler.Run{waiting("A", "c1", 1, 3*gibibyte)}}, neutral(), config(),
		[]scheduler.Action{{Kind: scheduler.Start, ID: "A", Cores: 18}}},
	{"same checkout waits",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c1", 2, gibibyte)}}, neutral(), config(), nil},
	{"second checkout starts with cores minus load",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c2", 2, 3*gibibyte)}},
		neutral(vm(6*gibibyte), load(6.8)), config(),
		[]scheduler.Action{{Kind: scheduler.Start, ID: "B", Cores: 11}}},
	{"reserve not kept",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c2", 2, 3*gibibyte)}},
		neutral(vm(4*gibibyte+gibibyte/2), load(6.8)), config(), nil},
	{"unknown prediction waits for an idle queue",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c2", 2, 0)}}, neutral(), config(), nil},
	{"unknown prediction starts alone",
		scheduler.State{Runs: []scheduler.Run{waiting("B", "c2", 1, 0)}}, neutral(), config(),
		[]scheduler.Action{{Kind: scheduler.Start, ID: "B", Cores: 18}}},
	{"active exclusive run blocks",
		scheduler.State{Runs: []scheduler.Run{exclusive(running("A", "c1", 1, 60)), waiting("B", "c2", 2, gibibyte)}}, neutral(), config(), nil},
	{"waiting exclusive run needs an idle queue",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), exclusive(waiting("B", "c2", 2, gibibyte))}}, neutral(), config(), nil},
	{"max parallel reached",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 90), running("B", "c2", 2, 60), running("C", "c3", 3, 30), waiting("D", "c4", 4, gibibyte)}},
		neutral(), config(), nil},
	{"waiting run skips a busy checkout",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 0, 60), waiting("B", "c1", 1, gibibyte), waiting("C", "c2", 2, gibibyte)}},
		neutral(vm(8 * gibibyte)), config(),
		[]scheduler.Action{{Kind: scheduler.Start, ID: "C", Cores: 18}}},
	{"later run passes a blocked one that waits less than 15 minutes",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 0, 60), waiting("B", "c2", 1, 8*gibibyte), waiting("C", "c3", 2, gibibyte)}},
		neutral(vm(6 * gibibyte)), config(),
		[]scheduler.Action{{Kind: scheduler.Start, ID: "C", Cores: 18}}},
	{"later run does not pass a blocked one that waits 15 minutes",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 0, 60),
			with(waiting("B", "c2", 1, 8*gibibyte), func(r *scheduler.Run) { r.Arrived = ago(15 * 60) }), waiting("C", "c3", 2, gibibyte)}},
		neutral(vm(6 * gibibyte)), config(), nil},
	{"later run passes a run without prediction",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 0, 60), waiting("B", "c2", 1, 0), waiting("C", "c3", 2, gibibyte)}},
		neutral(), config(),
		[]scheduler.Action{{Kind: scheduler.Start, ID: "C", Cores: 18}}},
	{"load per core too high",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c2", 2, gibibyte)}},
		neutral(load(0.85 * 18)), config(), nil},
	{"swap out too high",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c2", 2, gibibyte)}},
		neutral(swap(5 << 20)), config(), nil},
	{"host memory too low",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c2", 2, gibibyte)}},
		neutral(host(15)), config(), nil},
	{"pressure pauses the youngest run",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), running("B", "c2", 2, 0)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(10))), config(),
		[]scheduler.Action{{Kind: scheduler.Pause, ID: "B", Reason: scheduler.PausedForMemory}}},
	{"pressure too short",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), running("B", "c2", 2, 0)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(8))), config(), nil},
	{"lone run is never paused",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(60))), config(), nil},
	{"recovery resumes the paused run",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), paused("B", "c2", 2, 200, 100, scheduler.PausedForMemory)}},
		neutral(vm(26*gibibyte/10), host(25), recovered(seconds(30))), config(),
		[]scheduler.Action{{Kind: scheduler.Resume, ID: "B"}}},
	{"recovery too short",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), paused("B", "c2", 2, 200, 100, scheduler.PausedForMemory)}},
		neutral(vm(26*gibibyte/10), host(25), recovered(seconds(20))), config(), nil},
	{"user pause is never resumed",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), paused("B", "c2", 2, 200, 100, scheduler.PausedByUser)}},
		neutral(vm(26*gibibyte/10), host(25), recovered(seconds(30))), config(), nil},
	{"restart ends the paused run with restart",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), restart(paused("B", "c2", 2, 200, 60, scheduler.PausedForMemory))}},
		neutral(vm(12*gibibyte/10), pressure(seconds(90))), config(),
		[]scheduler.Action{{Kind: scheduler.Terminate, ID: "B"}, {Kind: scheduler.Requeue, ID: "B", Order: 1}}},
	{"restart ends a running run with restart",
		scheduler.State{Runs: []scheduler.Run{restart(running("A", "c1", 1, 300)), paused("B", "c2", 2, 200, 60, scheduler.PausedForMemory)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(90))), config(),
		[]scheduler.Action{{Kind: scheduler.Terminate, ID: "A"}, {Kind: scheduler.Requeue, ID: "A", Order: 0}}},
	{"no run with restart",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), paused("B", "c2", 2, 200, 60, scheduler.PausedForMemory)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(90))), config(), nil},
	{"paused run blocks admission",
		scheduler.State{Runs: []scheduler.Run{paused("B", "c2", 2, 200, 100, scheduler.PausedForMemory), waiting("C", "c3", 3, gibibyte)}},
		neutral(vm(3*gibibyte), recovered(seconds(10))), config(), nil},
	{"second pause after the spacing",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), running("B", "c2", 2, 200), paused("C", "c3", 3, 100, 10, scheduler.PausedForMemory)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(30))), config(),
		[]scheduler.Action{{Kind: scheduler.Pause, ID: "B", Reason: scheduler.PausedForMemory}}},
	{"resume the last paused run first",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 400), paused("C", "c3", 3, 200, 100, scheduler.PausedForMemory), paused("B", "c2", 2, 300, 50, scheduler.PausedForMemory)}},
		neutral(vm(26*gibibyte/10), host(25), recovered(seconds(30))), config(),
		[]scheduler.Action{{Kind: scheduler.Resume, ID: "B"}}},
	{"cores never below one",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c2", 2, gibibyte)}},
		neutral(load(17.5)), config(func(c *scheduler.Config) { c.Load.LoadPerCore = 1000 }),
		[]scheduler.Action{{Kind: scheduler.Start, ID: "B", Cores: 1}}},
	{"host memory stands in for the VM",
		scheduler.State{Runs: []scheduler.Run{waiting("A", "c1", 1, 3*gibibyte)}},
		neutral(func(m *scheduler.Measurements) { m.VMMeasured = false; m.VMAvailableBytes = 0 }, host(30)), config(),
		[]scheduler.Action{{Kind: scheduler.Start, ID: "A", Cores: 18}}},
	{"requeue goes ahead of the waiting runs",
		scheduler.State{Runs: []scheduler.Run{restart(running("A", "c1", 1, 300)), paused("B", "c2", 2, 200, 60, scheduler.PausedForMemory),
			waiting("W5", "c3", 5, gibibyte), waiting("W7", "c4", 7, gibibyte)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(90))), config(),
		[]scheduler.Action{{Kind: scheduler.Terminate, ID: "A"}, {Kind: scheduler.Requeue, ID: "A", Order: 4}}},

	{"second pause too soon",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), running("B", "c2", 2, 200), paused("C", "c3", 3, 100, 4, scheduler.PausedForMemory)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(30))), config(), nil},
	{"no second restart within the hold",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), restart(paused("B", "c2", 2, 200, 90, scheduler.PausedForMemory))}, LastRestart: ago(30)},
		neutral(vm(12*gibibyte/10), pressure(seconds(90))), config(), nil},
	{"restart again after the hold",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), restart(paused("B", "c2", 2, 200, 90, scheduler.PausedForMemory))}, LastRestart: ago(60)},
		neutral(vm(12*gibibyte/10), pressure(seconds(90))), config(),
		[]scheduler.Action{{Kind: scheduler.Terminate, ID: "B"}, {Kind: scheduler.Requeue, ID: "B", Order: 1}}},
	{"resume too soon after the last resume",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), paused("B", "c2", 2, 200, 100, scheduler.PausedForMemory)}, LastResume: ago(10)},
		neutral(vm(26*gibibyte/10), host(25), recovered(seconds(60))), config(), nil},
	{"pressure blocks admission",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 60), waiting("B", "c2", 2, gibibyte)}},
		neutral(pressure(seconds(10))), config(), nil},
	{"no restart when pressure did not hold throughout",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), restart(paused("B", "c2", 2, 200, 60, scheduler.PausedForMemory))}},
		neutral(vm(12*gibibyte/10), pressure(seconds(20))), config(), nil},
	{"restart when pressure held throughout",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), restart(paused("B", "c2", 2, 200, 60, scheduler.PausedForMemory))}},
		neutral(vm(12*gibibyte/10), pressure(seconds(60))), config(),
		[]scheduler.Action{{Kind: scheduler.Terminate, ID: "B"}, {Kind: scheduler.Requeue, ID: "B", Order: 1}}},
	{"user paused run is never restarted",
		scheduler.State{Runs: []scheduler.Run{running("A", "c1", 1, 300), restart(paused("B", "c2", 2, 200, 90, scheduler.PausedByUser)),
			paused("C", "c3", 3, 150, 60, scheduler.PausedForMemory)}},
		neutral(vm(12*gibibyte/10), pressure(seconds(90))), config(), nil},
}

func TestDecide(t *testing.T) {
	for _, c := range decideCases {
		t.Run(c.name, func(t *testing.T) {
			got := scheduler.Decide(c.state, c.m, c.cfg, now)
			if len(c.want) == 0 {
				if len(got) != 0 {
					t.Errorf("Decide() = %#v, want no actions", got)
				}
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("Decide() = %#v\nwant       %#v", got, c.want)
			}
		})
	}
}

func TestDecideRejectsMeasurementsWithoutCores(t *testing.T) {
	defer func() {
		got := recover()
		want := "scheduler: measurements with 0 cores"
		if got != want {
			t.Errorf("recovered %#v, want %#v", got, want)
		}
	}()
	scheduler.Decide(scheduler.State{}, neutral(func(m *scheduler.Measurements) { m.Cores = 0 }), config(), now)
}
