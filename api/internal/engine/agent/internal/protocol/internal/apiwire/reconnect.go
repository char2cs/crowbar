package apiwire

import (
	"context"
	"time"
)

type Reconnect struct {
	Max     int
	Backoff time.Duration
	Sleep   func(ctx context.Context, d time.Duration) error
}
