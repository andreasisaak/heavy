package herdr_test

import (
	"bytes"
	"path/filepath"
	"testing"
	"time"

	"github.com/andreasisaak/heavy/internal/herdr"
	"github.com/andreasisaak/heavy/internal/protocol"
)

func refreshed(t *testing.T, runs []protocol.RunStatus, agents []agent) ([][]string, string) {
	t.Helper()
	fake := newHerdr(t, agents, "")
	var stdout bytes.Buffer
	if err := herdr.Refresh(dependencies(t, fake, runs), &stdout); err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	return fake.recorded(t), stdout.String()
}

func dependencies(t *testing.T, fake fakeHerdr, runs []protocol.RunStatus) herdr.RefreshDependencies {
	return herdr.RefreshDependencies{
		Herdr: fake.path,
		Runs:  func() ([]protocol.RunStatus, error) { return runs, nil },
		Now:   func() time.Time { return time.Unix(now, 0) },
		Lock:  filepath.Join(t.TempDir(), "herdr-refresh.lock"),
		Event: "startup",
	}
}

func TestRunningAndQueuedRunsShowWithSymbolAndMinutesOnTheAgentsOfTheirCheckout(t *testing.T) {
	root := checkouts(t, "main", "main-feature", "other")
	main, feature, other := filepath.Join(root, "main"), filepath.Join(root, "main-feature"), filepath.Join(root, "other")
	runs := []protocol.RunStatus{running(365, filepath.Join(feature, "frontend"), "ui-test"), waiting(1, 95, main, "ci")}

	calls, stdout := refreshed(t, runs, []agent{
		agentOf("w1:p1", main, map[string]string{"kind": "claude"}),
		agentOf("w1:p2", feature, map[string]string{}),
		agentOf("w2:p1", root, map[string]string{}),
		agentOf("w1:p3", other, map[string]string{"heavy": "▶ 3m · ci"}),
	})

	check(t, "herdr calls", calls, [][]string{
		agentList,
		report("w1:p1", "--token", "heavy=⧗ 1m · #1 · ci"),
		report("w1:p2", "--token", "heavy=▶ 6m · ui-test"),
		report("w1:p3", "--clear-token", "heavy"),
	})
	check(t, "stdout", stdout, "heavy-queue: event=startup agents=4 reported=3\n")
}

func TestRunStartedInHerdrShowsOnlyOnItsOwnAgent(t *testing.T) {
	root := checkouts(t, "main", "other")
	main, other := filepath.Join(root, "main"), filepath.Join(root, "other")
	runs := []protocol.RunStatus{inPane(running(20, main, "ci"), "w4Q:p1")}

	calls, _ := refreshed(t, runs, []agent{agentOf("w3W:p47", main, nil), agentOf("w3W:p5T", main, nil), agentOf("w4Q:p1", other, nil)})

	check(t, "herdr calls", calls, [][]string{agentList, report("w4Q:p1", "--token", "heavy=▶ <1m · ci")})
}

func TestLongRunShowsHoursAndMinutes(t *testing.T) {
	main := filepath.Join(checkouts(t, "main"), "main")

	calls, _ := refreshed(t, []protocol.RunStatus{running(3_905, main, "ci")}, []agent{agentOf("w1:p1", main, nil)})

	check(t, "herdr calls", calls, [][]string{agentList, report("w1:p1", "--token", "heavy=▶ 1h05m · ci")})
}

func TestFinishedRunShowsItsResultUntilItLeavesTheStatus(t *testing.T) {
	root := checkouts(t, "main", "other")
	main, other := filepath.Join(root, "main"), filepath.Join(root, "other")
	runs := []protocol.RunStatus{finished(5, 30, other, "test-complete", 2), finished(10, 795, main, "ci", 0)}

	calls, _ := refreshed(t, runs, []agent{agentOf("w1:p1", main, nil), agentOf("w1:p2", other, nil)})

	check(t, "herdr calls", calls, [][]string{
		agentList,
		report("w1:p1", "--token", "heavy=✓ 13m · ci", "--ttl-ms", "20000"),
		report("w1:p2", "--token", "heavy=✗ <1m · test-complete", "--ttl-ms", "25000"),
	})
}

