package clock

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Wall interface {
	Clock
	AfterFunc(delay time.Duration, fire func()) runtime.Timer
	ThreadCPU() (cpu runtime.ThreadCPU, err error)
}

func NewWall() Wall {
	return wallClock{now: time.Now}
}
