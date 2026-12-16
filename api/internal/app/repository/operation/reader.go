package operation

import (
	"context"
	"time"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Reader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		*domainoperation.Operation,
		error,
	)
	Snapshot(ctx context.Context) ([]domainoperation.Operation, error)
	CountExpired(
		ctx context.Context,
		now time.Time,
	) (
		int,
		error,
	)
}
