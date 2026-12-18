package log

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func (l *Log) Append(
	ctx context.Context,
	fact event.LogFact,
) error {
	if err := l.store.Append(ctx, fact); err != nil {
		return fmt.Errorf("log: append: %s/%d: %w", fact.Source, fact.Seq, err)
	}
	return nil
}
