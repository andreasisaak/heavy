package daemon

import (
	"fmt"

	"github.com/andreasisaak/heavy/internal/scheduler"
	"github.com/andreasisaak/heavy/internal/slots"
)

func (s *server) readMachine() (slots.Config, bool, error) {
	if s.machineConfig == "" {
		return slots.Config{}, false, nil
	}
	return slots.Load(s.machineConfig)
}

func (s *server) limitLocked(limit slots.Config, limited bool, err error) {
	switch {
	case err == nil:
		if limit != s.limit || limited != s.limited {
			s.logger.Info("the machine limit changed", "limited", limited, "max_parallel", limit.MaxParallel, "slots", limit.Folder)
		}
		s.limit, s.limited, s.limitError = limit, limited, ""
	case err.Error() != s.limitError:
		s.limitError = err.Error()
		s.logger.Error("reading the machine configuration failed, the last one stays", "error", s.limitError)
	}
	s.load = s.personalLoad
	if !s.limited {
		return
	}
	if s.load.MaxParallel == nil || *s.load.MaxParallel > s.limit.MaxParallel {
		machineLimit := s.limit.MaxParallel
		s.load.MaxParallel = &machineLimit
	}
}

func (s *server) otherActive() int {
	if !s.limited {
		return 0
	}
	count, err := s.slots.Others(s.limit)
	if err != nil {
		s.logger.Warn("counting the machine slots of other users failed", "error", err.Error())
		return 0
	}
	return count
}

type slotResult int

const (
	noMachineLimit slotResult = iota
	slotTaken
	slotsUnusable
	allSlotsHeld
)

func (s *server) acquireSlot(current *run) (slotResult, error) {
	if !s.limited {
		return noMachineLimit, nil
	}
	slot, taken, err := s.slots.Acquire(s.limit)
	switch {
	case err != nil:
		return slotsUnusable, err
	case !taken:
		return allSlotsHeld, nil
	}
	current.slot = slot
	return slotTaken, nil
}

func (s *server) takeSlotToStart(current *run) slotResult {
	result, err := s.acquireSlot(current)
	switch result {
	case slotsUnusable:
		s.logger.Error("taking a machine slot failed, the run starts without one", "id", current.id, "error", err.Error())
		s.tellSlotOnce(current, err.Error())
	case allSlotsHeld:
		s.tellSlotOnce(current, fmt.Sprintf("heavy: waits for one of the %d machine slots (%s)", s.limit.MaxParallel, s.limit.Folder))
	}
	return result
}

func (s *server) tellSlotOnce(current *run, line string) {
	if current.slotTold {
		return
	}
	current.slotTold = true
	s.tell(current, line)
}

func (s *server) adoptSlotOrRunBeyondTheLimit(current *run) {
	result, err := s.acquireSlot(current)
	if result == slotsUnusable || result == allSlotsHeld {
		s.logger.Warn("a run announced again runs without a machine slot", "id", current.id, "taken", false, "error", fmt.Sprint(err))
	}
}

func (s *server) claimMissingSlotsSilently() {
	for _, current := range s.queue.runs {
		if current.status == scheduler.Waiting || current.slot != 0 {
			continue
		}
		if result, _ := s.acquireSlot(current); result != slotTaken {
			return
		}
	}
}

func (s *server) releaseSlot(current *run) {
	if current.slot != 0 {
		s.slots.Release(current.slot)
	}
	current.slot, current.slotTold = 0, false
}
