package clock

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type Wall interface {
	Clock
	AfterFunc(delay time.Duration, fire func()) budget.Timer
	ThreadCPU() (cpu cpu.Thread, err error)
}

func NewWall() Wall {
	return wallClock{now: time.Now}
}
