package command

import (
	"slices"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const cancelledMessage = "cancelled"

func settleItems(
	op domainoperation.Operation,
) domainoperation.Operation {
	if op.State.Open() {
		return op
	}
	items := slices.Clone(op.Items)
	for i := range items {
		items[i] = settledItem(items[i], op)
	}
	op.Items = items
	return op
}

func settledItem(
	item domainoperation.Item,
	op domainoperation.Operation,
) domainoperation.Item {
	itemSettled := !item.State.Open()
	itemFailed := item.Error != nil
	finished := op.State == domainoperation.Succeeded || isPartial(op)
	switch {
	case itemSettled:
		return item
	case itemFailed:
		item.State = domainoperation.Failed
	case finished:
		item.State = domainoperation.Succeeded
	default:
		reason := reasonOf(op)
		item.State = domainoperation.Failed
		item.Error = &reason
	}
	return item
}

func isPartial(
	op domainoperation.Operation,
) bool {
	return op.Error != nil && op.Error.Code == problem.Partial
}

func reasonOf(
	op domainoperation.Operation,
) problem.Problem {
	if op.Error != nil {
		return *op.Error
	}
	return problem.Problem{Code: problem.Interrupted, Message: cancelledMessage}
}

func failedItems(
	items []domainoperation.Item,
) int {
	return len(slices.DeleteFunc(slices.Clone(items), itemSucceeded))
}

func itemSucceeded(
	item domainoperation.Item,
) bool {
	return item.Error == nil && item.State != domainoperation.Failed
}
