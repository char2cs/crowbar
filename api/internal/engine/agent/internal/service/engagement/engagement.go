package engagement

import "context"

type Engagement interface {
	Working(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
	PersonWrote(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
}
