package clock

import "time"

type sourceClock struct {
	Source
}

func (c sourceClock) After(
	delay time.Duration,
) <-chan time.Time {
	fired := make(chan time.Time, 1)
	c.AfterFunc(delay, func() { fired <- c.Now() })
	return fired
}
