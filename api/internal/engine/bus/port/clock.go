package port

import "time"

type Clock interface {
	After(
		d time.Duration,
	) <-chan time.Time
	Now() time.Time
}
