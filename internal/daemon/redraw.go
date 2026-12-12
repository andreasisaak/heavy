package daemon

import (
	"fmt"
	"strings"
	"time"
)

const redrawEvery = 30 * time.Second

func (s *server) redraw(now time.Time) {
	if s.redrawHerdr == nil || s.redrawing.Load() {
		return
	}
	s.state.Lock()
	var parts []string
	for _, run := range s.queue.snapshot(now) {
		parts = append(parts, fmt.Sprintf("%s %s %d", run.ID, run.State, run.Position))
	}
	s.state.Unlock()
	shown := strings.Join(parts, ",")
	if shown == s.redrawnFor && now.Sub(s.redrawnAt) < redrawEvery {
		return
	}
	s.redrawnFor, s.redrawnAt = shown, now
	s.redrawing.Store(true)
	go func() {
		defer s.redrawing.Store(false)
		err := s.redrawHerdr()
		text := ""
		if err != nil {
			text = err.Error()
		}
		if text != s.redrawError {
			s.redrawError = text
			if text != "" {
				s.logger.Warn("asking herdr to redraw the sidebar failed", "error", text)
			}
		}
	}()
}
