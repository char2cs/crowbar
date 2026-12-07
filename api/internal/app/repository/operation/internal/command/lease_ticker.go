package command

import "time"

type LeaseTicker interface {
	Clock
	After(
		d time.Duration,
	) <-chan time.Time
}
