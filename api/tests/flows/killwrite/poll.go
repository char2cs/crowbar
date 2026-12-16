package killwrite

import (
	"context"
	"time"
)

const (
	pollInterval = 100 * time.Millisecond
	pollDeadline = 60 * time.Second
)

func until(
	ctx context.Context,
	check func(context.Context) (bool, error),
) error {
	ctx, cancel := context.WithTimeout(ctx, pollDeadline)
	defer cancel()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		done, err := check(ctx)
		if err != nil || done {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
