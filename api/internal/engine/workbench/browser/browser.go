package browser

import "time"

func New() (
	bridge Bridge,
) {
	return newHub(time.After)
}

func newHub(
	after func(time.Duration) <-chan time.Time,
) (
	bridge Bridge,
) {
	return &hub{
		pending: map[string]pendingCall{},
		after:   after,
	}
}
