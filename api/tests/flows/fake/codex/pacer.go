package codex

import (
	"context"
	"fmt"
	"time"
)

type Pacer func(
	ctx context.Context,
	ms int,
) error

func SystemPacer(
	ctx context.Context,
	ms int,
) error {
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return fmt.Errorf("pace: %w", context.Cause(ctx))
	case <-timer.C:
		return nil
	}
}
