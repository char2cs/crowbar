package soak

import "time"

type Clock interface {
	Now() time.Time
	Ticker(
		every time.Duration,
	) (
		ticks <-chan time.Time,
		stop func(),
	)
}

type wallClock struct{}

func WallClock() Clock {
	return wallClock{}
}

func (wallClock) Now() time.Time {
	return time.Now()
}

func (wallClock) Ticker(
	every time.Duration,
) (
	ticks <-chan time.Time,
	stop func(),
) {
	ticker := time.NewTicker(every)
	return ticker.C, ticker.Stop
}
