package registry

import "time"

type Timer interface {
	Stop() bool
}

type TimerFactory func(
	d time.Duration,
	fn func(),
) Timer

func SystemTimer(
	d time.Duration,
	fn func(),
) Timer {
	return time.AfterFunc(d, fn)
}
