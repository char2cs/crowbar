package log

import (
	"context"
	"fmt"
	"time"
)

func (l *Log) Retain(
	ctx context.Context,
	now time.Time,
) error {
	if err := l.retention.Retain(ctx, now); err != nil {
		return fmt.Errorf("log: retain: %w", err)
	}
	return nil
}
