package clock

import "time"

type Clock interface {
	After(delay time.Duration) <-chan time.Time
}

func System() (clock Clock) {
	return Func(time.After)
}
