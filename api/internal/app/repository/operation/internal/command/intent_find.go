package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func OpenByThread(
	ctx context.Context,
	ops store.Operations,
	thread domain.ThreadID,
) (
	found []domainoperation.Operation,
	err error,
) {
	return unfinishedWhere(ctx, ops, func(op domainoperation.Operation) bool {
		return op.Thread == thread
	})
}
