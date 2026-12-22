package pendingfix

import (
	"time"
)

type FixedClock struct{}

func (FixedClock) Now() time.Time {
	return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
}
