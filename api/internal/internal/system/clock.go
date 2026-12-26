package system

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
)

type Clock struct {
	now func() time.Time
}

func NewClock() Clock {
	return Clock{now: time.Now}
}

func (c Clock) Now() time.Time {
	return c.now()
}

func (Clock) After(
	d time.Duration,
) <-chan time.Time {
	return time.After(d)
}

func (Clock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	return time.AfterFunc(delay, fire)
}

func (Clock) ThreadCPU() (
	thread cpu.Thread,
	err error,
) {
	return cpu.New()
}
