package outbox

import "context"

type Source interface {
	ReadFrom(
		ctx context.Context,
		after int64,
		limit int,
	) (
		entries []Entry,
		err error,
	)
	Trim(
		ctx context.Context,
		upTo int64,
	) error
}
