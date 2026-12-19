package track

import "context"

type Tracker interface {
	Submit(source string, seq int64)
	Settle(ctx context.Context, source string, seq int64)
	Skip(ctx context.Context, source string, next int64)
}
