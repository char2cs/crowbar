package log

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

const headPage = 1000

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
	for {
		facts, err := l.facts.ReadFrom(ctx, source, seq, headPage)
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
		_, err = l.facts.ReadFrom(ctx, source, mid, 1)
		switch {
		case errors.Is(err, port.ErrBehindRetention):
			low = mid
		case err != nil:
			return 0, fmt.Errorf("log: floor: %s: %w", source, err)
		default:
			high = mid
		}
	}
	return high, nil
}
