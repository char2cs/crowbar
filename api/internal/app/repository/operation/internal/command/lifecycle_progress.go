package command

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Progress(
	ctx context.Context,
	ops store.Operations,
	clock Clock,
	id string,
	item domainoperation.Item,
) (
	op domainoperation.Operation,
	err error,
) {
	return mutate(ctx, ops, clock, id, progressing(item))
}

func progressing(
	item domainoperation.Item,
) Change {
	return func(
		op domainoperation.Operation,
		now time.Time,
	) (
		domainoperation.Operation,
		error,
	) {
		if !op.State.Open() {
			return op, fmt.Errorf("operation %s: cannot progress while %s: %w", op.ID, op.State, problem.ErrConflict)
		}
		op.Items = withItem(op.Items, item)
		op.Lease = op.Lease.Renew(now)
		return touched(op, now), nil
	}
}

func withItem(
	items []domainoperation.Item,
	item domainoperation.Item,
) []domainoperation.Item {
	items = slices.Clone(items)
	at := slices.IndexFunc(items, func(existing domainoperation.Item) bool {
		return existing.ID == item.ID
	})
	if at < 0 {
		return append(items, item)
	}
	items[at] = item
	return items
}
