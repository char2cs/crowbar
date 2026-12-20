//go:build testhooks

package clock

import (
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/option"
)

type manualClock struct {
	guard  sync.Mutex
	offset time.Duration
	timers map[*manualTimer]struct{}
}

func New() (
	Advancer,
	option.Clock,
	runtime.Clock,
) {
	manual := newManualClock()
	return manual, manual, manual
}

func newManualClock() *manualClock {
	return &manualClock{timers: map[*manualTimer]struct{}{}}
}

func (c *manualClock) Now() time.Time {
	c.guard.Lock()
	defer c.guard.Unlock()
	return c.virtualNow()
}

func (c *manualClock) After(
	d time.Duration,
) (
	fired <-chan time.Time,
) {
	delivery := make(chan time.Time, 1)
	c.AfterFunc(d, func() { delivery <- c.Now() })
	return delivery
}

func (c *manualClock) AfterFunc(
	delay time.Duration,
	fire func(),
) (
	timer runtime.Timer,
) {
	armed := &manualTimer{clock: c, fire: fire}
	armed.arm(delay)
	return armed
}

func (c *manualClock) ThreadCPU() (
	cpu runtime.ThreadCPU,
	err error,
) {
	return runtime.NewThreadCPU()
}

func (c *manualClock) Advance(
	by time.Duration,
) {
	c.guard.Lock()
	c.offset += by
	now := c.virtualNow()
	var due []*manualTimer
	for timer := range c.timers {
		if !timer.deadline.After(now) {
			due = append(due, timer)
		}
	}
	c.guard.Unlock()
	for _, timer := range due {
		timer.expire()
	}
}

func (c *manualClock) virtualNow() time.Time {
	return time.Now().Add(c.offset)
}
