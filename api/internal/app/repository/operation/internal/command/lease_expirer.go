package command

import (
	"context"
	"time"
)

type LeaseExpirer interface {
	Expire(
		ctx context.Context,
		now time.Time,
	) error
}
