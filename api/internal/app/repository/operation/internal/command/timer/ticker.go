package timer

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

type LeaseTicker interface {
	fact.Clock
	After(
		d time.Duration,
	) <-chan time.Time
}
