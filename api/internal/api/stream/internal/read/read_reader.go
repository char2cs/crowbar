package read

import "context"

type Reader interface {
	Read(
		ctx context.Context,
		key string,
	) (
		snap Snapshot,
		err error,
	)
}
