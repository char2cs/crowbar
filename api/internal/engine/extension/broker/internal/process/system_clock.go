package process

import "time"

func SystemClock() (clock Clock) {
	return ClockFunc(time.After)
}
