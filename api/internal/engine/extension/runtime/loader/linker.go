package loader

import (
	"context"

	"github.com/partite-ai/wacogo/host"
)

type Linker interface {
	Caller(ctx context.Context) (
		caller *host.ComponentInstance,
		err error,
	)
	Open(ctx context.Context) (
		hosts Hosts,
		err error,
	)
	Close(ctx context.Context) (err error)
}
