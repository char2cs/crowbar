package log

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

func (l *Log) Append(
	ctx context.Context,
	fact port.Fact,
) error {
	if err := l.facts.Append(ctx, fact); err != nil {
		return fmt.Errorf("log: append: %s/%d: %w", fact.Source, fact.Seq, err)
	}
	return nil
}
