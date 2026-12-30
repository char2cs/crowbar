package engagement

import "context"

type Records interface {
	State(
		ctx context.Context,
		id string,
	) (
		string,
		error,
	)
}
