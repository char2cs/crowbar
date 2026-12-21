package usage

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/model"
)

type Caller interface {
	Call(ctx context.Context, lane model.Lane, export string, args ...any) (results []any, err error)
	Serve(ctx context.Context, lane model.Lane, export string, args ...any) (results []any, err error)
	Background(ctx context.Context, target, export string, args ...any) (results []any, err error)
}
