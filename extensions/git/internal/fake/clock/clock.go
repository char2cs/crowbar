package clock

import (
	"slices"
	"time"
)

type Clock struct {
	now   time.Time
	slept []time.Duration
}

func NewClock(start time.Time) *Clock {
	return &Clock{now: start}
}

func (c *Clock) Now() time.Time {
	return c.now
}

func (c *Clock) Advance(elapsed time.Duration) {
	c.now = c.now.Add(elapsed)
}

func (c *Clock) Sleep(pause time.Duration) {
	c.slept = append(c.slept, pause)
	c.Advance(pause)
}

func (c *Clock) Slept() []time.Duration {
	return slices.Clone(c.slept)
}
