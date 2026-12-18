package slowfs

import (
	"context"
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
