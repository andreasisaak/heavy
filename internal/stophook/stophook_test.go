package stophook_test

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/andreasisaak/heavy/internal/protocol"
)

func TestFirstStopOfAWaitingHeavyRunIsDeniedWithItsCost(t *testing.T) {
	f := newFixture(t)

	got := f.stop(t, f.input(t, "task_id", queuedTask), []protocol.RunStatus{own("waiting")}, now)

	expect(t, "first stop", got, denial(t, "Task "+queuedTask+" is a heavy run of this session: `make ci` waits at position 2 for 5 min. "+
		"Stopping it gives up its place in the queue, and a new start waits at the end. "+advice))
}

func TestFirstStopOfARunningHeavyRunNamesTheLostWork(t *testing.T) {
	f := newFixture(t)

	got := f.stop(t, f.input(t, "shell_id", queuedTask), []protocol.RunStatus{own("running")}, now)

	expect(t, "first stop", got, denial(t, "Task "+queuedTask+" is a heavy run of this session: `make ci` runs for 5 min. "+
		"Stopping it throws away the minutes it has run and makes room for the next run. "+advice))
}

func TestSecondStopWithinTenMinutesPassesAndTheThirdMeetsTheBumpAgain(t *testing.T) {
	f := newFixture(t)
	queue := []protocol.RunStatus{own("waiting")}
	input := f.input(t, "task_id", queuedTask)
	f.stop(t, input, queue, now)

	got := []string{f.stop(t, input, queue, now.Add(120*time.Second)), f.stop(t, input, queue, now.Add(180*time.Second))}

	want := []string{"", denial(t, "Task "+queuedTask+" is a heavy run of this session: `make ci` waits at position 2 for 8 min. "+
		"Stopping it gives up its place in the queue, and a new start waits at the end. "+advice)}
	expect(t, "second stop", got[0], want[0])
	expect(t, "third stop", got[1], want[1])
}

func TestStopRepeatedAfterTenMinutesMeetsTheBumpAgain(t *testing.T) {
	f := newFixture(t)
	queue := []protocol.RunStatus{own("waiting")}
	input := f.input(t, "task_id", queuedTask)
	f.stop(t, input, queue, now)

	got := f.stop(t, input, queue, now.Add(601*time.Second))

	expect(t, "stop after 601 s", got, denial(t, "Task "+queuedTask+" is a heavy run of this session: `make ci` waits at position 2 for 15 min. "+
		"Stopping it gives up its place in the queue, and a new start waits at the end. "+advice))
}

func TestStopPassesForOtherTasksAndEndedRuns(t *testing.T) {
	foreign := own("running")
	foreign.Session = "4403ca6f-other"
	cases := []struct {
		name       string
		task       string
		queue      []protocol.RunStatus
		queueCalls int
	}{
		{"task the guard did not queue", otherTask, []protocol.RunStatus{own("waiting")}, 0},
		{"queued task whose run ended", queuedTask, nil, 1},
		{"task missing from the transcript", "bunknown1", []protocol.RunStatus{own("running")}, 0},
		{"queued task whose run finished", queuedTask, []protocol.RunStatus{{State: "finished", Command: "make ci", Session: session}}, 1},
		{"only another session runs", queuedTask, []protocol.RunStatus{foreign}, 1},
	}
	for _, current := range cases {
		t.Run(current.name, func(t *testing.T) {
			f := newFixture(t)

			got := f.stop(t, f.input(t, "task_id", current.task), current.queue, now)

			expect(t, "stop", got, "")
			if f.queueCalls != current.queueCalls {
				t.Fatalf("the hook asked for the queue %d times, want %d", f.queueCalls, current.queueCalls)
			}
		})
	}
}

func TestStopWithoutATranscriptIsDeniedWithItsPath(t *testing.T) {
	f := newFixture(t)
	f.transcript = filepath.Join(f.directory, "missing.jsonl")

	got := f.stop(t, f.input(t, "task_id", queuedTask), []protocol.RunStatus{own("waiting")}, now)

	expect(t, "stop", got, denial(t, "heavy: found no transcript at "+f.transcript))
}

func TestStopOfATaskIdThatIsNoPlainIdIsDenied(t *testing.T) {
	f := newFixture(t)

	got := f.stop(t, f.input(t, "task_id", "../x"), []protocol.RunStatus{own("waiting")}, now)

	expect(t, "stop", got, denial(t, "heavy: task id ../x is not a plain id"))
	if f.queueCalls != 0 {
		t.Fatalf("the hook asked for the queue %d times, want 0", f.queueCalls)
	}
}

func TestStopWithoutATaskIdIsDenied(t *testing.T) {
	f := newFixture(t)

	got := f.stop(t, f.input(t, "name", queuedTask), nil, now)

	expect(t, "stop", got, denial(t, `heavy: expected task_id or shell_id in the input of TaskStop, got {"name":"bq7heavy1"}`))
}

func TestFirstStopOfAPausedHeavyRunNamesTheLostWork(t *testing.T) {
	f := newFixture(t)

	got := f.stop(t, f.input(t, "task_id", queuedTask), []protocol.RunStatus{own("paused")}, now)

	expect(t, "first stop", got, denial(t, "Task "+queuedTask+" is a heavy run of this session: `make ci` is paused, started 5 min ago. "+
		"Stopping it throws away the minutes it has run and makes room for the next run. "+advice))
}

func TestLongCommandIsCutToSixtyCharactersInTheDenial(t *testing.T) {
	f := newFixture(t)
	run := own("running")
	run.Command = "make ci && " + strings.Repeat("ü", 60)
	waiting := own("waiting")
	waiting.Since = now.Unix() - 61

	got := f.stop(t, f.input(t, "task_id", queuedTask), []protocol.RunStatus{run, waiting}, now)

	want := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"Task ` + queuedTask +
		" is a heavy run of this session: `make ci && " + strings.Repeat("ü", 48) + "…` runs for 5 min; `make ci` waits at position 2 for 1 min. " +
		"Stopping it throws away the minutes it has run and makes room for the next run. " + advice + `"}}` + "\n"
	expect(t, "stop", got, want)
}
