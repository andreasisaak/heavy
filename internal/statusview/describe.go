package statusview

import (
	"fmt"
	"math"
	"time"

	"github.com/andreasisaak/heavy/internal/protocol"
)

const describedWidth = 60

var open = map[string]bool{"waiting": true, "running": true, "paused": true}

func Own(runs []protocol.RunStatus, session string) []protocol.RunStatus {
	var own []protocol.RunStatus
	for _, run := range runs {
		if open[run.State] && run.Session == session {
			own = append(own, run)
		}
	}
	return own
}

func Describe(run protocol.RunStatus, now time.Time) string {
	command := run.Command
	if characters := []rune(command); len(characters) > describedWidth {
		command = string(characters[:describedWidth-1]) + "…"
	}
	switch run.State {
	case "waiting":
		return fmt.Sprintf("`%s` waits at position %d for %d min", command, run.Position, Minutes(run, now))
	case "paused":
		return fmt.Sprintf("`%s` is paused, started %d min ago", command, Minutes(run, now))
	}
	return fmt.Sprintf("`%s` runs for %d min", command, Minutes(run, now))
}

func Minutes(run protocol.RunStatus, now time.Time) int {
	return int(math.Floor(now.Sub(time.Unix(run.Since, 0)).Seconds() / 60))
}
