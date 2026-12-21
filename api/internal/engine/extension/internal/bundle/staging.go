package bundle

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

type Staging interface {
	Install(ctx context.Context, path string) (unpacked unpack.Result, err error)
	Stage(ctx context.Context, path string) (unpacked unpack.Result, err error)
	Inspect(ctx context.Context, path string) (unpacked unpack.Result, err error)
}
