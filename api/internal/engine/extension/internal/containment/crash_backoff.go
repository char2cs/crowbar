package containment

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func backoffFor(
	crashes int,
) time.Duration {
	steps := [...]time.Duration{
		model.CrashBackoffFirst,
		model.CrashBackoffSecond,
		model.CrashBackoffThird,
	}
	return steps[min(crashes, len(steps))-1]
}
