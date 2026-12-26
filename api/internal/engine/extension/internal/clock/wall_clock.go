package clock

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
)

type wallClock struct {
	now func() time.Time
}

func (c wallClock) Now() time.Time {
	return c.now()
}

func (wallClock) After(
	delay time.Duration,
) <-chan time.Time {
	return time.After(delay)
}

func (wallClock) AfterFunc(
	delay time.Duration,
	fire func(),
) budget.Timer {
	return time.AfterFunc(delay, fire)
}

func (wallClock) ThreadCPU() (
	thread cpu.Thread,
	err error,
) {
	return cpu.New()
}
