package guard_test

import (
	"fmt"
	"testing"
)

func TestARewrittenCallGetsTheLongestBackgroundTimeLimit(t *testing.T) {
	_, worktree := listed(t)
	for _, timeout := range []int{0, 600000, 1800000} {
		input := bash("make ci", worktree, true)
		input.ToolInput.Timeout = timeout

		got := updated(newWorld(t).run(t, input))

		check(t, fmt.Sprintf("updated input of a call with timeout %d", timeout), got, rewritten(fakeHeavy+" make ci"))
	}
}
