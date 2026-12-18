package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Source interface {
	ReadFrom(
		ctx context.Context,
		after int64,
		limit int,
	) (
		entries []event.Entry,
		err error,
	)
	Trim(
		ctx context.Context,
		upTo int64,
	) error
}
