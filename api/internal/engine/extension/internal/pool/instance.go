package pool

import "context"

type Instance interface {
	Call(ctx context.Context, export string, args ...any) ([]any, error)
	Close(ctx context.Context) error
	Held() bool
}
