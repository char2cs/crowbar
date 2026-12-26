package crash

import (
	"time"
)

type Record interface {
	Called()

	Denied()

	TimedOut()

	Limited(
		limit Limit,
	)

	Crash(
		now time.Time,
		reason string,
	)

	Succeeded(
		now time.Time,
	) (
		recovered bool,
	)

	Restart(
		now time.Time,
	)

	State(
		now time.Time,
	) State

	Status(
		now time.Time,
	) Status
}
