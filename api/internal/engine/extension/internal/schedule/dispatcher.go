package schedule

import "context"

type Dispatcher interface {
	Dispatch(
		ctx context.Context,
		tick Tick,
	)
}
