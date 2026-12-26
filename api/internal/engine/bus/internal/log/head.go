package log

import (
	"context"
	"fmt"
)

func (l *Log) Head(
	ctx context.Context,
	source string,
) (
	seq int64,
	err error,
) {
	seq, err = l.store.Head(ctx, source)
	if err != nil {
		return 0, fmt.Errorf("log: head: %s: %w", source, err)
	}
	return seq, nil
}
