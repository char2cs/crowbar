package topic

import "context"

type Source interface {
	Read(
		ctx context.Context,
		key string,
	) (
		snap Snapshot,
		err error,
	)
}
