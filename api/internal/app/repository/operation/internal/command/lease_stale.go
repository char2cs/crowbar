package command

import (
	"time"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrStale = problem.New(problem.InvalidArgument, "stale")

func unlessLapsed(
	apply Change,
) Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		if op.State == domainoperation.Lapsed {
			return op, ErrStale
		}
		return apply(op, now)
	}
}
