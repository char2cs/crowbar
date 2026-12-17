package internal

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Clock interface {
	Now() time.Time
	After(
		d time.Duration,
	) <-chan time.Time
	AfterFunc(
		delay time.Duration,
		fire func(),
	) runtime.Timer
	ThreadCPU() (runtime.ThreadCPU, error)
}
