package space

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func (u *usecase) List(
	ctx context.Context,
) (
	[]space.Space,
	error,
) {
	all, err := u.reader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase/space: list: %w", err)
	}
	operations, err := u.deletions.Snapshot(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase/space: list: deletions: %w", err)
	}
	vanishing := unfinishedDeletes(operations)
	return slices.DeleteFunc(all, func(held space.Space) bool {
		return vanishing[held.ID]
	}), nil
}

func unfinishedDeletes(
	operations []domainoperation.Operation,
) (
	spaces map[string]bool,
) {
	spaces = make(map[string]bool, len(operations))
	for _, op := range operations {
		spaces[op.Space] = spaces[op.Space] || isUnfinishedDelete(op)
	}
	return spaces
}

func isUnfinishedDelete(
	op domainoperation.Operation,
) bool {
	isDelete := op.Kind == structure.SpaceDeleteKind
	unfinished := op.State.Open() || op.State.Retryable()
	return isDelete && unfinished
}
