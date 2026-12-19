package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
)

type poolInstance struct {
	id        domain.ExtensionID
	instances *pool.Pool
	route     route
	run       runner
}

func (p poolInstance) Call(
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

func (p poolInstance) Usage() guest.Usage {
	stats := p.instances.Stats()
	return guest.Usage{Held: stats.Instances > 0, Memory: stats.Memory}
}

func (p poolInstance) Close(
	ctx context.Context,
) error {
	return p.instances.Close(ctx)
}
