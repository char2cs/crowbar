package reconcile

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type RetryOperations interface {
	Snapshot(
		ctx context.Context,
	) (
		[]domainoperation.Operation,
		error,
	)
}
