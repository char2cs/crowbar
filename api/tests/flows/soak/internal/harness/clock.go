package harness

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
