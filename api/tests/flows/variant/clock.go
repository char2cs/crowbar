package variant

import (
	"context"
	"time"
)

type Clock interface {
	Advance(ctx context.Context, by time.Duration) error
}
