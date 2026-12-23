package log

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

func (l *Log) Append(
	ctx context.Context,
	facts ...journal.LogFact,
) error {
	if err := l.store.Append(ctx, facts...); err != nil {
		return fmt.Errorf("log: append: %w", err)
	}
	return nil
}
