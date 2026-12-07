package command

import (
	"context"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func Unfinished(
	ctx context.Context,
	ops store.Operations,
) (
	unfinished []domainoperation.Operation,
	err error,
) {
	return unfinishedWhere(ctx, ops, func(domainoperation.Operation) bool { return true })
}

func unfinishedWhere(
	ctx context.Context,
	ops store.Operations,
	matches func(op domainoperation.Operation) bool,
) (
	found []domainoperation.Operation,
	err error,
) {
	all, err := ops.All(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(op domainoperation.Operation) bool {
		return !isUnfinished(op) || !matches(op)
	}), nil
}

func isUnfinished(
	op domainoperation.Operation,
) bool {
	stillOpen := op.State.Open() || op.State == domainoperation.Lapsed
	keptForRetry := op.Kind == domainoperation.ThreadCreate && op.State.Retryable()
	return stillOpen || keptForRetry
}
