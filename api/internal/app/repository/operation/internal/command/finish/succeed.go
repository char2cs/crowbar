package finish

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/tx"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

const outcomeItem = "outcome"

func Succeed(
	ctx context.Context,
	ops store.Operations,
	clock fact.Clock,
	id string,
	text string,
) (
	op domainoperation.Operation,
	err error,
) {
	return tx.Mutate(ctx, ops, clock, id, lapse.UnlessLapsed(succeeding(text)))
}

func succeeding(
	text string,
) tx.Change {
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
