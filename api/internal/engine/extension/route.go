package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

type route func(
	ctx context.Context,
	instances *pool.Pool,
	export string,
	args []any,
) (
	results []any,
	err error,
)

func callRoute(
	lane pool.Lane,
) route {
	return func(
		ctx context.Context,
		instances *pool.Pool,
		export string,
		args []any,
	) (
		results []any,
		err error,
	) {
		return instances.Call(traced(ctx), lane, export, args...)
	}
}

func serveRoute(
	lane pool.Lane,
) route {
	return func(
		ctx context.Context,
		instances *pool.Pool,
		export string,
		args []any,
	) (
		results []any,
		err error,
	) {
		return instances.Serve(traced(ctx), lane, export, args...)
	}
}

func coalesceRoute(
	target string,
) route {
	return func(
		ctx context.Context,
		instances *pool.Pool,
		export string,
		args []any,
	) (
		results []any,
		err error,
	) {
		return instances.Background(ctx, target, export, args...)
	}
}

func traced(
	ctx context.Context,
) (
	scoped context.Context,
) {
	built, found := bound.Bound(ctx)
	if !found || built.TraceID == "" {
		return ctx
	}
	return pool.WithTrace(ctx, built.TraceID)
}
