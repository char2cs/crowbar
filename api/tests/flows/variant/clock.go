package variant

import (
	"context"
	"fmt"
	"time"
)

type Clock interface {
	Advance(ctx context.Context, by time.Duration) error
}

func advanceClock(
	ctx context.Context,
	session Session,
	by time.Duration,
) error {
	if session.Engine == nil && session.Shell.Clock == nil {
		return fmt.Errorf("advance clock: %w", ErrNoShell)
	}
	if session.Engine != nil {
		if err := session.Engine.Advance(ctx, by); err != nil {
			return fmt.Errorf("advance clock: engine: %w", err)
		}
	}
	if session.Shell.Clock == nil {
		return nil
	}
	return session.Shell.Clock.Advance(ctx, by)
}
