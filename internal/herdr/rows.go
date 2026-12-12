package herdr

import (
	"fmt"
	"strconv"

	"github.com/andreasisaak/heavy/internal/protocol"
)

// herdr takes no other separator than the underscore in token names.
var tokenNames = []string{"heavy", "heavy_2", "heavy_3"}

type row struct {
	value string
	ttl   int64
}

func rowsOf(runs []protocol.RunStatus, now int64) ([]row, error) {
	openLabels := map[string]bool{}
	for _, run := range runs {
		if run.State != "finished" {
			openLabels[run.Label] = true
		}
	}
	var open, ended []row
	for _, run := range runs {
		if run.State == "finished" && openLabels[run.Label] {
			continue
		}
		current, err := rowOf(run, now)
		if err != nil {
			return nil, err
		}
		if run.State == "finished" {
			ended = append(ended, current)
		} else {
			open = append(open, current)
		}
	}
	return append(open, ended...), nil
}

func rowOf(run protocol.RunStatus, now int64) (row, error) {
	name := run.Label
	if run.Agent != "" {
		name += " ↳ " + run.Agent
	}
	switch run.State {
	case "running":
		return row{value: "▶ " + minutes(now-run.Since) + " · " + name}, nil
	case "paused":
		return row{value: "⏸ " + minutes(now-run.Since) + " · " + name}, nil
	case "waiting":
		return row{value: fmt.Sprintf("⧗ %s · #%d · %s", minutes(now-run.Since), run.Position, name)}, nil
	case "finished":
		symbol := "✓"
		if run.ExitStatus != 0 {
			symbol = "✗"
		}
		return row{value: symbol + " " + minutes(run.Ended-run.Since) + " · " + name, ttl: max((run.Expires-now)*1000, 1000)}, nil
	}
	return row{}, fmt.Errorf("heavy: run %s has the state %s, expected waiting, running, paused or finished", run.ID, run.State)
}

func minutes(seconds int64) string {
	switch {
	case seconds < 60:
		return "<1m"
	case seconds < 3600:
		return strconv.FormatInt(seconds/60, 10) + "m"
	}
	return fmt.Sprintf("%dh%02dm", seconds/3600, seconds%3600/60)
}

func fitted(rows []row) []row {
	if len(rows) <= len(tokenNames) {
		return rows
	}
	kept := len(tokenNames) - 1
	more := row{value: fmt.Sprintf("+%d more", len(rows)-kept)}
	for _, hidden := range rows[kept:] {
		if hidden.ttl == 0 {
			more.ttl = 0
			break
		}
		more.ttl = max(more.ttl, hidden.ttl)
	}
	return append(rows[:kept:kept], more)
}

// herdr takes one --ttl-ms per report-metadata call, and `herdr agent list` shows no expiry, so a row that expires
// is reported on every refresh.
func reports(rows []row, current map[string]string) [][]string {
	var plain []string
	var expiring [][]string
	for index, name := range tokenNames {
		var wanted row
		if index < len(rows) {
			wanted = rows[index]
		}
		switch {
		case wanted.ttl == 0 && wanted.value == current[name]:
		case wanted.value == "":
			plain = append(plain, "--clear-token", name)
		case wanted.ttl == 0:
			plain = append(plain, "--token", name+"="+wanted.value)
		default:
			expiring = append(expiring, []string{"--token", name + "=" + wanted.value, "--ttl-ms", strconv.FormatInt(wanted.ttl, 10)})
		}
	}
	if len(plain) == 0 {
		return expiring
	}
	return append([][]string{plain}, expiring...)
}
