package instance

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Instance interface {
	Call(ctx context.Context, export string, args ...any) ([]any, error)
	Usage() runtime.Usage
	Close(ctx context.Context) error
}
