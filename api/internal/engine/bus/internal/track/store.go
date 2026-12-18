package track

import "context"

type Store interface {
	Advance(ctx context.Context, subscriber string, source string, seq int64) error
}
