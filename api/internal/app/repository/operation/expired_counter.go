package operation

import (
	"context"
	"time"
)

type ExpiredCounter interface {
	CountExpired(
		ctx context.Context,
		now time.Time,
	) (
		int,
		error,
	)
}
