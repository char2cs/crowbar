package double

import "time"

type TickingClock struct{}

func (TickingClock) Now() time.Time {
	return time.Unix(0, 0)
}

func (TickingClock) Ticker(
	time.Duration,
) (
	ticks <-chan time.Time,
	stop func(),
) {
	channel := make(chan time.Time)
	done := make(chan struct{})
	go TickUntil(channel, done)
	return channel, func() { close(done) }
}

func TickUntil(
	ticks chan<- time.Time,
	done <-chan struct{},
) {
	for {
		select {
		case ticks <- time.Unix(0, 0):
		case <-done:
			return
		}
	}
}
