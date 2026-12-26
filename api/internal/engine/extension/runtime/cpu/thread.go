package cpu

import "time"

type Thread interface {
	Used() (
		used time.Duration,
		err error,
	)
}
