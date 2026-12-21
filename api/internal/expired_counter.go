package internal

import (
	"context"
	"time"
)

type expiredCounter interface {
	CountExpired(
		ctx context.Context,
		now time.Time,
	) (
		int,
		error,
	)
}
