package health

import "time"

type Health struct {
	State   State
	Reason  string
	RetryAt time.Time
}
