package hermesfake

import (
	"context"
	"time"
)

type Sleeper func(ctx context.Context, delay time.Duration) error

func ClockSleep(
	ctx context.Context,
	delay time.Duration,
) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
