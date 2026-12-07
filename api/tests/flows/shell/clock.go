package shell

import (
	"context"
	"fmt"
	"time"
)

const (
	opClockAdvance = "clock.advance"
	fieldMillis    = "millis"
)

type Clock struct {
	driver caller
}

func NewClock(
	driver caller,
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
