package slot

import "time"

type Clock interface {
	After(
		delay time.Duration,
	) <-chan time.Time
}
