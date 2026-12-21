package crash

import "time"

type Record struct {
	Counting interface {
		Called()

		TimedOut()

		Limited(
			limit Limit,
		)
	}
	Failing interface {
		Crash(
			now time.Time,
		)

		Restart(
			now time.Time,
		)
	}
	Reading interface {
		State(
			now time.Time,
		) State

		Status(
			now time.Time,
		) Status
	}
}

func NewRecord() Record {
	held := &crashLog{}
	return Record{Counting: held, Failing: held, Reading: held}
}
