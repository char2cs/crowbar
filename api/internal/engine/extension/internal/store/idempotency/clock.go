package idempotency

import "time"

type Clock interface {
	Now() time.Time
}
