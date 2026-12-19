package log

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

const headPage = 1000

func (l *Log) Head(
	ctx context.Context,
	source string,
) (
	seq int64,
	err error,
) {
	_, err = l.store.ReadFrom(ctx, source, 0, 1)
	if errors.Is(err, journal.ErrBehindRetention) {
		return l.head(ctx, source, 0)
	}
	if err != nil {
		return 0, fmt.Errorf("log: head: %s: %w", source, err)
	}
	return l.scan(ctx, source, 0)
}

func (l *Log) head(
	ctx context.Context,
	source string,
	behind int64,
) (
	seq int64,
	err error,
) {
	seq, err = l.floor(ctx, source, behind)
	if err != nil {
		return 0, err
	}
	return l.scan(ctx, source, seq)
}

func (l *Log) scan(
	ctx context.Context,
	source string,
	from int64,
) (
	seq int64,
	err error,
) {
	seq = from
	for {
		facts, err := l.store.ReadFrom(ctx, source, seq, headPage)
		if err != nil {
			return 0, fmt.Errorf("log: head: %s: %w", source, err)
		}
		if len(facts) == 0 {
			return seq, nil
		}
		seq = facts[len(facts)-1].Seq
	}
}

func (l *Log) floor(
	ctx context.Context,
	source string,
	behind int64,
) (
	seq int64,
	err error,
) {
	low, high := behind, int64(math.MaxInt64)
	for high-low > 1 {
		mid := low + (high-low)>>1
		_, err = l.store.ReadFrom(ctx, source, mid, 1)
		switch {
		case errors.Is(err, journal.ErrBehindRetention):
			low = mid
		case err != nil:
			return 0, fmt.Errorf("log: floor: %s: %w", source, err)
		default:
			high = mid
		}
	}
	return high, nil
}
