package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func OpenByThread(
	ctx context.Context,
	ops store.Operations,
	thread thread.ID,
) (
	found []domainoperation.Operation,
	err error,
) {
	return unfinishedWhere(ctx, ops, func(op domainoperation.Operation) bool {
		return op.Thread == thread
	})
}
