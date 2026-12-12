package foreign

import (
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/andreasisaak/heavy/internal/helper"
	"github.com/andreasisaak/heavy/internal/protocol"
)

const Threshold = int64(1) << 30

const Interval = 15 * time.Minute

type Notifier struct {
	checkout   func(directory string) (string, error)
	considered map[string]time.Time
}

func NewNotifier(checkout func(directory string) (string, error)) *Notifier {
	return &Notifier{checkout: checkout, considered: map[string]time.Time{}}
}

func (n *Notifier) Notices(now time.Time, vmAvailableBytes int64, usage []helper.Container, containers []Container, owned map[string]bool, logger *slog.Logger) []protocol.Event {
	n.forget(now)
	resident := make(map[string]int64, len(usage))
	for _, container := range usage {
		resident[container.ID] = container.RSSBytes
	}
	var events []protocol.Event
	for _, container := range byName(containers) {
		rssBytes := resident[container.ID]
		if rssBytes < Threshold || owned[container.ID] || container.WorkingDirectory == "" {
			continue
		}
		if _, recent := n.considered[container.ID]; recent {
			continue
		}
		n.considered[container.ID] = now
		main, err := n.checkout(container.WorkingDirectory)
		if err != nil {
			logger.Warn("finding the checkout of a foreign container failed", "container", container.Name,
				"working_directory", container.WorkingDirectory, "error", err.Error())
			continue
		}
		if main == "" {
			logger.Info("a foreign container lies in no checkout, so no session hears of it", "container", container.Name,
				"working_directory", container.WorkingDirectory)
			continue
		}
		events = append(events, protocol.Event{Checkout: main, Line: noticeLine(vmAvailableBytes, container, rssBytes)})
	}
	return events
}

func (n *Notifier) forget(now time.Time) {
	for id, considered := range n.considered {
		if now.Sub(considered) >= Interval {
			delete(n.considered, id)
		}
	}
}

func byName(containers []Container) []Container {
	ordered := slices.Clone(containers)
	slices.SortFunc(ordered, func(left, right Container) int { return strings.Compare(left.Name, right.Name) })
	return ordered
}
