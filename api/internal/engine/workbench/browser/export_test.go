package browser

import "time"

func NewWithTimer(
	after func(time.Duration) <-chan time.Time,
) (
	bridge Bridge,
) {
	return newHub(after)
}
