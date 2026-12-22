package crash

import "time"

type Status struct {
	State    State
	Reason   string
	RetryAt  time.Time
	Counters Counters
}
