package double

import "time"

type SteppedClock struct {
	At time.Time
}

func (c *SteppedClock) Now() time.Time {
	c.At = c.At.Add(time.Minute)
	return c.At
}

func (*SteppedClock) Ticker(
	time.Duration,
) (
	ticks <-chan time.Time,
	stop func(),
) {
	return nil, func() {}
}
