package contract

import "time"

type ContextClock interface {
	Now() time.Time
}
