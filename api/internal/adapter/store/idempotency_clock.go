package store

import "time"

type IdempotencyClock interface {
	Now() time.Time
}
