package probe

import "time"

type TickClock struct {
	At    time.Time
	Ticks chan time.Time
}

func (c TickClock) Now() time.Time {
	return c.At
}

func (c TickClock) After(
	_ time.Duration,
) <-chan time.Time {
	return c.Ticks
}
