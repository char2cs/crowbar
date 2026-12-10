package runtime

import "context"

type Instance interface {
	Call(ctx context.Context, export string, args ...any) ([]any, error)
	Usage() Usage
	Close(ctx context.Context) error
}
