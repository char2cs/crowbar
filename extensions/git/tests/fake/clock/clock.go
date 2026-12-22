package clock

import (
	"math"
	"slices"
	"time"

	wallclock "github.com/char2cs/crowbar/extensions/git/internal/bindings/wasi/clocks/wall-clock"
	hostclock "github.com/char2cs/crowbar/extensions/git/internal/host/clock"
)

type Clock struct {
	now   time.Time
	slept []time.Duration
}

func New(start time.Time) *Clock {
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

func Table(source *Clock) hostclock.Imports {
	return hostclock.Imports{
		Now: func() wallclock.DateTime {
			now := source.Now()
			return wallclock.DateTime{Seconds: uint64(max(now.Unix(), 0)), Nanoseconds: uint32(min(max(now.Nanosecond(), 0), math.MaxUint32))}
		},
		Sleep: source.Sleep,
	}
}
