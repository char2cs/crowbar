package engine

import "time"

const (
	readyTimeout  = 30 * time.Second
	healthTimeout = 60 * time.Second
	stopTimeout   = 10 * time.Second
	healthPoll    = 100 * time.Millisecond
	pipeDrain     = 2 * time.Second
)

type Timeouts struct {
	Ready  time.Duration
	Health time.Duration
	Stop   time.Duration
	Poll   time.Duration
}

func DefaultTimeouts() Timeouts {
	return Timeouts{
		Ready:  readyTimeout,
		Health: healthTimeout,
		Stop:   stopTimeout,
		Poll:   healthPoll,
	}
}
