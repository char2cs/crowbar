package clock

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type Source interface {
	Clock
	AfterFunc(
		delay time.Duration,
		fire func(),
	) budget.Timer
}
