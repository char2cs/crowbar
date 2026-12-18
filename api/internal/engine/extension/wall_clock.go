package extension

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type wallClock struct {
	now func() time.Time
}

func newWallClock() wallClock {
	return wallClock{now: time.Now}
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
) runtime.Timer {
	return time.AfterFunc(delay, fire)
}

func (wallClock) ThreadCPU() (
	cpu runtime.ThreadCPU,
	err error,
) {
	return runtime.NewThreadCPU()
}
