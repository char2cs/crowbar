package migration

import "time"

type PendingClock interface {
	Now() time.Time
}
