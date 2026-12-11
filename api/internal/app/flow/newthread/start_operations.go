package newthread

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type StartOperations interface {
	Snapshot(ctx context.Context) ([]domainoperation.Operation, error)
	Progress(
		ctx context.Context,
		id string,
		item domainoperation.Item,
	) (
		domainoperation.Operation,
		error,
	)
	Finish(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
}
