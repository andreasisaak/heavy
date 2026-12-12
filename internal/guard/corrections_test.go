package guard_test

import (
	"testing"

	"github.com/andreasisaak/heavy/internal/shell"
)

func TestSyntaxTreePlacesHeavyWhereTheScannerCouldNot(t *testing.T) {
	_, worktree := listed(t)
	for _, current := range []struct{ command, expected string }{
		{"make ci && (cd /tmp && ls)", queued(fakeHeavy + " make ci && (cd /tmp && ls)")},
		{"make ci; case $x in a) echo;; esac", queued(fakeHeavy + " make ci; case $x in a) echo;; esac")},
		{"time make ci", queued("time " + fakeHeavy + " make ci")},
		{"make ci $(make test)", queued(fakeHeavy + " " + wholeShell + " " + shell.Quote("make ci $(make test)"))},
		{"cat <(make ci)", queued(fakeHeavy + " " + wholeShell + " " + shell.Quote("cat <(make ci)"))},
	} {
		t.Run(current.command, func(t *testing.T) {
			check(t, "updated input", updated(guardOf(t, current.command, worktree, false)), rewritten(current.expected))
		})
	}
}

func TestBackgroundFormOfAWholeCallIsDenied(t *testing.T) {
	_, worktree := listed(t)

	got := guardOf(t, "(make ci) > /tmp/ci.log", worktree, true)

	check(t, "answer", got, denial(conflictReason("`make ci`", "stdout goes to a file", "make ci")))
}

func TestAgentSessionCallingHeavyBehindAWrapperNamesTheAgent(t *testing.T) {
	got := updated(newWorld(t).run(t, agentSession("nice -n 5 heavy make ci", temporaryDirectory(t), true)))

	check(t, "updated input", got, rewritten("nice -n 5 heavy --agent test-author make ci"))
}
