package process

import "time"

type ClockFunc func(delay time.Duration) <-chan time.Time

func (f ClockFunc) After(
	delay time.Duration,
) <-chan time.Time {
	return f(delay)
}
