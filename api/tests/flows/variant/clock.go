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
	if session.Shell.Clock == nil {
		return fmt.Errorf("advance clock: %w", ErrNoShell)
	}
	return session.Shell.Clock.Advance(ctx, by)
}
