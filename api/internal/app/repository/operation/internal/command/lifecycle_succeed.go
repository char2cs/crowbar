package command

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const outcomeItem = "outcome"

func Succeed(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	id string,
	text string,
) (
	op domainoperation.Operation,
	err error,
) {
	return mutate(ctx, ops, clock, id, unlessLapsed(succeeding(text)))
}

func succeeding(
	text string,
) Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		if text != "" {
			op.Items = withItem(op.Items, domainoperation.Item{
				ID:    outcomeItem,
				Label: text,
				State: domainoperation.Succeeded,
			})
		}
		return finishing(op, now)
	}
}
