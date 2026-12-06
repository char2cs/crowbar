package log

import (
	"context"
	"fmt"
)

func (l *Log) Append(
	ctx context.Context,
	fact Fact,
) error {
	if err := l.facts.Append(ctx, fact); err != nil {
		return fmt.Errorf("log: append: %s/%d: %w", fact.Source, fact.Seq, err)
	}
	return nil
}
