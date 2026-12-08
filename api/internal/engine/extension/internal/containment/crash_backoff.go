package containment

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func backoffFor(
	crashes int,
) time.Duration {
	if crashes <= 1 {
		return model.CrashBackoffFirst
	}
	return model.CrashBackoffSecond
}
