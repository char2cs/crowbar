package budget

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/cpu"
)

type Clock interface {
	Now() time.Time
	AfterFunc(delay time.Duration, fire func()) Timer
	ThreadCPU() (
		thread cpu.Thread,
		err error,
	)
}
