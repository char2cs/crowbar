package lapse

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrStale = fmt.Errorf("%w: %w", problem.New(problem.InvalidArgument, "stale"), problem.ErrConflict)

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
			return op, ErrStale
		}
		return apply(op, now)
	}
}
