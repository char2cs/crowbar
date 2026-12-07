package command

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Dismiss(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	return mutate(ctx, ops, clock, id, dismissed)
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
	return touched(op, now), nil
}
