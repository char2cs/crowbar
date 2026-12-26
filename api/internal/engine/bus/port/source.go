package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type Source interface {
	ReadFrom(
		ctx context.Context,
		after int64,
		limit int,
	) (
		entries []journal.Entry,
		err error,
	)
	Trim(
		ctx context.Context,
		upTo int64,
	) error
}
