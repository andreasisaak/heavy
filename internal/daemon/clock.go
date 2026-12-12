package daemon

import "time"

const (
	tickEvery      = time.Second
	ticksPerSample = 2
	sampleEvery    = ticksPerSample * tickEvery
)

type Clock interface {
	Now() time.Time
	Ticks() <-chan time.Time
}

func SystemClock() Clock {
	return systemClock{ticker: time.NewTicker(tickEvery)}
}

type systemClock struct {
	ticker *time.Ticker
}

func (c systemClock) Now() time.Time { return time.Now() }

func (c systemClock) Ticks() <-chan time.Time { return c.ticker.C }
