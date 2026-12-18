package double

import "time"

type TickingClock struct {
	At time.Time
}

func (c TickingClock) Now() time.Time {
	return c.At
}

func (c TickingClock) Ticker(
	time.Duration,
) (
	ticks <-chan time.Time,
	stop func(),
) {
	channel := make(chan time.Time)
	done := make(chan struct{})
	go tickUntil(channel, done, c.At)
	return channel, func() { close(done) }
}

func tickUntil(
	ticks chan<- time.Time,
	done <-chan struct{},
	at time.Time,
) {
	for {
		select {
		case ticks <- at:
		case <-done:
			return
		}
	}
}
