package stack

import "context"

type Step struct {
	Name string
	Open func(ctx context.Context, e Env, in Layers) (out Layers, shut Closer, err error)
}

func Plain(
	open func(
		e Env,
		in Layers,
	) (
		out Layers,
		shut Closer,
		err error,
	),
) func(
	ctx context.Context,
	e Env,
	in Layers,
) (
	out Layers,
	shut Closer,
	err error,
) {
	return func(
		_ context.Context,
		e Env,
		in Layers,
	) (
		Layers,
		Closer,
		error,
	) {
		return open(e, in)
	}
}
