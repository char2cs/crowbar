package slow

import (
	"context"
	"sync/atomic"
	"time"
)

type Pause func(ctx context.Context)

func Delay(
	duration time.Duration,
) Pause {
	return func(ctx context.Context) {
		timer := time.NewTimer(duration)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
		}
	}
}

func Armed(
	pause Pause,
) (
	gated Pause,
	arm func(),
) {
	armed := &atomic.Bool{}
	gated = func(ctx context.Context) {
		if armed.Load() {
			pause(ctx)
		}
	}
	return gated, func() { armed.Store(true) }
}
