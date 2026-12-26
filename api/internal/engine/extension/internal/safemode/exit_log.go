package safemode

import "time"

type ExitLog interface {
	Recent(
		now time.Time,
	) (
		exits []Exit,
		err error,
	)

	Append(
		exit Exit,
	) error

	Clear() error
}
