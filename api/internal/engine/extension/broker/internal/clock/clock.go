package clock

import (
	"time"
)

type Clock interface {
	After(delay time.Duration) <-chan time.Time
}

type Func func(delay time.Duration) <-chan time.Time

func (f Func) After(
	delay time.Duration,
) <-chan time.Time {
	return f(delay)
}

func System() (clock Clock) {
	return Func(time.After)
}
