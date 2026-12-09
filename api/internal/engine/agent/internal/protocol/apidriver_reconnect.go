package protocol

import (
	"context"
	"time"
)

type ApidriverReconnect struct {
	Max     int
	Backoff time.Duration
	Sleep   func(ctx context.Context, d time.Duration) error
}
