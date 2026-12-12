package statusview

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/andreasisaak/heavy/internal/protocol"
)

const commandWidth = 60

func Text(runs []protocol.RunStatus, home string, estimate int64) string {
	var lines strings.Builder
	active := false
	for _, run := range runs {
		active = active || run.State != "finished"
	}
	if !active {
		lines.WriteString("heavy: no heavy run is active\n")
	}
	var rows [][]string
	for _, run := range runs {
		rows = append(rows, []string{state(run), run.ID, cut(run.Command), homeRelative(run.Directory, home), memory(run, estimate), moment(run)})
	}
	for index, line := range strings.SplitAfter(align(rows), "\n") {
		lines.WriteString(line)
		if index < len(runs) && runs[index].Waits != "" {
			lines.WriteString("  reason: " + runs[index].Waits + "\n")
		}
	}
	return lines.String()
}

func state(run protocol.RunStatus) string {
	switch run.State {
	case "waiting":
		return fmt.Sprintf("waiting %d", run.Position)
	case "paused":
		return "paused " + run.PausedReason
	case "finished":
		if run.ExitStatus == 0 {
			return "passed"
		}
		return fmt.Sprintf("failed %d", run.ExitStatus)
	}
	return run.State
}

func cut(command string) string {
	if utf8.RuneCountInString(command) <= commandWidth {
		return command
	}
	return string([]rune(command)[:commandWidth-1]) + "…"
}

func homeRelative(directory, home string) string {
	if strings.HasPrefix(directory, home+"/") {
		return "~" + strings.TrimPrefix(directory, home)
	}
	return directory
}

func memory(run protocol.RunStatus, estimate int64) string {
	unknown := run.PredictedBytes == 0
	switch {
	case run.State == "finished":
		return "-"
	case run.State == "waiting" && unknown && estimate > 0:
		return "~" + gibibytes(estimate) + " est."
	case run.State == "waiting" && unknown:
		return "~?"
	case run.State == "waiting":
		return "~" + gibibytes(run.PredictedBytes)
	case unknown && estimate > 0:
		return gibibytes(run.RSSBytes) + " (est. " + gibibytes(estimate) + ")"
	}
	return gibibytes(run.RSSBytes)
}

func gibibytes(bytes int64) string {
	return fmt.Sprintf("%.1f GiB", float64(bytes)/(1<<30))
}

func moment(run protocol.RunStatus) string {
	if run.State == "finished" {
		return "ended " + time.Unix(run.Ended, 0).Format("15:04")
	}
	return "since " + time.Unix(run.Since, 0).Format("15:04")
}

func align(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}
	widths := make([]int, len(rows[0]))
	for _, row := range rows {
		for index, cell := range row {
			widths[index] = max(widths[index], utf8.RuneCountInString(cell))
		}
	}
	var lines strings.Builder
	for _, row := range rows {
		for index, cell := range row {
			lines.WriteString(cell)
			if index < len(row)-1 {
				lines.WriteString(strings.Repeat(" ", widths[index]-utf8.RuneCountInString(cell)+2))
			}
		}
		lines.WriteString("\n")
	}
	return lines.String()
}
