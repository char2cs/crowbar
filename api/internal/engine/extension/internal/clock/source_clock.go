package clock

import "time"

type sourceClock struct {
	Source
}

func (c sourceClock) After(
	delay time.Duration,
) (
	fired <-chan time.Time,
) {
	ready := make(chan time.Time, 1)
	c.AfterFunc(delay, func() { ready <- c.Now() })
	return ready
}
