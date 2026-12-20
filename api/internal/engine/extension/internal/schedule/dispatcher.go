package schedule

import (
	"context"
)

type Dispatcher interface {
	Dispatch(
		ctx context.Context,
		tick Tick,
	)
}

type DispatchFunc func(
	ctx context.Context,
	tick Tick,
)

func (f DispatchFunc) Dispatch(
	ctx context.Context,
	tick Tick,
) {
	f(ctx, tick)
}