func TestActiveRunHidesTheResultOfThePreviousOne(t *testing.T) {
	main := filepath.Join(checkouts(t, "main"), "main")
	runs := []protocol.RunStatus{waiting(1, 5, main, "ci"), finished(10, 795, main, "ci", 2)}

	calls, _ := refreshed(t, runs, []agent{agentOf("w1:p1", main, nil)})

	check(t, "herdr calls", calls, [][]string{agentList, report("w1:p1", "--token", "heavy=⧗ <1m · #1 · ci")})
}

func TestNothingIsReportedWhenEveryTokenIsCurrent(t *testing.T) {
	root := checkouts(t, "main")
	main := filepath.Join(root, "main")

	calls, stdout := refreshed(t, []protocol.RunStatus{waiting(1, 30, main, "ci")}, []agent{
		agentOf("w1:p1", main, map[string]string{"heavy": "⧗ <1m · #1 · ci"}),
		agentOf("w2:p1", root, nil),
	})

	check(t, "herdr calls", calls, [][]string{agentList})
	check(t, "stdout", stdout, "heavy-queue: event=startup agents=2 reported=0\n")
}

func TestRunOfASubagentNamesTheSubagent(t *testing.T) {
	main := filepath.Join(checkouts(t, "main"), "main")
	run := running(365, main, "checkall.sh")
	run.Agent = "test-author"

	calls, _ := refreshed(t, []protocol.RunStatus{run}, []agent{agentOf("w1:p1", main, nil)})

	check(t, "herdr calls", calls, [][]string{agentList, report("w1:p1", "--token", "heavy=▶ 6m · checkall.sh ↳ test-author")})
}

func TestTwoRunsOfAPaneGetARowEach(t *testing.T) {
	main := filepath.Join(checkouts(t, "main"), "main")
	runs := []protocol.RunStatus{inPane(running(365, main, "ci"), "w1:p1"), inPane(waiting(1, 95, main, "test"), "w1:p1")}

	calls, _ := refreshed(t, runs, []agent{agentOf("w1:p1", main, nil)})

	check(t, "herdr calls", calls, [][]string{agentList, report("w1:p1", "--token", "heavy=▶ 6m · ci", "--token", "heavy_2=⧗ 1m · #1 · test")})
}

func TestFourRunsShowTwoRowsAndHowManyMore(t *testing.T) {
	main := filepath.Join(checkouts(t, "main"), "main")
	runs := []protocol.RunStatus{running(365, main, "ci"), paused(240, main, "test"), waiting(1, 95, main, "ui-test"), waiting(2, 30, main, "lint")}

	calls, _ := refreshed(t, runs, []agent{agentOf("w1:p1", main, nil)})

	check(t, "herdr calls", calls, [][]string{
		agentList,
		report("w1:p1", "--token", "heavy=▶ 6m · ci", "--token", "heavy_2=⏸ 4m · test", "--token", "heavy_3=+2 more"),
	})
}

func TestPausedRunShowsThePauseSymbol(t *testing.T) {
	main := filepath.Join(checkouts(t, "main"), "main")

	calls, _ := refreshed(t, []protocol.RunStatus{paused(240, main, "test")}, []agent{agentOf("w1:p1", main, nil)})

	check(t, "herdr calls", calls, [][]string{agentList, report("w1:p1", "--token", "heavy=⏸ 4m · test")})
}

func TestRowsNoLongerNeededAreCleared(t *testing.T) {
	main := filepath.Join(checkouts(t, "main"), "main")

	calls, _ := refreshed(t, []protocol.RunStatus{running(365, main, "ci")}, []agent{
		agentOf("w1:p1", main, map[string]string{"heavy": "▶ 6m · ci", "heavy_2": "⧗ 1m · #1 · test", "heavy_3": "+2 more"}),
	})

	check(t, "herdr calls", calls, [][]string{agentList, report("w1:p1", "--clear-token", "heavy_2", "--clear-token", "heavy_3")})
}

func TestAgentWithoutPaneAndFolderOutsideACheckoutGetNothing(t *testing.T) {
	root := checkouts(t)

	calls, stdout := refreshed(t, []protocol.RunStatus{running(365, filepath.Join(root, "project"), "ci")}, []agent{
		agentOf("", root, nil), agentOf("w1:p1", root, nil),
	})

	check(t, "herdr calls", calls, [][]string{agentList})
	check(t, "stdout", stdout, "heavy-queue: event=startup agents=1 reported=0\n")
}
