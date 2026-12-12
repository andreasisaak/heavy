package herdr

import (
	"errors"
	"fmt"

	"github.com/andreasisaak/heavy/internal/protocol"
)

type ForwardDependencies struct {
	Herdr   string
	Pane    string
	Runs    func() ([]protocol.RunStatus, error)
	Forward func(position int) error
}

func Forward(deps ForwardDependencies) error {
	if deps.Pane == "" {
		return errors.New("heavy: --herdr-forward needs HERDR_PANE_ID, the focused pane herdr sets for a plugin action")
	}
	runs, err := deps.Runs()
	if err != nil {
		return err
	}
	body := "no queued run in this pane"
	for _, run := range runs {
		if run.State != "waiting" || run.Pane != deps.Pane {
			continue
		}
		body = run.Label + " is next already"
		if run.Position > 1 {
			if err := deps.Forward(run.Position); err != nil {
				return err
			}
			body = fmt.Sprintf("moved %s to #%d", run.Label, run.Position-1)
		}
		break
	}
	if _, err := call(deps.Herdr, "notification", "show", "heavy", "--body", body); err != nil {
		return fmt.Errorf("heavy: %w", err)
	}
	return nil
}
