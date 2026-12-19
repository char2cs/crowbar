package clock

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Wall struct {
	now func() time.Time
}

func NewWall() Wall {
	return Wall{now: time.Now}
}

func (c Wall) Now() time.Time {
	return c.now()
}

func (Wall) After(
	delay time.Duration,
) <-chan time.Time {
	return time.After(delay)
}

func (Wall) AfterFunc(
	delay time.Duration,
	fire func(),
) runtime.Timer {
	return time.AfterFunc(delay, fire)
}

func (Wall) ThreadCPU() (
	cpu runtime.ThreadCPU,
	err error,
) {
	return runtime.NewThreadCPU()
}
