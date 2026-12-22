package crash

import (
	"time"
)

type Record interface {
	Called()

	TimedOut()

	Limited(
		limit Limit,
	)

	Crash(
		now time.Time,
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
