package herdr

import (
	"fmt"
	"io"
	"time"

	"github.com/andreasisaak/heavy/internal/protocol"
)

type RefreshDependencies struct {
	Herdr string
	Runs  func() ([]protocol.RunStatus, error)
	Now   func() time.Time
	Lock  string
	Event string
}

func Refresh(deps RefreshDependencies, stdout io.Writer) error {
	unlock, err := lock(deps.Lock)
	if err != nil {
		return err
	}
	defer unlock()
	runs, err := deps.Runs()
	if err != nil {
		return err
	}
	listed, err := agents(deps.Herdr)
	if err != nil {
		return err
	}
	now := deps.Now().Unix()
	total, reported := 0, 0
	for _, entry := range listed {
		if entry.PaneID == "" {
			continue
		}
		total++
		changed, err := update(deps.Herdr, entry, runs, now)
		if err != nil {
			return err
		}
		if changed {
			reported++
		}
	}
	event := deps.Event
	if event == "" {
		event = "manual"
	}
	if _, err := fmt.Fprintf(stdout, "heavy-queue: event=%s agents=%d reported=%d\n", event, total, reported); err != nil {
		return fmt.Errorf("heavy: writing the refresh line: %w", err)
	}
	return nil
}

func update(herdr string, entry agentEntry, runs []protocol.RunStatus, now int64) (changed bool, err error) {
	checkout, err := isCheckout(entry.Cwd)
	if err != nil {
		return false, err
	}
	var own []protocol.RunStatus
	for _, run := range runs {
		if belongs(run, entry.PaneID, entry.Cwd, checkout) {
			own = append(own, run)
		}
	}
	rows, err := rowsOf(own, now)
	if err != nil {
		return false, err
	}
	calls := reports(fitted(rows), entry.Tokens)
	for _, arguments := range calls {
		if _, err := call(herdr, append([]string{"pane", "report-metadata", entry.PaneID, "--source", source}, arguments...)...); err != nil {
			return false, fmt.Errorf("heavy: reporting the heavy rows of pane %s: %w", entry.PaneID, err)
		}
	}
	return len(calls) > 0, nil
}
