package dismiss

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Dismiss(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	return tx.Mutate(ctx, ops, clock, id, dismissed)
}

func dismissed(
	op domainoperation.Operation,
	now time.Time,
) (
	updated domainoperation.Operation,
	err error,
) {
	if op.State.Open() {
		return op, &problem.Error{
			Code:    problem.OperationRunning,
			Message: "operation " + op.ID + " is still running",
		}
	}
	op.Dismissed = true
	return tx.Touched(op, now), nil
}
