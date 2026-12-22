package lapse

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func UnlessLapsed(
	apply tx.Change,
) tx.Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		if op.State == domainoperation.Lapsed {
			return op, &problem.Error{Code: problem.InvalidArgument, Message: "stale", Err: problem.ErrConflict}
		}
		return apply(op, now)
	}
}
