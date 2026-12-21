package timer

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type Ticker interface {
	fact.Clock
	After(
		d time.Duration,
	) <-chan time.Time
}
