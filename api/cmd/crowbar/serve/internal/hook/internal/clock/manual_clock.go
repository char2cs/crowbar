//go:build testhooks

package clock

import (
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
	"github.com/char2cs/crowbar/api/internal/option"
)

type manualClock struct {
	guard  sync.Mutex
	offset time.Duration
	slept  time.Duration
	timers map[*manualTimer]struct{}
}

func New() (
	Advancer,
	option.Clock,
	budget.Clock,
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
	timer budget.Timer,
) {
	armed := &manualTimer{clock: c, fire: fire}
	armed.arm(delay)
	return armed
}

func (c *manualClock) ThreadCPU() (
	thread cpu.Thread,
	err error,
) {
	return cpu.New()
}

func (c *manualClock) Advance(
	by time.Duration,
) {
	c.guard.Lock()
	c.offset += by
	now := c.awake()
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

func (c *manualClock) Sleep(
	by time.Duration,
) {
	c.guard.Lock()
	defer c.guard.Unlock()
	c.slept += by
}

func (c *manualClock) virtualNow() time.Time {
	return c.awake().Add(c.slept)
}

func (c *manualClock) awake() time.Time {
	return time.Now().Add(c.offset)
}
