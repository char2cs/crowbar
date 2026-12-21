package crash

import "time"

type Status struct {
	State    State
	RetryAt  time.Time
	Counters Counters
}
