package log

import (
	"context"
	"time"
)

type Retention interface {
	Retain(
		ctx context.Context,
		now time.Time,
	) error
}
