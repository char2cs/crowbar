package structure

import (
	"context"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type RetrySnapshots interface {
	Snapshot(
		ctx context.Context,
	) (
		[]domainoperation.Operation,
		error,
	)
}
