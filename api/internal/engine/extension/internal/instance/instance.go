package instance

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

type Instance interface {
	Call(ctx context.Context, export string, args ...any) ([]any, error)
	Usage() guest.Usage
	Close(ctx context.Context) error
}
