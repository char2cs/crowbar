package instance

import (
	"context"

	"github.com/partite-ai/wacogo/host"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
)

type Linker interface {
	Caller(ctx context.Context) (
		caller *host.ComponentInstance,
		err error,
	)
	Open(ctx context.Context) (
		hosts loader.Hosts,
		err error,
	)
}
