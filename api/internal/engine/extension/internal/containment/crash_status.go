package containment

import "time"

type CrashStatus struct {
	State    CrashState
	RetryAt  time.Time
	Counters CrashCounters
}
