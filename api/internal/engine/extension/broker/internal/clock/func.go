package clock

import "time"

type Func func(delay time.Duration) <-chan time.Time

func (f Func) After(
	delay time.Duration,
) <-chan time.Time {
	return f(delay)
}
