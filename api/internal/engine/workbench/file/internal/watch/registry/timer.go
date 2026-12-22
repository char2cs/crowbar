package registry

import "time"

type Timer interface {
	Stop() bool
}

func SystemTimer(
	d time.Duration,
	fn func(),
) Timer {
	return time.AfterFunc(d, fn)
}
