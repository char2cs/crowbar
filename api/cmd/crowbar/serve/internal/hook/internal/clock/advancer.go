//go:build testhooks

package clock

import "time"

type Advancer interface {
	Advance(
		by time.Duration,
	)
	Sleep(
		by time.Duration,
	)
}
