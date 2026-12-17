package internal

import "context"

type step struct {
	name string
	open func(ctx context.Context, e env, in layers) (out layers, shut closer, err error)
}

func plain(
	open func(
		e env,
		in layers,
	) (
		out layers,
		shut closer,
		err error,
	),
) func(
	ctx context.Context,
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	return func(
		_ context.Context,
		e env,
		in layers,
	) (
		layers,
		closer,
		error,
	) {
		return open(e, in)
	}
}
