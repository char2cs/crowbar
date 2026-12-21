package level

import "context"

type Store interface {
	Get(
		ctx context.Context,
	) (
		string,
		error,
	)
	Set(
		ctx context.Context,
		level string,
	) error
}
