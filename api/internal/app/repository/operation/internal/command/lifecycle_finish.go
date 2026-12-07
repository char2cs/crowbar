package command

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Finish(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	id string,
) (
	op domainoperation.Operation,
	err error,
) {
	return mutate(ctx, ops, clock, id, unlessLapsed(finishing))
}

func finishing(
	op domainoperation.Operation,
	now time.Time,
) (
	finished domainoperation.Operation,
	err error,
) {
	failed := failedItems(op.Items)
	if failed == 0 {
		return op.Succeed(now)
	}
	return op.Fail(now, problem.Problem{
		Code:    problem.Partial,
		Message: fmt.Sprintf("%d of %d failed", failed, len(op.Items)),
	})
}
