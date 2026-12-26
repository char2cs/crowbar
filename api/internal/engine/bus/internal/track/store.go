package track

import "context"

type Store interface {
	Advance(ctx context.Context, subscriber, source string, seq int64) error
}
