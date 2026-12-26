package tx

import (
	"fmt"
	"time"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Change func(
	op domainoperation.Operation,
	now time.Time,
) (
	domainoperation.Operation,
	error,
)

func WhileOpen(
	verb string,
	mutate func(domainoperation.Operation) domainoperation.Operation,
) Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		if !op.State.Open() {
			return op, fmt.Errorf("operation %s: cannot %s while %s: %w", op.ID, verb, op.State, problem.ErrConflict)
		}
		op = mutate(op)
		op.Lease = op.Lease.Renew(now)
		return Touched(op, now), nil
	}
}
