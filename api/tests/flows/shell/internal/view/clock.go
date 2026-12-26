package view

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

const (
	opClockAdvance = "clock.advance"
	fieldMillis    = "millis"
)

type Clock struct {
	driver wire.Caller
}

func NewClock(
	driver wire.Caller,
) Clock {
	return Clock{driver: driver}
}

func (c Clock) Advance(
	ctx context.Context,
	by time.Duration,
) error {
	if _, err := c.driver.Call(ctx, opClockAdvance, map[string]any{fieldMillis: by.Milliseconds()}); err != nil {
		return fmt.Errorf("advance clock by %s: %w", by, err)
	}
	return nil
}
