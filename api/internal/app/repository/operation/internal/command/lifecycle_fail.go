package command

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Fail(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	id string,
	cause error,
) (
	op domainoperation.Operation,
	err error,
) {
	return mutate(ctx, ops, clock, id, unlessLapsed(failing(problem.Of(cause))))
}

func failing(
	failure problem.Problem,
) Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		return op.Fail(now, failure)
	}
}
