package double

import "time"

type Clock struct {
	at time.Time
}

func NewClock(at time.Time) *Clock {
	return &Clock{at: at}
}

func (c *Clock) Now() time.Time {
	return c.at
}

func (c *Clock) Advance(elapsed time.Duration) {
	c.at = c.at.Add(elapsed)
}
