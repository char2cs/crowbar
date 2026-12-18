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
	Open(
		ctx context.Context,
		kind domainoperation.Kind,
		space string,
	) (
		[]domainoperation.Operation,
		error,
	)
	OpenOfThread(
		ctx context.Context,
		thread string,
	) (
		[]domainoperation.Operation,
		error,
	)
	CountExpired(
		ctx context.Context,
		now time.Time,
	) (
		int,
		error,
	)
}
