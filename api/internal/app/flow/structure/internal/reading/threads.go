package reading

import (
	"context"
)

type Threads interface {
	Snapshot(
		ctx context.Context,
		space string,
	) (
		ids []string,
		offset int64,
		err error,
	)
}
