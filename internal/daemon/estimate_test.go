package daemon_test

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func (s *loadScene) estimated(t *testing.T, bytes string) {
	t.Helper()
	write(t, s.configuration, `{`+strings.Replace(neutralLoad, `"load": {`, `"load": {"unpredicted_peak_bytes": `+bytes+`, `, 1)+`}`)
	s.pass(t, 1)
}

func TestRunsWithoutHistoryStartBesideEachOtherOnTheEstimate(t *testing.T) {
	scene := startLoadDaemon(t, plenty)
	scene.estimated(t, "3221225472")

	first := scene.start(t, repository(t), "sleep", "300.11")
	scene.step(t, 3, "start of the first run", func() bool { return first.has(startedLine + `sleep 300.11\n`) })
	second := scene.start(t, repository(t), "sleep", "300.12")
	scene.step(t, 3, "start of the second run beside the first", func() bool { return second.has(startedLine + `sleep 300.12\n`) })
	third := scene.start(t, repository(t), "sleep", "300.13")
	scene.pass(t, 3)

	if third.has(startedLine) {
		t.Fatalf("the third run printed %q, want it waiting: 8 GiB hold two estimates of 3 GiB, not three", third.output())
	}
	output, err := exec.Command(scene.binary, "--status").Output()
	want := regexp.MustCompile(`^running    \S+  sleep 300\.11  \S+  0\.0 GiB \(est\. 3\.0 GiB\)  since \d{2}:\d{2}\n` +
		`running    \S+  sleep 300\.12  \S+  0\.0 GiB \(est\. 3\.0 GiB\)  since \d{2}:\d{2}\n` +
		`waiting 1  \S+  sleep 300\.13  \S+  ~3\.0 GiB est\.           since \d{2}:\d{2}\n` +
		`  reason: memory: needs 3\.0 GiB \(estimate\) and 0\.0 GiB reserve, 2\.0 GiB are free: 8\.0 GiB less 6\.0 GiB the running runs without history may still take\n$`)
	if err != nil || !want.Match(output) {
		t.Fatalf("heavy --status = %q, %v; want two running runs and a waiting one, each with the estimate, and the memory that keeps the third", output, err)
	}

	scene.end(t, first)
	scene.step(t, 4, "start of the third run after the first ended", func() bool { return third.has(startedLine + `sleep 300.13\n`) })
}

func TestWithoutTheEstimateARunWithoutHistoryWaitsForAnIdleQueue(t *testing.T) {
	scene := startLoadDaemon(t, plenty)

	first := scene.start(t, repository(t), "sleep", "300.21")
	scene.step(t, 3, "start of the first run", func() bool { return first.has(startedLine + `sleep 300.21\n`) })
	second := scene.start(t, repository(t), "sleep", "300.22")
	scene.step(t, 3, "the second run in the queue", func() bool { return second.has("heavy: waiting since ") })
	scene.pass(t, 3)

	output, err := exec.Command(scene.binary, "--status").Output()
	if second.has(startedLine) || err != nil || !strings.Contains(string(output), "  ~?  ") || strings.Contains(string(output), "est.") {
		t.Fatalf("the second run printed %q and heavy --status %q, %v; want it waiting with ~? and no estimate", second.output(), output, err)
	}
}
