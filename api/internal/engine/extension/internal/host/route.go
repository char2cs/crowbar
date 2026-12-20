package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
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
	lane pool.Lane,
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
		return instances.Caller.Call(traced(ctx), lane, export, args...)
	}
}

func ServeRoute(
	lane pool.Lane,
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
		return instances.Caller.Serve(traced(ctx), lane, export, args...)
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
	built, found := contract.Bound(ctx)
	if !found || built.TraceID == "" {
		return ctx
	}
	return trace.With(ctx, built.TraceID)
}
