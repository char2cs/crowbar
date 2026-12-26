package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type routedInstance struct {
	id        extension.ID
	instances pool.Pool
	route     Route
	run       Runner
}

func NewInstance(
	id extension.ID,
	instances pool.Pool,
	route Route,
	run Runner,
) guest.Instance {
	return routedInstance{id: id, instances: instances, route: route, run: run}
}

func (p routedInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	return p.run(ctx, p.id, func(
		inner context.Context,
	) (
		[]any,
		error,
	) {
		return p.route(inner, p.instances, export, args)
	})
}

func (p routedInstance) Usage() guest.Usage {
	stats := p.instances.Lifecycle.Stats()
	return guest.Usage{Held: stats.Instances > 0, Memory: stats.Memory}
}

func (p routedInstance) Close(
	ctx context.Context,
) error {
	return p.instances.Lifecycle.Close(ctx)
}
