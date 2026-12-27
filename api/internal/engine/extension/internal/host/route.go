package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"
)

type Route func(
	ctx context.Context,
	instances pool.Pool,
	export string,
	args []any,
) (
	results []any,
	err error,
)

func CallRoute(
	demand pool.Demand,
) Route {
	return func(
		ctx context.Context,
		instances pool.Pool,
		export string,
		args []any,
	) (
		results []any,
		err error,
	) {
		return instances.Caller.Call(traced(ctx), demand, export, args...)
	}
}

func ServeRoute(
	demand pool.Demand,
) Route {
	return func(
		ctx context.Context,
		instances pool.Pool,
		export string,
		args []any,
	) (
		results []any,
		err error,
	) {
		return instances.Caller.Serve(traced(ctx), demand, export, args...)
	}
}

func CoalesceRoute(
	target string,
) Route {
	return func(
		ctx context.Context,
		instances pool.Pool,
		export string,
		args []any,
	) (
		results []any,
		err error,
	) {
		return instances.Caller.Background(ctx, target, export, args...)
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
	return trace.With(ctx, built.TraceID)
}
