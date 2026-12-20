package clock

import "time"

type Advancer interface {
	Advance(
		by time.Duration,
	)
}
