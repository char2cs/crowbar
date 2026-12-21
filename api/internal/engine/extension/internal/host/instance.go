package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type Instance struct {
	Id        extension.ID
	Instances pool.Pool
	Route     Route
	Run       Runner
}

func (p Instance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	return p.Run(ctx, p.Id, func(
		inner context.Context,
	) (
		[]any,
		error,
	) {
		return p.Route(inner, p.Instances, export, args)
	})
}

func (p Instance) Usage() guest.Usage {
	stats := p.Instances.Lifecycle.Stats()
	return guest.Usage{Held: stats.Instances > 0, Memory: stats.Memory}
}

func (p Instance) Close(
	ctx context.Context,
) error {
	return p.Instances.Lifecycle.Close(ctx)
}
