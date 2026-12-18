package harness

import "time"

type wallClock struct {
	now       func() time.Time
	newTicker func(time.Duration) *time.Ticker
}

func WallClock() Clock {
	return wallClock{now: time.Now, newTicker: time.NewTicker}
}

func (w wallClock) Now() time.Time {
	return w.now()
}

func (w wallClock) Ticker(
	every time.Duration,
) (
	ticks <-chan time.Time,
	stop func(),
) {
	ticker := w.newTicker(every)
	return ticker.C, ticker.Stop
}
