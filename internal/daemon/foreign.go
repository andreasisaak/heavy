package daemon

import (
	"sort"
	"time"

	"github.com/andreasisaak/heavy/internal/foreign"
	"github.com/andreasisaak/heavy/internal/helper"
	"github.com/andreasisaak/heavy/internal/protocol"
)

const foreignEvery = 5 * sampleEvery

type runContainers struct {
	owned  map[string]bool
	tagged []helper.Process
	err    error
}

type foreignLoad struct {
	containers []foreign.Container
	usage      []helper.Container
	owned      map[string]bool
	err        error
}

func (s *server) listForeign(inRuns runContainers) foreignLoad {
	if inRuns.err != nil {
		return foreignLoad{err: inRuns.err}
	}
	containers, err := foreign.List(s.dockerProgram, s.dockerTimeout)
	if err != nil {
		return foreignLoad{err: err}
	}
	usage, err := s.vm.Containers()
	return foreignLoad{containers: containers, usage: foreign.Untagged(usage, inRuns.tagged), owned: inRuns.owned, err: err}
}

func (s *server) lookAtForeign(now time.Time, available int64, pressure bool, load foreignLoad) {
	if load.err != nil {
		foreign.LogUnattributed(s.logger, load.err)
		return
	}
	biggest := s.biggestOutside(load)
	var events []protocol.Event
	if pressure {
		events = s.foreign.Notices(now, available, load.usage, load.containers, load.owned, s.logger)
	}
	s.state.Lock()
	defer s.state.Unlock()
	s.biggest, s.biggestAt = biggest, now
	for _, event := range events {
		s.publish(event)
	}
}

const biggestShown = 3

func (s *server) biggestOutside(load foreignLoad) []protocol.ForeignContainer {
	bytes := map[string]int64{}
	for _, container := range load.usage {
		bytes[container.ID] = container.RSSBytes
	}
	found := []protocol.ForeignContainer{}
	for _, container := range load.containers {
		if load.owned[container.ID] || bytes[container.ID] == 0 {
			continue
		}
		found = append(found, protocol.ForeignContainer{Name: container.Name, Checkout: s.checkoutOf(container.WorkingDirectory), Bytes: bytes[container.ID]})
	}
	sort.Slice(found, func(left, right int) bool { return found[left].Bytes > found[right].Bytes })
	return found[:min(len(found), biggestShown)]
}

func (s *server) checkoutOf(directory string) string {
	if directory == "" {
		return ""
	}
	if checkout, known := s.checkouts[directory]; known {
		return checkout
	}
	checkout, err := foreign.MainCheckout(directory)
	if err != nil {
		s.logger.Warn("finding the checkout of a container failed", "working_directory", directory, "error", err.Error())
		return ""
	}
	s.checkouts[directory] = checkout
	return checkout
}
