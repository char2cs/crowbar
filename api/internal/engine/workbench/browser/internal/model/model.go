package model

import (
	"time"
)

func New(
	after func(time.Duration) <-chan time.Time,
	noDesktop error,
	unknownTab error,
) (
	bridge Bridge,
) {
	return &hub{
		pending:    map[string]pendingCall{},
		after:      after,
		noDesktop:  noDesktop,
		unknownTab: unknownTab,
	}
}
